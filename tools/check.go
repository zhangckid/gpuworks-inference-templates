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
	Benchmark *benchmark `json:"benchmark,omitempty"`
	Hardware  *hardware  `json:"hardware,omitempty"`
	Record    string     `json:"test_record,omitempty"`
	Config    string     `json:"test_config_sha256,omitempty"`
	Title     string     `json:"title"`
	License   string     `json:"license"`
	Versions  []string   `json:"gpuworks"`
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
	Records    string    `json:"records,omitempty"`
	RecordsSHA string    `json:"records_sha256,omitempty"`
	Hardware   *hardware `json:"hardware,omitempty"`
	Path       string    `json:"path"`
	SHA256     string    `json:"sha256"`
	Origin     string    `json:"origin"`
	Versions   []string  `json:"gpuworks"`
	Model      string    `json:"model_id,omitempty"`
	Spec       string    `json:"spec,omitempty"`
	Title      string    `json:"title,omitempty"`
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
	if item.Origin != "" {
		fmt.Printf("%s  %s\n", item.SHA256, item.Path)
	}
	return item
}

func checkEntry(root, output, dest, revision string, allowed map[ref]bool, f *feed, id string, d decision) archive {
	fmt.Println("checking", root)
	for _, file := range plainFiles(root) {
		require(file == "submission.json" || strings.HasPrefix(file, "catalog/"), "%s: unexpected file %s", root, file)
		info, err := os.Stat(filepath.Join(root, file))
		must(err)
		require(info.Size() <= 64<<20 && (file != "submission.json" || info.Size() <= 65536), "%s: file too large", file)
		require(!unsafeFile(read(filepath.Join(root, file))), "%s: sensitive content", file)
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
	require(len(pkg.Catalog.Models) == 1, "%s: cross-model components", root)
	model := pkg.Catalog.Models[0]
	require(model.Source == "user", "%s: community model must declare source: user", root)
	spec := model.Specs[0]
	meta, err := json.Marshal(entry)
	must(err)
	require(!sensitive(meta), "%s: sensitive metadata", root)
	data := read(filepath.Join(dir, "models", model.ModelID, "model.yaml"))
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	checkBenchmark(root, entry.Benchmark, hash)
	if entry.Record != "" || entry.Config != "" {
		require(strings.TrimSpace(entry.Record) != "" && !deployment.MatchString(entry.Record), "%s: remove deployment identifiers", root)
		require(hash == entry.Config, "%s: stale test record", root)
	}
	checkHardware(id, entry, model)
	author, _, _ := strings.Cut(id, "/")
	row := listing{ID: id, Origin: "community", Author: author, State: "ACTIVE", Spec: spec.Name, Metadata: &entry}
	if f == nil {
		row.Origin = "example"
	}
	require(!sensitive([]byte(model.ModelID+" "+spec.Name)), "%s: sensitive identity", root)
	if d.State != "" {
		row.Metadata = nil
		row.State = d.State
		row.Reason = d.Reason
		f.Models[model.ModelID] = append(f.Models[model.ModelID], row)
		return archive{}
	}
	reason := project(output, os.DirFS(dir), model, pkg.Manifest.PublishedAt, allowed, &row)
	require(reason == "", "%s: %s", root, reason)
	if f != nil {
		f.Models[model.ModelID] = append(f.Models[model.ModelID], row)
	}
	fmt.Printf("社区提交 %s/%s GPUWorks %v\n", model.ModelID, spec.Name, entry.Versions)
	item := archive{Hardware: entry.Hardware, Path: dest, Origin: "community", Model: model.ModelID, Spec: spec.Name, Title: entry.Title, Versions: entry.Versions}
	if f != nil && (entry.Record != "" || entry.Benchmark != nil) {
		item.Records = "records/" + id + ".json"
		item.RecordsSHA = fmt.Sprintf("%x", sha256.Sum256(meta))
		path := filepath.Join(output, item.Records)
		must(os.MkdirAll(filepath.Dir(path), 0755))
		must(os.WriteFile(path, meta, 0644))
	}
	return writeArchive(output, item, os.DirFS(dir))
}

func directories(root string) []string {
	entries, err := os.ReadDir(root)
	must(err)
	var names []string
	for _, e := range entries {
		if (e.Name() == "README.md" || e.Name() == "README.zh-CN.md") && e.Type().IsRegular() {
			continue
		}
		require(e.IsDir() && slug.MatchString(e.Name()), "%s: invalid directory %s", root, e.Name())
		names = append(names, e.Name())
	}
	return names
}

func main() {
	log.SetFlags(0)
	if len(os.Args) == 4 && os.Args[1] == "--prepare" {
		prepare(os.Args[2], os.Args[3])
		return
	}
	require(len(os.Args) == 5, "expected upstream, trusted repo, candidate, output")
	upstream, trusted, root, out := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	revision := strings.TrimSpace(string(read(filepath.Join(trusted, "UPSTREAM"))))
	plainFiles(filepath.Join(root, "policy"))
	plainFiles(filepath.Join(root, "examples"))
	require(bytes.Equal(read(filepath.Join(root, "UPSTREAM")), read(filepath.Join(trusted, "UPSTREAM"))), "UPSTREAM changed: update trusted policy separately via maintainer review")
	require(bytes.Equal(read(filepath.Join(root, "policy/seed-published-at")), read(filepath.Join(trusted, "policy/seed-published-at"))), "seed timestamp differs from pinned upstream")
	checkMirror(filepath.Join(upstream, "internal/server/inferencecatalog/seed/catalog"), filepath.Join(root, "official"))
	allowed := loadPolicy(trusted)
	proposed := allowed
	if root != trusted {
		// Validate proposed changes without using them to authorize this PR.
		proposed = loadPolicy(root)

	}
	// A PR cannot grant itself an exception or silently break existing imports.
	for k := range allowed {
		if !proposed[k] {
			delete(allowed, k)
		}
	}
	must(os.Mkdir(out, 0755))
	must(os.WriteFile(filepath.Join(out, "verification.json"), read(filepath.Join(trusted, "policy/verification.json")), 0644))
	index := make([]archive, 1)
	checkEntry(filepath.Join(root, "examples/qwen3-06b"), out, "examples/qwen3-06b.gpuworks-catalog.tar.gz", revision, allowed, nil, "examples/qwen", decision{})
	f := feed{Schema: 1, Commit: os.Getenv("GITHUB_SHA"), Upstream: revision, Models: map[string][]listing{}}
	var decisions map[string]decision
	metadata(filepath.Join(root, "policy/distribution.json"), &decisions)
	for id, d := range decisions {
		require((d.State == "DELISTED" || d.State == "REVOKED") && strings.TrimSpace(d.Reason) != "" && !sensitive([]byte(d.Reason)), "invalid distribution decision for %s", id)
	}
	community := filepath.Join(root, "community")
	plainFiles(community)
	for _, author := range directories(community) {
		for _, name := range directories(filepath.Join(community, author)) {
			id := author + "/" + name
			item := checkEntry(filepath.Join(community, author, name), out, filepath.Join("community", author, name+".gpuworks-catalog.tar.gz"), revision, allowed, &f, id, decisions[id])
			delete(decisions, id)
			if item.Path != "" {
				index = append(index, item)
			}
		}
	}
	require(len(decisions) == 0, "unknown distribution target")
	source, _, err := seed.Package()
	must(err)
	pkg, err := catalog.LoadPackage(source)
	must(err)
	require(pkg.Manifest.PublishedAt == strings.TrimSpace(string(read(filepath.Join(trusted, "policy/seed-published-at")))), "wrong seed manifest timestamp")
	checkOfficial(trusted, revision, pkg)
	if root != trusted {
		if !bytes.Equal(read(filepath.Join(root, "policy/verification.json")), read(filepath.Join(trusted, "policy/verification.json"))) {
			fmt.Println("proposed hardware records, pending review")
			checkOfficial(root, revision, pkg)
		}
	}
	index[0] = writeArchive(out, archive{Path: "official.gpuworks-catalog.tar.gz", Origin: "official", Versions: []string{revision}}, source)
	f.addOfficial(out, source, pkg, allowed)
	f.save(out)
	raw, err := json.MarshalIndent(index, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(out, "index.json"), append(raw, '\n'), 0644))
}
