**English** · [简体中文](pull_request_template.zh-CN.md)

## Submissions

Add a row for each directory in this PR. Repeat the details below when they differ.

| Author/slug | Model and spec | Tested GPU and driver | Proposed scope and rationale | Assets and evidence |
| --- | --- | --- | --- | --- |
| | | | | |

## Model and spec

- Submission ID, model ID, spec, purpose and change
- GPUWorks revision, engine, primary image and alternatives
- GPU model, topology and resource assumptions
- Test steps, results, redacted evidence and limitations

## Review checklist

- [ ] Declared source, version and license in the native format
- [ ] Ran catalog checks and verified documentation, asset digests and standalone import
- [ ] Checked image sources, weight licenses and revisions
- [ ] Explained scripts, plugins, privileges, environment, network and mounts
- [ ] Removed credentials, personal identifiers, internal dependencies, image archives and weights
- [ ] Checked existing specs, defaults and deployments
- [ ] For withdrawal or restoration, included the exact submission ID and a safe public reason
- [ ] Redacted [evidence](../docs/evidence.md) and described the entry, workload, concurrency, peak memory method and limitations.
