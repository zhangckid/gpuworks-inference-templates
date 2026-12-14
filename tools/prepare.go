package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	catalog "gpuworks.ai/gpuworks/internal/server/inferencecatalog"
)

type measurement struct {
	Seq         *int     `json:"seq"`
	Concurrency int      `json:"concurrency"`
	Input       *float64 `json:"actual_isl"`
	Output      *float64 `json:"actual_osl"`
	Success     int      `json:"success"`
	Errors      *int     `json:"errors"`
	TTFT        *float64 `json:"avg_ttft"`
	TPOT        *float64 `json:"avg_tpot"`
	Throughput  *float64 `json:"output_tput"`
	Total       *float64 `json:"total_tput"`
	Peak        *int     `json:"reported_peak_mib_per_gpu,omitempty"`
}

type benchmark struct {
	Config   string        `json:"config_sha256"`
	Entry    string        `json:"entry"`
	Ended    string        `json:"ended_at"`
	Cards    int           `json:"num_gpus"`
	GPU      string        `json:"gpu"`
	Capacity int           `json:"capacity_mib_per_gpu"`
	Points   []measurement `json:"points"`
}

func checkBenchmark(root string, b *benchmark, hash string) {
	if b == nil {
		return
	}
	require(b.Config == hash, "%s: stale benchmark", root)
	_, err := time.Parse(time.RFC3339, b.Ended)
	require(err == nil && (b.Entry == "gateway" || b.Entry == "instance") && b.Cards > 0 && strings.TrimSpace(b.GPU) != "" && b.Capacity > 0 && len(b.Points) > 0, "%s: invalid benchmark context", root)
	seen := map[int]bool{}
	for _, p := range b.Points {
		require(p.Seq != nil && *p.Seq >= 0 && !seen[*p.Seq] && p.Concurrency > 0 && p.Success > 0 && p.Errors != nil && *p.Errors >= 0, "%s: invalid benchmark point", root)
		seen[*p.Seq] = true
		for _, v := range []*float64{p.Input, p.Output, p.TTFT, p.TPOT, p.Throughput, p.Total} {
			require(v != nil && *v >= 0, "%s: missing or negative benchmark metric", root)
		}
		require(*p.Total >= *p.Throughput && *p.Throughput > 0 && *p.Output > 0 && (p.Peak == nil || (*p.Peak > 0 && *p.Peak <= b.Capacity)), "%s: inconsistent throughput or peak memory", root)
	}
}

// All private API responses are filtered by the client before this command.
// Rebuild a single native package rather than copying arbitrary archive paths.
func prepare(trusted, out string) {
	var in struct {
		Title, Slug, YAML, Package, Record, Model, Engine, Image string
		Benchmark                                                *benchmark
	}
	dec := json.NewDecoder(io.LimitReader(os.Stdin, 32<<20))
	dec.DisallowUnknownFields()
	must(dec.Decode(&in))
	require(dec.Decode(new(any)) == io.EOF && slug.MatchString(in.Slug) && (in.YAML == "") != (in.Package == ""), "invalid submission input")
	var flat catalog.FlatCatalog
	var source fs.FS
	var err error
	if in.Package != "" {
		file, err := os.Open(in.Package)
		must(err)
		archive, err := catalog.ReadPackageArchive(file)
		must(err)
		must(file.Close())
		flat = archive.Package.Catalog
		source = archive.FS
	} else {
		flat, err = catalog.ParseYAML([]byte(in.YAML))
		must(err)
	}
	require(len(flat.Models) == 1 && len(flat.Models[0].Specs) == 1, "expected one model and spec")
	m := &flat.Models[0]
	s := &m.Specs[0]
	if in.Record != "" || in.Benchmark != nil {
		require(in.Model == m.ModelID && in.Engine == s.Engine && in.Image == s.Image, "evidence differs from exported model, image or engine")
	}
	m.Source = "user"
	// GPUWorks generates a name ending in the internal deployment ID.
	s.Name = in.Slug
	files := map[string][]byte{}
	if source != nil {
		must(fs.WalkDir(source, ".", func(name string, item fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if item.IsDir() || name == "manifest.yaml" || name == "models/"+m.ModelID+"/model.yaml" {
				return nil
			}
			data, err := fs.ReadFile(source, name)
			if err != nil {
				return err
			}
			files[name] = data
			return nil
		}))
	}
	pkg, err := catalog.BuildPackageFS(time.Now().UTC().Format(time.RFC3339), flat, files)
	must(err)
	data, err := fs.ReadFile(pkg, "models/"+m.ModelID+"/model.yaml")
	must(err)
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	revision := strings.TrimSpace(string(read(filepath.Join(trusted, "UPSTREAM"))))
	entry := submission{Title: in.Title, License: "Apache-2.0", Versions: []string{revision}, Record: in.Record, Benchmark: in.Benchmark}
	if entry.Record != "" {
		entry.Config = hash
	}
	if entry.Benchmark != nil {
		entry.Benchmark.Config = hash
	}
	raw, err := json.MarshalIndent(entry, "", "  ")
	must(err)
	must(os.Mkdir(out, 0700))
	must(os.CopyFS(filepath.Join(out, "catalog"), pkg))
	must(os.WriteFile(filepath.Join(out, "submission.json"), append(raw, 10), 0644))
	checkEntry(out, filepath.Dir(out), "validated.gpuworks-catalog.tar.gz", revision, loadPolicy(trusted), nil, "example/"+in.Slug, decision{})
}
