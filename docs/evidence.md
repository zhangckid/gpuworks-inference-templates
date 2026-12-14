**English** · [简体中文](evidence.zh-CN.md)

# Prepare a contribution with optional evidence

Run from the template repository after [checking out the pinned GPUWorks source](../README.md#build-and-test). Use a private workspace. Every command creates one new directory under `community/<author>/<slug>/`. An existing directory is never intentionally replaced. Review all files before opening a PR. The tool does not publish anything.

| Layer | Input | Published content |
| --- | --- | --- |
| Required configuration | One flat YAML, native package or running deployment | A native model and spec, including engine arguments, image, weight references and any files supplied by the package |
| Optional functional record | `--with-checks` with a deployment | GPU and capacity, driver when reported, engine, image, operation results and skipped checks |
| Optional performance record | `--benchmark ID` with a deployment | One existing completed run and its concurrency points, including mean TTFT and TPOT, throughput and optional author-reported peak memory |

## From a file

Choose the native package when there are assets. Use a single-spec package with its own files. The tool parses it with the pinned GPUWorks library and rebuilds the catalog in a staging directory. It removes YAML comments, uses the slug as the spec name and marks the model as user-owned. Images and weights remain references.

```bash
python3 tools/contribute.py ../gpuworks-source alice/qwen-file \
  --title "Qwen3 0.6B" --yaml exported.yaml

python3 tools/contribute.py ../gpuworks-source alice/qwen-assets \
  --title "Qwen3 with assets" --package exported.gpuworks-catalog.tar.gz
```

## From GPUWorks

Set `GPUWORKS_URL` to the trusted HTTPS site origin. Supply an authorized read token through `GPUWORKS_TOKEN` in the shell environment. Keep credentials out of Git. Replace 37 and 99 with your own IDs.

```bash
python3 tools/contribute.py ../gpuworks-source alice/qwen-tested \
  --title "Qwen3 0.6B on Turing" --deployment 37 --with-checks

python3 tools/contribute.py ../gpuworks-source alice/qwen-bench \
  --title "Qwen3 0.6B concurrency sweep" --deployment 37 \
  --with-checks --benchmark 99
```

The deployment export runs GPUWorks' existing API probes. Omit both optional flags to keep only the configuration, or use either independently. This does not start a benchmark. File imports cannot inherit measurements from an unrelated deployment. The pinned deployment export cannot export attached files, multi-node or PD deployments. Use the native file route for supported attachment packages.

The client checks that the benchmark is complete, has no warnings, and matches the single current running instance. It compares deployment, instance, engine, image, launch arguments, entrypoint, command mode, Docker arguments, environment and GPU indexes/count, then rechecks instance identity and deployment revision across the export. Redacted or missing facts can prevent association. External endpoints, incomplete points and replaced instances are ineligible. The checks do not establish identical background load or unchanged mutable image contents.

## Read the results

- `submission.json` contains optional `test_record` and `benchmark`. Each is bound to the SHA-256 of the generated model.yaml. After changes, regenerate the evidence or omit it. Do not just update the hash. Asset hashes are part of the model.
- Performance points preserve sequence, concurrency, successes, errors, average input/output lengths, mean TTFT and TPOT (ms), output and total throughput (tokens/s). The entry identifies direct instance or gateway measurements. Include workload details in the PR.
- Card capacity is **not peak usage**. GPUWorks' benchmark response lacks measured peaks. Only if measured separately, append e.g. `--peak 0=17000` for a peak of 17,000 MiB per GPU at point sequence 0. Repeat for other points. Unknown peaks remain absent. Record the measurement method in the PR.
- The public feed stores this data under the spec's metadata. The internal index references `records/<author>/<slug>.json` with records_sha256. Verify the digest before use. Native import files remain compatible and contain no benchmark history.
- CI renders a review summary. Claims are author-reported. The client does not publish raw API replies, benchmark prompts, deployment or run IDs, instance UUIDs or environment snapshots. Manually review template arguments, assets and documentation before sharing.
