**English** · [简体中文](README.zh-CN.md)

# GPUWorks inference templates

[Prepare a contribution from a deployment or file with optional API and benchmark evidence](docs/evidence.md)

Browse [model guides](docs/models.md), [contribute a spec](CONTRIBUTING.md), check the [native format](docs/format.md) or integrate the [FlitAI feed](docs/publication.md).

A **model** groups deployment choices by `model_id`. A **spec** describes one choice of engine, hardware, weights and startup configuration. A PR can include multiple submissions, each packaging one spec. See [hardware scope and driver checks](docs/format.md#hardware-scope). Weights, container images and runtimes must be obtained separately.

| Source | What it establishes |
| --- | --- |
| `official/` | Exact [GPUWorks snapshot](https://github.com/flitai-io/gpuworks/tree/d3efd753b0f3333ed7fa11773d68b9bc037da81c/internal/server/inferencecatalog/seed/catalog) with 417 models, 1,360 specs, 333 guides, 28 assets and one manifest |
| Official verification | Only the model, spec, hardware and GPUWorks revision backed by an evidence link in `policy/verification.json`. Initially empty |
| `community/<author>/<slug>/` | Community submission reviewed for distribution. Test records are author-reported |
| `examples/qwen3-06b/` | Importable Turing sample, excluded from both indexes |

## Try Qwen3-0.6B

In **Inference templates → Import**, select `examples/qwen3-06b.gpuworks-catalog.tar.gz` from the internal Catalog artifact. Find `sample-turing` under `qwen/qwen3-0.6b`. Review any collision with an existing user spec before replacing it. This example targets NVIDIA CC 7.5–7.9 with half computation. Check hardware, image and weights before deployment.

For a public spec, choose the **package** to include its guides and assets. Flat YAML is available only for specs without assets. Import the package intact. The full official archive belongs in **Settings → Version and updates** on a compatible site. Check the catalog version first. These files do not include signed platform release metadata.

## Build and test

Use Linux, Git, Python 3.9+ and the Go version in GPUWorks' go.mod. Start with a clean, separate checkout and a new output directory.

```bash
git clone https://github.com/flitai-io/gpuworks.git ../gpuworks-source
git -C ../gpuworks-source checkout --detach "$(cat UPSTREAM)"
tools/check.sh ../gpuworks-source . dist
python3 tools/check_public.py . dist/public
python3 tools/test.py ../gpuworks-source
```

- **Website** — only `dist/public/` is intended for review for public distribution. Read [publication rules](docs/publication.md) before hosting it.
- **Internal/offline** — `dist/index.json` lists the full official archive and active community archives with relative paths, compatibility and SHA-256. The original official tree and archive contain historical internal registry references. Keep the source mirror and full artifact private. Review redistribution rights and public availability separately.
- **Compatibility** — the pinned reader accepts schemas 1–3. Submit schema 3. Keep matching historical snapshots for older readers. Changing the manifest number cannot downgrade a package. CI verifies the pinned parser, not every declared deployment version.

## Sync an internal catalog

Keep the directory layout on a controlled HTTPS origin or copy it offline. Obtain the index digest independently from the approved build. Replace `alice/qwen` with a listed ID. The initial index contains only the official archive.

```bash
python3 tools/sync.py dist
python3 tools/sync.py dist alice/qwen --output selected.gpuworks-catalog.tar.gz
python3 tools/sync.py dist alice/qwen --index-sha256 "$REVIEWED_SHA256" --site "$GPUWORKS_URL"
python3 tools/sync.py dist alice/qwen --index-sha256 "$REVIEWED_SHA256" --site "$GPUWORKS_URL" --install
```

The last two commands use `GPUWORKS_TOKEN` and the site HTTPS origin. Preview first. Explicit installation imports a user template and stops on conflicts. It never deploys a model.

## Maintain the snapshot

Replace `official/` from the reviewed commit's `internal/server/inferencecatalog/seed/catalog`. Update `UPSTREAM`, the last seed change's UTC author time in `policy/seed-published-at`, sample compatibility and verification evidence together. Test on a trusted branch and retain historical tags and packages. Protect main, require Catalog / validate and maintainer approval for policy, workflows, tools and snapshots. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
