**English** · [简体中文](publication.zh-CN.md)

# Publishing a model catalog

## Responsibilities

| Owner | Responsibility |
| --- | --- |
| This repository | Review a single spec and its files together, check the pinned native parser and policy, build downloads, record provenance and withdrawal decisions |
| GPUWorks | Export one spec, strip comments and deployment identifiers before submission, check local permissions, show risks before import and retain existing local copies |
| FlitAI service | Authenticate the author, bind the submission to a PR and revision, preflight before creating a branch, verify and deduplicate webhook events, host reviewed files and notify clients |
| Maintainers | Review execution behavior, licenses, evidence and public availability. Approve exceptions and withdrawals. Optional AI review requires a separate integration |

A public PR can be read before CI runs. Run the checks in a private workspace first. The current mirror includes historical private registry names. Do not turn this mirror public. A public source repository requires a sanitized baseline and a new mirror policy.

## Read a snapshot

After validation, a main push produces the **flitai-public** artifact. Read `catalog.json` at its root. Require schema 1, check the workflow commit against the approved main revision and use the pinned GPUWorks commit for compatibility. Local builds may omit commit. The private **gpuworks-catalog** artifact uses the original index and must stay restricted.

1. Group by `models[model_id]`. Match filters on one row using its summary (engine, GPU selector and quantization). Models with only community specs are included. Component-only models have no standalone card.
2. Bind each stable `submission_id` to its author. Community IDs use `author/slug`, official IDs use `official/model_id/spec`. Keep service IDs mapped separately. Treat path names as labels, never identity proof. Different authors can use the same spec name.
3. For ACTIVE rows verify the relative download against sha256. Read the actual model.yaml inside the package for full details and show its own guides. Use the optional yaml and yaml_sha256 fields for a flat download when no assets are needed. Display warnings as escaped text with field, value and reason. Keep the artifact path scoped to the revision.
4. Stage and verify the entire snapshot before switching the live catalog. Preserve the previous version on failure. Merge means PUBLISHING. Only the service can confirm PUBLISHED after sync. Retire previous download URLs and purge stale caches on withdrawal.

## Review and withdrawal

Reject private or local sources, missing files, mismatched digests and suspect text. Checks are heuristic and inspect gzip payloads up to 64 MiB. They cannot certify public reachability, inspect every nested format or replace manual review. The existing image gate is stricter than the PRD. Only approved digest-pinned third-party images pass. Review custom commands, privileges, remote code and incomplete memory estimates. Official entries that cannot be distributed retain a SUMMARY_ONLY card.

Optional `submission.json` fields `test_record` and `test_config_sha256` travel together. Remove deployment names and IDs before committing. Use the SHA-256 of the submitted model.yaml bytes. Update or omit both fields when the configuration changes. Display the record as **author-reported**, without interpreting Markdown or granting verification.

To stop distribution, maintainers add an entry to `policy/distribution.json` in a separate PR. Keep the submission directory for history.

```json
{"alice/qwen": {"state": "REVOKED", "reason": "Runtime image withdrawn by its publisher"}}
```

DELISTED hides a listing. REVOKED also requires a visible safety notice. Both suppress new downloads in both indexes. Remove the decision by reviewed PR to restore distribution. Existing imports and historical artifacts require separate handling. Never put confidential details in the public reason.
