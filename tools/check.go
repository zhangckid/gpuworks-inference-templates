// Built inside the pinned GPUWorks module by check.sh.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	catalog "gpuworks.ai/gpuworks/internal/server/inferencecatalog"
	"gpuworks.ai/gpuworks/internal/server/inferencecatalog/seed"
)

type submission struct {
	Title    string   `json:"title"`
	License  string   `json:"license"`
	Versions []string `json:"gpuworks"`
}

type exception struct {
	Models    []string `json:"models"`
	Note      string   `json:"note"`
	Image     string   `json:"image"`
	Publisher string   `json:"publisher"`
	Platforms []string `json:"platforms"`
	Migrate   string   `json:"migrate_when"`
}

type verification struct {
	Model    string `json:"model_id"`
	Spec     string `json:"spec"`
	GPU      string `json:"hardware"`
	Evidence string `json:"evidence"`
	Revision string `json:"gpuworks"`
}

type ref struct{ model, image string }
type identity struct{ model, spec string }

var (
	slug     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	version  = regexp.MustCompile(`^v[0-9]{2}\.[1-9][0-9]*\.(0|[1-9][0-9]*)$`)
	pinned   = regexp.MustCompile(`^[a-z0-9.-]+(:[0-9]+)?(/[a-z0-9._-]+)+(:[a-zA-Z0-9_.-]+)?@sha256:[0-9a-f]{64}$`)
	official = regexp.MustCompile(`^((docker\.io|quay\.io|swr\.cn-southwest-2\.myhuaweicloud\.com)/)?gpuworks/[a-z0-9][a-z0-9._-]*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}(@sha256:[0-9a-f]{64})?|@sha256:[0-9a-f]{64})$`)
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func require(ok bool, format string, args ...any) {
	if !ok {
		log.Fatalf(format, args...)
	}
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	must(err)
	return data
}

func metadata(path string, target any) {
	dec := json.NewDecoder(bytes.NewReader(read(path)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	require(dec.Decode(new(any)) == io.EOF, "%s: expected one JSON document", path)
}

func plainFiles(root string) []string {
	var files []string
	must(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s: only ordinary files allowed", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	}))
	return files
}

func checkMirror(source, candidate string) {
	files := plainFiles(source)
	require(slices.Equal(files, plainFiles(candidate)), "official: file inventory differs from upstream")
	for _, file := range files {
		require(bytes.Equal(read(filepath.Join(source, file)), read(filepath.Join(candidate, file))),
			"official/%s differs from pinned upstream", file)
	}
}

func loadPolicy(root string) map[ref]bool {
	var entries []exception
	metadata(filepath.Join(root, "policy/images.json"), &entries)
	allowed := make(map[ref]bool)
	for _, item := range entries {
		require(len(item.Models) > 0 && pinned.MatchString(item.Image) && len(item.Platforms) > 0 &&
			slices.Contains([]string{"engine", "vendor", "model"}, item.Publisher) &&
			strings.TrimSpace(item.Note) != "" && strings.TrimSpace(item.Migrate) != "", "invalid image exception: %s", item.Image)
		for _, model := range item.Models {
			must(catalog.ValidateModelID(model))
			key := ref{model, item.Image}
			require(!allowed[key], "duplicate image exception: %v", key)
			allowed[key] = true
		}
		for _, platform := range item.Platforms {
			require(platform == "linux/amd64" || platform == "linux/arm64", "invalid platform %q", platform)
		}
	}
	return allowed
}

func checkOfficial(trusted, revision string, pkg catalog.Package) {
	// Pin every historical exception to the exact upstream snapshot. None of
	// these references grant permission to a new community submission.
	known := map[identity]bool{}
	external := 0
	for _, model := range pkg.Catalog.Models {
		for _, spec := range model.Specs {
			known[identity{model.ModelID, spec.Name}] = true
			for _, image := range append([]string{spec.Image}, spec.ImageSources...) {
				if !official.MatchString(image) {
					external++
				}
			}
		}
	}
	var reports []verification
	metadata(filepath.Join(trusted, "policy/verification.json"), &reports)
	for _, item := range reports {
		key := identity{item.Model, item.Spec}
		require(known[key] && item.Revision == revision && strings.TrimSpace(item.GPU) != "" &&
			strings.HasPrefix(item.Evidence, "https://"), "invalid verification record for %v", key)
		fmt.Printf("官方验证 %s/%s %s %s\n", item.Model, item.Spec, item.GPU, item.Evidence)
	}
	fmt.Printf("official: %d models, %d specs, %d nonstandard image references confined to snapshot, %d hardware reports\n",
		pkg.Manifest.Models, pkg.Manifest.Specs, external, len(reports))
}

type archive struct {
	Path     string   `json:"path"`
	SHA256   string   `json:"sha256"`
	Origin   string   `json:"origin"`
	Versions []string `json:"gpuworks"`
	Model    string   `json:"model_id,omitempty"`
	Spec     string   `json:"spec,omitempty"`
	Title    string   `json:"title,omitempty"`
}

func writeArchive(output string, item archive, source fs.FS) archive {
	out := filepath.Join(output, item.Path)
	var data bytes.Buffer
	must(catalog.PackPackage(&data, source))
	_, err := catalog.ReadPackageArchive(bytes.NewReader(data.Bytes()))
	must(err)
	must(os.MkdirAll(filepath.Dir(out), 0755))
	must(os.WriteFile(out, data.Bytes(), 0644))
	item.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data.Bytes()))
	fmt.Printf("%s  %s\n", item.SHA256, item.Path)
	return item
}

func checkEntry(root, output, dest, revision string, allowed map[ref]bool) archive {
	fmt.Println("checking", root)
	for _, name := range plainFiles(root) {
		require(name == "submission.json" || strings.HasPrefix(name, "catalog/"), "%s: unexpected file %s", root, name)
	}
	var entry submission
	metadata(filepath.Join(root, "submission.json"), &entry)
	require(strings.TrimSpace(entry.Title) != "" && entry.License == "Apache-2.0", "%s: missing title or invalid license", root)
	require(len(entry.Versions) > 0, "%s: declare gpuworks compatibility", root)
	for _, v := range entry.Versions {
		require(v == revision || version.MatchString(v), "%s: invalid GPUWorks version %q", root, v)
	}
	dir := filepath.Join(root, "catalog")
	pkg, err := catalog.LoadPackageDirectory(dir)
	must(err)
	require(pkg.Manifest.SchemaVersion == catalog.PackageSchemaVersion &&
		pkg.Manifest.Specs == 1, "%s: submit one deployable spec with schema %d", root, catalog.PackageSchemaVersion)
	// The native loader also checks spec-less component references.
	var model catalog.InferenceModel
	for _, candidate := range pkg.Catalog.Models {
		if len(candidate.Specs) > 0 {
			model = candidate
		}
	}
	require(model.Source == "user", "%s: community model must declare source: user", root)
	spec := model.Specs[0]
	for _, image := range append([]string{spec.Image}, spec.ImageSources...) {
		require(official.MatchString(image) || allowed[ref{model.ModelID, image}],
			"%s/%s: image not approved: %s", model.ModelID, spec.Name, image)
	}
	fmt.Printf("社区提交 %s/%s GPUWorks %v\n", model.ModelID, spec.Name, entry.Versions)
	return writeArchive(output, archive{Path: dest, Origin: "community", Model: model.ModelID, Spec: spec.Name, Title: entry.Title, Versions: entry.Versions}, os.DirFS(dir))
}

func directories(root string) []string {
	entries, err := os.ReadDir(root)
	must(err)
	var names []string
	for _, e := range entries {
		if e.Name() == "README.md" && e.Type().IsRegular() {
			continue
		}
		require(e.IsDir() && slug.MatchString(e.Name()), "%s: invalid directory %s", root, e.Name())
		names = append(names, e.Name())
	}
	return names
}

func main() {
	log.SetFlags(0)
	require(len(os.Args) == 5, "expected upstream, trusted repo, candidate, output")
	upstream, trusted, root, out := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	revision := strings.TrimSpace(string(read(filepath.Join(trusted, "UPSTREAM"))))
	plainFiles(filepath.Join(root, "policy"))
	plainFiles(filepath.Join(root, "examples"))
	require(bytes.Equal(read(filepath.Join(root, "UPSTREAM")), read(filepath.Join(trusted, "UPSTREAM"))), "UPSTREAM changed: update trusted policy separately via maintainer review")
	require(bytes.Equal(read(filepath.Join(root, "policy/seed-published-at")), read(filepath.Join(trusted, "policy/seed-published-at"))), "seed timestamp differs from pinned upstream")
	checkMirror(filepath.Join(upstream, "internal/server/inferencecatalog/seed/catalog"), filepath.Join(root, "official"))
	source, _, err := seed.Package()
	must(err)
	pkg, err := catalog.LoadPackage(source)
	must(err)
	require(pkg.Manifest.PublishedAt == strings.TrimSpace(string(read(filepath.Join(trusted, "policy/seed-published-at")))), "wrong seed manifest timestamp")
	checkOfficial(trusted, revision, pkg)
	allowed := loadPolicy(trusted)
	proposed := allowed
	if root != trusted {
		// Validate proposed changes without using them to authorize this PR.
		proposed = loadPolicy(root)
		if !bytes.Equal(read(filepath.Join(root, "policy/verification.json")), read(filepath.Join(trusted, "policy/verification.json"))) {
			fmt.Println("proposed hardware records, pending review")
			checkOfficial(root, revision, pkg)
		}
	}
	// A PR cannot grant itself an exception or silently break existing imports.
	for k := range allowed {
		if !proposed[k] {
			delete(allowed, k)
		}
	}
	must(os.Mkdir(out, 0755))
	must(os.WriteFile(filepath.Join(out, "verification.json"), read(filepath.Join(trusted, "policy/verification.json")), 0644))
	index := []archive{writeArchive(out, archive{Path: "official.gpuworks-catalog.tar.gz", Origin: "official", Versions: []string{revision}}, source)}
	checkEntry(filepath.Join(root, "examples/qwen3-06b"), out, "examples/qwen3-06b.gpuworks-catalog.tar.gz", revision, allowed)
	community := filepath.Join(root, "community")
	plainFiles(community)
	for _, author := range directories(community) {
		for _, name := range directories(filepath.Join(community, author)) {
			item := checkEntry(filepath.Join(community, author, name), out, filepath.Join("community", author, name+".gpuworks-catalog.tar.gz"), revision, allowed)
			index = append(index, item)
		}
	}
	raw, err := json.MarshalIndent(index, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(out, "index.json"), append(raw, '\n'), 0644))
}
