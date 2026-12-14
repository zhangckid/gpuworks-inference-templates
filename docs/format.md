**English** · [简体中文](format.zh-CN.md)

# Native package and repository metadata

```text
community/alice/qwen-turing/
├── submission.json
└── catalog/
    ├── manifest.yaml
    └── models/qwen/qwen3-0.6b/
        ├── model.yaml
        ├── README.en.md       (optional)
        ├── README.zh-CN.md    (optional)
        └── assets/            (when referenced)
```

The following [example](../examples/qwen3-06b/submission.json) stays outside the import package. Use a non-empty list of tested releases (`vYY.M.PATCH`) or the full pinned commit. The license covers the contribution. Verify image and weight licenses independently.

```json
{
  "title": "Qwen3-0.6B on NVIDIA Turing",
  "license": "Apache-2.0",
  "gpuworks": ["d3efd753b0f3333ed7fa11773d68b9bc037da81c"]
}
```

Optionally provide [author-reported evidence](publication.md) in this file (64 KiB total limit).

## Native manifest

```yaml
schema_version: 3
published_at: "2026-12-13T00:32:10Z"
models: 1
specs: 1
```

Community submissions contain one model and one deployable spec without cross-model components. The seed source manifest contains the schema only. The upstream builder adds counts and the last seed change's UTC timestamp (a4a59458e4). Each model.yaml contains a single model. Flat YAML uses a top-level models list.

| Field group | How to fill it in |
| --- | --- |
| Model | Use the canonical `model_id`, `source: user`, title, release date and model configuration. Supply KV memory estimates when known |
| Spec | Stable name, localized display names, engine, image, GPU selection and latency, balanced or throughput scenario |
| Weights | Provide `weights.quantization`, public Hugging Face or ModelScope sources with revisions, and accurate `weight_bytes` |
| Placement | Follow GPUWorks vendor, cc, arch_id and name matching. Use placement for constraints and pd_mode for disaggregation. Resolve node and device selection at deployment |
| Runtime | Review args, env, entrypoint, pre-start steps, resource limits, API operations and health checks. Remove credentials and host-specific paths |
| Files | Keep readme_en and readme_zh_cn model-local. Include only referenced assets. The native package limit is 16 MiB compressed and 64 MiB expanded |

See the [schema](https://github.com/flitai-io/gpuworks/blob/d3efd753b0f3333ed7fa11773d68b9bc037da81c/docs/reference/inference-catalog-spec.md) and [package reference](https://github.com/flitai-io/gpuworks/blob/d3efd753b0f3333ed7fa11773d68b9bc037da81c/docs/reference/inference-catalog-package.md). Unknown fields fail strict import.

## Attachments

Inside the chosen spec, add the following entry. Store the file next to model.yaml under `assets/`. The example contains exactly the seven bytes of `example`, without a trailing newline. Recalculate with `sha256sum assets/config.txt` after edits.

```yaml
assets:
  - file: assets/config.txt
    sha256: 50d858e0985ecc7f60418aaf0cc5ab587f42c2570a884095a9e8ccacd0f6545c
    unpack_to: /opt/example/config.txt
```

The archive starts at manifest.yaml. Absolute source paths, links and undeclared assets are forbidden. The target path is inside the container. Keep a referenced runtime archive intact. Use the native package for import, since flat YAML cannot carry files.

## Images and verification

Check the primary image and every alternative. Prefer `gpuworks/gpuworks-runner:<tag>` on Docker Hub, Quay or swr.cn-southwest-2.myhuaweicloud.com. Match driver, GPU and engine. Transfer images separately to offline sites and retain digests.

Each exception in `policy/images.json` requires models, an exact image with SHA-256, publisher (engine, vendor or model), platforms (linux/amd64 or linux/arm64), migrate_when (or unknown) and a note with reason, hardware, original tag and digest date. The pinned snapshot's 115 nonstandard references include alternatives and confer no community permission. Maintainers review availability and migration criteria.

Each entry in `policy/verification.json` requires model_id, spec, hardware, an HTTPS evidence link and the full gpuworks revision.

## Hardware scope

A deployment export normally pins the tested GPU name. To propose a wider scope, edit the native gpus selector after checking the image, compiled kernels, precision, available memory, device count and topology. An existing name pattern still narrows the match. Keep it for device-specific settings. Retain model exclusions. The repository never rewrites the selector automatically.

The following values are synthetic parser fixtures, not driver recommendations. The first block belongs to the spec in model.yaml. Merge the second into submission.json alongside the required title, license, gpuworks and the [test record and digest](publication.md). Describe evidence for both range boundaries in rationale.

```yaml
gpus:
  vendor: nvidia
  cc: "7.5..7.9"
```

```json
{
  "hardware": {
    "tested_gpu": "Fixture GPU",
    "cc": "7.5",
    "tested_driver": "550.9",
    "min_driver": "550",
    "max_driver_exclusive": "550.100",
    "rationale": "Synthetic CI example only"
  }
}
```

The optional hardware block requires an author-reported test and the digest of the final model.yaml. CI uses the pinned GPUWorks matcher with model exclusions and quantization. NVIDIA submissions with this block must specify an exact CC or a closed interval within one major CC version. Other vendors use an exact arch_id in both the selector and hardware, omitting cc. The tested device must match. A wider match remains a proposal until validated on each target.

Both indexes carry the declaration. Driver versions use one to four numeric components, compared numerically with trailing zeros. The lower bound is inclusive and the upper bound exclusive. Use this only for comparable drivers in the same stack. For example, 550.9 is below 550.100.

```bash
python3 tools/sync.py dist alice/qwen-batch --driver 550.9 --output selected.gpuworks-catalog.tar.gz
```

Supply the actual target version. For declared ranges the sync tool requires --driver on installation. Explicit checks reject missing ranges or out-of-range drivers. The tool does not probe devices. GPUWorks does not enforce this metadata on direct imports or scheduling. Keep the native selector conservative if an unverified combination might fail.
