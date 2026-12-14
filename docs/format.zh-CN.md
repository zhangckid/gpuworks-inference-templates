[English](format.md) · **简体中文**

# 原生目录包与社区元数据

```text
community/alice/qwen-turing/
├── submission.json
└── catalog/
    ├── manifest.yaml
    └── models/qwen/qwen3-0.6b/
        ├── model.yaml
        ├── README.zh-CN.md    (可选)
        ├── README.en.md       (可选)
        └── assets/            (有引用时)
```

`submission.json` 仅用于仓库展示与兼容声明，不放入平台包。字段与 Qwen 示例一致。

```json
{
  "title": "Qwen3-0.6B on NVIDIA Turing",
  "license": "Apache-2.0",
  "gpuworks": ["d3efd753b0f3333ed7fa11773d68b9bc037da81c"]
}
```

`gpuworks` 是非空版本列表，可以填当前解析基准完整 SHA 或 `vYY.M.PATCH` 发布版本。许可证针对投稿内容，权重和镜像许可单独核实。质量等级由目录和实测记录决定。

## 清单与模板

```yaml
schema_version: 3
published_at: "2026-12-13T00:32:10Z"
models: 1
specs: 1
```

官方源码清单仅记录 schema，由原生 seed 工具补全时间和计数。本快照的时间来自最近修改内置目录的提交 a4a59458e4 的作者时间，统一为 UTC。社区包使用完整清单。每份投稿包含一个可部署档位，仅允许一个模型，禁止跨模型组件和本地权重。包内每个 model.yaml 直接写模型字段。旧的裸 YAML 入口仍用顶层 `models` 列表，无法单独传输附件。

| 层级 | 要点 |
| --- | --- |
| 模型 | `model_id` 与目录一致，主模型 `source: user`。可写 `display_title`、`model_config`、`input_modalities`、`context_length`、`kv_bytes_per_token`、`release_date`、`unsupported` 和两种 README 引用 |
| 档位 | `specs[].name` 标识档位，另有中英文显示名。场景为 latency、balanced 或 throughput。声明引擎、镜像、权重来源和 GPU 匹配条件 |
| 权重 | `weights.quantization` 与 `weights.sources`，示例给出 Hugging Face、ModelScope 和各自 revision。核实 `weight_bytes` 与实际精度 |
| 硬件与并行 | `gpus.vendor`、`cc`、`arch_id` 或名称条件遵循平台规则。通过 `placement` 约束分配；部署端决定具体节点、并行度和卡号。PD 使用原生 `pd_mode` |
| 启动与接口 | `args`、`env`、`entrypoint`、预启动步骤、资源限制、`api.operations` 及健康检查沿用平台语义。不要写入本机路径和凭据 |
| 文件 | 在模型目录声明 `readme_zh_cn`、`readme_en`。档位的 `assets` 包含 `file`、`sha256`、`unpack_to`。仅允许轻量文件。归档根从 manifest.yaml 开始，禁止软链、绝对路径和未声明文件。平台上限为压缩 16 MiB、展开 64 MiB |

详见固定基准的 [字段定义](https://github.com/flitai-io/gpuworks/blob/d3efd753b0f3333ed7fa11773d68b9bc037da81c/docs/reference/inference-catalog-spec.md) 和 [导入规则](https://github.com/flitai-io/gpuworks/blob/d3efd753b0f3333ed7fa11773d68b9bc037da81c/docs/reference/inference-catalog-package.md)。新投稿严格校验未知字段。平台处理官方更新时对部分新增字段的容错不适用于用户导入。

## 镜像与验证策略

`image` 与每个 `image_sources` 地址均需校验。优先选用 `gpuworks/gpuworks-runner:<tag>`，允许 Docker Hub、Quay、`swr.cn-southwest-2.myhuaweicloud.com` 的 gpuworks 命名空间。选与驱动、GPU 架构和引擎匹配的 tag 或 sha256 引用。离线部署前在联网区拉取并按目标平台流程导入，保留地址与摘要。

`policy/images.json` 是例外数组。每条含 `models`（模型 ID 数组）、带完整 sha256 的精确 `image`、`publisher`（engine、vendor 或 model）、`platforms`（linux/amd64 或 linux/arm64 列表）、`migrate_when`（迁回官方 runner 的版本条件，未知时写 unknown）和 `note`（例外理由、硬件、原 tag 和摘要解析日期）。字段按上游 ADR 0130 设计，版本条件和公网可用性由维护者复核。当前没有通用第三方放行。既有官方目录的 115 次非标准引用仅在逐字节匹配固定快照时保留，统计包含备选引用，不代表 115 个模型。

`policy/verification.json` 是真机验证数组。每条含 `model_id`、`spec`、`hardware`、`evidence`（HTTPS 链接）和 `gpuworks`（完整基准 SHA）。

## 附件示例

在选中档位的字段中添加以下内容。在 model.yaml 同级的 assets 目录存放 config.txt。示例文件为不含换行的七个字节 example。修改后运行 `sha256sum assets/config.txt` 重新计算。

```yaml
assets:
  - file: assets/config.txt
    sha256: 50d858e0985ecc7f60418aaf0cc5ab587f42c2570a884095a9e8ccacd0f6545c
    unpack_to: /opt/example/config.txt
```

目标路径位于容器内。引用的运行时压缩附件保留原文件。带附件时请直接导入完整原生包。可选的[自报测试记录](publication.zh-CN.md)放在 submission.json，整个文件上限 64 KiB。

## 硬件适配范围

部署另存通常锁定实测型号。确认镜像、编译算子、精度、可用显存、卡数和拓扑后，可人工调整原生 gpus 条件。保留 name 正则时必须同时满足型号和架构条件。依赖特定型号的配置应保留型号限制。不要删除模型排除规则。仓库不会自动改写选择器。

以下数值仅为 CI 模拟输入，不代表驱动推荐。第一段放在 model.yaml 的对应档位内。第二段合入 submission.json，保留 title、license、gpuworks 和[测试记录及摘要](publication.zh-CN.md)。在 rationale 中说明驱动上下界和硬件范围的依据。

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

可选 hardware 声明必须关联作者自报测试记录和最终 model.yaml 的 SHA-256。CI 调用固定版本的 GPUWorks 匹配器，考虑模型排除规则与量化条件。带此声明的 NVIDIA 档位需要明确 CC 值或同一主版本内的闭区间。其他厂商在 gpus 和 hardware 中都填写准确的 arch_id，省略 cc。实测卡必须符合声明。其他匹配型号只是推定适配，需逐项实测。

两个索引都保留声明。驱动用一至四段数字，按数值比较，末尾补零，下限包含、上限不包含。仅适合同一驱动栈内可比较的版本。例如 550.9 小于 550.100。

```bash
python3 tools/sync.py dist alice/qwen-batch --driver 550.9 --output selected.gpuworks-catalog.tar.gz
```

请替换为目标机器真实版本。带驱动范围的方案通过同步工具安装时必须传 --driver。显式检查时，缺少范围或版本越界均会拒绝。工具不探测目标设备。GPUWorks 直接导入及调度时不会执行仓库驱动条件。如果未经验证的组合可能失败，请保留保守的原生选择器。
