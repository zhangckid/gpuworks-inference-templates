package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gpuworks.ai/gpuworks/internal/server/chipmatch"
	catalog "gpuworks.ai/gpuworks/internal/server/inferencecatalog"
)

// Keep the author's measurements separate from the native deployment predicate.
// Driver constraints are repository metadata, not GPUWorks scheduling fields.
type hardware struct {
	Name   string `json:"tested_gpu"`
	Driver string `json:"tested_driver"`
	CC     string `json:"cc,omitempty"`
	ArchID string `json:"arch_id,omitempty"`
	Min    string `json:"min_driver"`
	Until  string `json:"max_driver_exclusive"`
	Reason string `json:"rationale"`
}

var driverPattern = regexp.MustCompile(`^[0-9]{1,6}([.][0-9]{1,6}){0,3}$`)
var ccPattern = regexp.MustCompile(`^[0-9]{1,2}[.][0-9]$`)

func driverParts(id, version string) []int {
	require(driverPattern.MatchString(version), "%s: invalid numeric driver version", id)
	parts := make([]int, 4)
	for i, p := range strings.Split(version, ".") {
		n, err := strconv.Atoi(p)
		must(err)
		parts[i] = n
	}
	return parts
}

func checkHardware(id string, entry submission, model catalog.InferenceModel) {
	h := entry.Hardware
	if h == nil {
		return
	}
	require(entry.Record != "" && strings.TrimSpace(h.Name) != "" && strings.TrimSpace(h.Reason) != "", "%s: hardware claims require a test record, tested GPU and rationale", id)
	driver := driverParts(id, h.Driver)
	require(slices.Compare(driverParts(id, h.Min), driver) <= 0 && slices.Compare(driver, driverParts(id, h.Until)) < 0, "%s: tested driver outside declared range", id)
	spec := model.Specs[0]
	g := spec.GPUs
	if g.Vendor == "nvidia" {
		// A range across major architectures needs a separate, tested submission.
		lo, hi, span := strings.Cut(g.CC, "..")
		if !span {
			hi = lo
		}
		require(ccPattern.MatchString(h.CC) && ccPattern.MatchString(lo) && ccPattern.MatchString(hi) &&
			strings.Split(lo, ".")[0] == strings.Split(hi, ".")[0], "%s: declare bounded NVIDIA CC within one major version", id)
	} else {
		require(g.ArchID != "" && h.ArchID != "" && g.CC == "" && h.CC == "", "%s: exact arch_id required for non-NVIDIA hardware", id)
	}
	gpu := chipmatch.ReportedGPU(h.Name, g.Vendor, h.ArchID, h.CC)
	raw, err := json.Marshal(model.Unsupported)
	must(err)
	excluded, err := chipmatch.DecodeUnsupported(string(raw))
	must(err)
	predicate := chipmatch.Predicate{Vendor: g.Vendor, CC: g.CC, ArchID: g.ArchID, Name: g.Name}
	err = chipmatch.ValidateSpec(gpu, chipmatch.Spec{Name: spec.Name, GPUs: predicate, Quantization: spec.Weights.Quantization}, excluded)
	require(err == nil, "%s: tested GPU outside declared selector: %v", id, err)
}
