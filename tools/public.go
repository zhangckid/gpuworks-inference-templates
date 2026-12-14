package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"path"
	"regexp"
	"strings"

	catalog "gpuworks.ai/gpuworks/internal/server/inferencecatalog"
)

type decision struct {
	State  string `json:"state"`
	Reason string `json:"reason"`
}
type warning struct {
	Field  string `json:"field"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}
type summary struct {
	Engine       string              `json:"engine"`
	GPUs         catalog.GPUSelector `json:"gpus"`
	Quantization string              `json:"quantization,omitempty"`
}
type listing struct {
	Summary  *summary    `json:"summary,omitempty"`
	YAML     string      `json:"yaml,omitempty"`
	YAMLHash string      `json:"yaml_sha256,omitempty"`
	ID       string      `json:"submission_id"`
	Origin   string      `json:"origin"`
	Author   string      `json:"author"`
	Spec     string      `json:"spec"`
	State    string      `json:"state"`
	Reason   string      `json:"reason,omitempty"`
	Metadata *submission `json:"metadata,omitempty"`
	Download string      `json:"download,omitempty"`
	Digest   string      `json:"sha256,omitempty"`
	Warnings []warning   `json:"warnings,omitempty"`
}
type feed struct {
	Schema   int                  `json:"schema"`
	Commit   string               `json:"commit,omitempty"`
	Upstream string               `json:"gpuworks"`
	Models   map[string][]listing `json:"models"`
}

var private = regexp.MustCompile(`(?i)(\b(registry\.zstack\.ai|reg\.docker\.alibaba-inc\.com|zstack\.io|localhost)\b|\.(local|internal)\b|://[^/\s]+@|(?:^|[^a-z0-9])(?-i:hf_[a-zA-Z0-9]{8,}|sk-[a-zA-Z0-9_-]{8,})|(?:\btoken|[_-](?-i:TOKEN)|secret|password|api[_-]?key|signature|credential)["']?\s*[:=]|--(?:api[-_]key|password|token)\s|/(?:home|root|Users)/)`)
var address = regexp.MustCompile(`(?:\d{1,3}\.){3}\d{1,3}|[a-fA-F0-9:]*::[a-fA-F0-9:.]*|[a-fA-F0-9]{1,4}(?::[a-fA-F0-9]{1,4}){7}`)
var deployment = regexp.MustCompile(`(?im)^\s*[-*]?\s*(deployment|部署名?称?)\s*[:：]`)

func sensitive(data []byte) bool {
	if private.Match(data) {
		return true
	}
	for _, raw := range address.FindAllString(string(data), -1) {
		ip, err := netip.ParseAddr(raw)
		if err == nil {
			ip = ip.Unmap()
			if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() && ip.Is4() {
				return true
			}
		}
	}
	return false
}

// Inspect gzip payloads in memory without extracting files or running plugins.
func unsafeFile(data []byte) bool {
	if !bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		return sensitive(data)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return true
	}
	defer r.Close()
	const limit = 64 << 20
	plain, err := io.ReadAll(io.LimitReader(r, limit+1))
	return err != nil || len(plain) > limit || sensitive(plain)
}

func review(s catalog.InferenceSpec) []warning {
	var risks []warning
	add := func(field, value, reason string) {
		if value != "" {
			risks = append(risks, warning{field, value, reason})
		}
	}
	for i, image := range append([]string{s.Image}, s.ImageSources...) {
		if !official.MatchString(image) {
			field := "image"
			if i > 0 {
				field = fmt.Sprintf("image_sources[%d]", i-1)
			}
			add(field, image, "Third-party image")
		}
	}
	add("pre_start_script", s.PreStartScript, "Runs before startup")
	add("pre_start_argv", strings.Join(s.PreStartArgv, " "), "Runs before startup")
	add("manual_command", s.ManualCommand, "Replaces launch command")
	add("entrypoint", strings.Join(s.Entrypoint, " "), "Overrides entrypoint")
	add("docker_args", strings.Join(s.DockerArgs, " "), "Check permissions and mounts")
	for _, arg := range s.Args {
		if strings.Contains(arg, "--trust-remote-code") {
			add("args", arg, "Runs model code")
		}
	}
	if s.WeightBytes <= 0 {
		risks = append(risks, warning{"weight_bytes", "0", "Incomplete memory estimate"})
	}
	return risks
}

// Rebuild from typed data so comments and files belonging to sibling specs never ship.
func project(out string, source fs.FS, model catalog.InferenceModel, at string, allowed map[ref]bool, row *listing) string {
	s := model.Specs[0]
	card := summary{s.Engine, s.GPUs, s.Weights.Quantization}
	raw, err := json.Marshal(card)
	must(err)
	if sensitive(raw) {
		return "sensitive summary"
	}
	row.Summary = &card
	for name := range s.Env {
		key := strings.ToUpper(name)
		if key == "TOKEN" || strings.HasSuffix(key, "_TOKEN") {
			return "sensitive environment"
		}
	}
	if len(s.Components) > 0 {
		return "cross-model components"
	}
	if len(s.Weights.Sources) == 0 {
		return "missing public weights"
	}
	for _, w := range s.Weights.Sources {
		if (w.Provider != "huggingface" && w.Provider != "modelscope") || w.RepoID == "" {
			return "public weights required"
		}
	}
	for _, image := range append([]string{s.Image}, s.ImageSources...) {
		if !official.MatchString(image) && !allowed[ref{model.ModelID, image}] {
			return "image not approved"
		}
	}
	files := map[string][]byte{}
	names := []string{model.ReadmeEN, model.ReadmeZHCN}
	for _, asset := range s.Assets {
		names = append(names, asset.File)
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		key := path.Join("models", model.ModelID, name)
		data, err := fs.ReadFile(source, key)
		must(err)
		if unsafeFile(data) {
			return "sensitive attachment or documentation"
		}
		files[key] = data
	}
	data, err := catalog.MarshalModelYAML(model)
	must(err)
	if sensitive(data) {
		return "sensitive configuration"
	}
	if row.Origin == "example" {
		return ""
	}
	single, err := catalog.BuildPackageFS(at, catalog.FlatCatalog{Models: []catalog.InferenceModel{model}}, files)
	must(err)
	file := fmt.Sprintf("files/%x.gpuworks-catalog.tar.gz", sha256.Sum256([]byte(row.ID)))
	item := writeArchive(path.Join(out, "public"), archive{Path: file}, single)
	row.Download = file
	row.Digest = item.SHA256
	row.Warnings = review(s)
	if len(s.Assets) == 0 {
		model.ReadmeEN, model.ReadmeZHCN = "", ""
		yaml, err := catalog.MarshalYAML(catalog.FlatCatalog{Models: []catalog.InferenceModel{model}})
		must(err)
		_, err = catalog.ParseYAML(yaml)
		must(err)
		row.YAML = fmt.Sprintf("files/%x.yaml", sha256.Sum256([]byte(row.ID)))
		row.YAMLHash = fmt.Sprintf("%x", sha256.Sum256(yaml))
		must(os.WriteFile(path.Join(out, "public", row.YAML), yaml, 0644))
	}
	return ""
}

func (f *feed) addOfficial(out string, source fs.FS, pkg catalog.Package, allowed map[ref]bool) {
	for _, model := range pkg.Catalog.Models {
		for _, s := range model.Specs {
			if sensitive([]byte(model.ModelID + " " + s.Name)) {
				continue
			}
			single := model
			single.Specs = []catalog.InferenceSpec{s}
			row := listing{ID: "official/" + model.ModelID + "/" + s.Name, Author: "GPUWorks", Origin: "official", State: "ACTIVE", Spec: s.Name}
			if reason := project(out, source, single, pkg.Manifest.PublishedAt, allowed, &row); reason != "" {
				row.State = "SUMMARY_ONLY"
				row.Reason = reason
			}
			f.Models[model.ModelID] = append(f.Models[model.ModelID], row)
		}
	}
}

func (f *feed) save(out string) {
	raw, err := json.MarshalIndent(f, "", "  ")
	must(err)
	must(os.MkdirAll(path.Join(out, "public"), 0755))
	must(os.WriteFile(path.Join(out, "public/catalog.json"), append(raw, '\n'), 0644))
}
