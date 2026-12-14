**English** · [简体中文](../official/models/deepseek-ai/deepseek-v4-flash/README.zh-CN.md)

# DeepSeek-V4-Flash

## Hygon K100_AI · INT8 W8A8 · TP8

The spec uses the Hygon SGLang image and the pinned ModelScope W8A8 weights. TP8 can run on one eight-card node or two four-card nodes. The reported run used two nodes with four K100_AI devices each, about 64 GiB per device, and TCP between nodes (`NCCL_IB_DISABLE=1`).

The launch settings were `--context-length 524288`, `--mem-fraction-static 0.8`, `--attention-backend dsv4` and `--page-size 256`. The engine reported a shared KV pool of 922,624 tokens. A single request processed 524,160 input tokens and generated 64 tokens in 769.24 seconds.

### Performance with 100K input tokens

On 2026-12-02, benchmark-a-fixed.py ran once per concurrency level through the GPUWorks gateway. Each request used 100,000 input tokens and 200 output tokens with ignore_eos enabled. Inputs were independently generated and checked against the service tokenizer. Prefix-cache hit counts are unknown.

| Concurrency | Success | Mean TTFT (s) | Mean TPOT (ms) | Output tokens/s | Total tokens/s |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 1/1 | 124.1 | 80.6 | 1.43 | 715.0 |
| 2 | 2/2 | 192.3 | 379.1 | 1.49 | 748.4 |
| 4 | 4/4 | 317.2 | 1060.4 | 1.51 | 758.8 |
| 8 | 8/8 | 565.6 | 2282.0 | 1.57 | 786.1 |

TTFT starts when the client sends the HTTP request and ends at the first output token. TPOT averages the first-to-last output duration divided by 199 for each request. Both throughput figures use the entire run's elapsed time. Total throughput counts input and output tokens.
