**English** · [简体中文](CONTRIBUTING.zh-CN.md)

# Contribute one or more specs

[Prepare a contribution from a deployment or file with optional API and benchmark evidence](docs/evidence.md)

One PR can include multiple models or variants. Give every spec its own directory and a stable ID. For example, submit `community/alice/qwen-interactive/` and `community/alice/qwen-batch/` together. Each contains a separate submission.json and catalog/. Choose distinct spec names for variants of a model. List evidence, hardware and assets per row in the PR. A failed check blocks the entire batch. Once merged, each submission has its own download and can be withdrawn independently.

See [hardware scope](docs/format.md#hardware-scope) before relaxing a device-name filter.

## Prepare each directory

1. Work privately until the submission is safe to share. For a manual PR use a fork and a branch. For service submissions FlitAI binds the author and opens the PR. Use stable author and slug segments of 1–63 lowercase letters, digits or hyphens, starting with a letter or digit.
2. Start with an example or unpack a platform export. Submit reviewable files including referenced assets. Exclude the outer archive, weights, container images, private URLs, credentials and logs.

```bash
mkdir -p community/alice
cp -R examples/qwen3-06b community/alice/qwen-turing
```

Alternatively, if your build provides the unpack command, use a new catalog directory.

```bash
mkdir -p community/alice/qwen-turing
cp examples/qwen3-06b/submission.json community/alice/qwen-turing/
gpuworks-pack-catalog unpack --input download.gpuworks-catalog.tar.gz --output community/alice/qwen-turing/catalog
```

3. Follow the [format](docs/format.md). Set `source: user`, choose a distinct spec name and verify manifest counts, image alternatives, public weight revisions and every asset hash. Keep the author's guides separate from official files.
4. Fill in the title, license and versions tested. Remove deployment identities and comments before sharing. Use the [build commands](README.md#build-and-test) before opening a branch. Test the generated package on a staging site.
5. Describe GPU topology, engine, inputs, expected output, limitations and untested steps. For changes update the existing PR. See [distribution and withdrawal](docs/publication.md).

## Maintainer review

Compare commands, Starlark, scripts, Docker privileges, plugins, downloads, mounts, environment, documentation and attachment contents. Check redistribution rights and compatibility with existing specs and defaults. Keep identity and moderation changes under maintainer review. CI never launches submitted commands. Approve image exceptions separately with publisher, architecture, digest and migration criteria. PR checks use the base branch's tools and image policy. Recheck verification evidence after upstream changes.

## Optional hardware smoke

Deploy the reviewed spec with defaults on an isolated approved site. Protect the GitHub `gpu-smoke` environment with main-only access and reviewers. Configure HTTPS origin `GPUWORKS_URL` and scoped secret `GPUWORKS_TOKEN`. Dispatch **Hardware smoke** on main with deployment ID, model ID and spec. It checks readiness and template identity and uses GPUWorks' save-as probes. Missing or skipped operations fail the check. Verify commands on every rank, resources, response correctness and streaming separately. The probe does not create a deployment or grant an official verification badge.
