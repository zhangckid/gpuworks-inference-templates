[English](evidence.md) · **简体中文**

# 生成投稿和可选验证记录

按[构建说明](../README.zh-CN.md)准备固定版本 GPUWorks 源码。在模板仓库根目录的私有工作区执行命令。每次生成一个新的 `community/<作者>/<方案>/` 目录。已有目录会被拒绝。工具不自动发布，提交 PR 前请检查所有文件。

| 层次 | 输入 | 对外内容 |
| --- | --- | --- |
| 必需的模板配置 | 单方案 YAML、原生包或运行中的部署，三选一 | 原生模型、档位、启动参数、镜像和权重引用，以及原生包附带的文件 |
| 可选的功能验证 | 部署加 `--with-checks` | GPU、容量、可获取的驱动版本、引擎、镜像、API 探测结果与跳过项 |
| 可选的性能验证 | 部署加 `--benchmark ID` | 一次已完成的测试和各并发点，含平均 TTFT、TPOT、吞吐量与可选的自报显存峰值 |

## 从文件开始

带附件必须使用包含该方案及所需文件的原生包。工具用固定版 GPUWorks 库解析，在临时目录重建目录包，移除 YAML 注释，使用投稿路径末段作为档位名，将来源设为 user。镜像与权重只保留引用。

```bash
python3 tools/contribute.py ../gpuworks-source alice/qwen-file \
  --title "Qwen3 0.6B" --yaml exported.yaml

python3 tools/contribute.py ../gpuworks-source alice/qwen-assets \
  --title "Qwen3 with assets" --package exported.gpuworks-catalog.tar.gz
```

## 从运行中的 GPUWorks 开始

设置 `GPUWORKS_URL` 为可信站点的 HTTPS 源地址，通过环境变量 `GPUWORKS_TOKEN` 提供有权读取部署和测试的令牌。不要把凭据写入仓库。将 37 和 99 替换为实际部署和测试 ID。

```bash
python3 tools/contribute.py ../gpuworks-source alice/qwen-tested \
  --title "Qwen3 0.6B on Turing" --deployment 37 --with-checks

python3 tools/contribute.py ../gpuworks-source alice/qwen-bench \
  --title "Qwen3 0.6B concurrency sweep" --deployment 37 \
  --with-checks --benchmark 99
```

部署导出会执行 GPUWorks 原有的 API 探测。两个可选开关都省略时只保留配置。也可以仅选其中一项。命令不发起新 Benchmark。文件投稿不能直接套用其他部署的历史成绩。固定版本的部署另存不支持带附件、多机和 PD，已有附件的单方案可走原生文件包路径。

客户端要求历史测试已完成、没有警告，且对应当前唯一运行实例。核对部署、实例、引擎、镜像、启动参数、入口、命令模式、容器参数、环境变量、GPU 序号和卡数，导出前后再次核对实例和部署配置变更时间。字段缺失或脱敏可能导致无法关联。外部地址、未完成测试点、已替换实例均不接受。无法据此证明后台负载相同或可变镜像标签内容未变。

## 如何核对结果

- `submission.json` 的 `test_record` 和 `benchmark` 分别绑定最终 model.yaml 的 SHA-256。配置变更后重新验证或移除记录，不要仅更换摘要。附件摘要也在模型配置中。
- 每个性能点保留序号、并发、成功及错误数、平均输入输出长度、平均 TTFT 和 TPOT（毫秒）、输出及总吞吐量（token/s）。入口区分直连实例和网关。请在 PR 补充负载细节。
- **显卡容量不能代表峰值占用。** 当前 Benchmark 接口不提供实测峰值。若另有实测，可追加 `--peak 0=17000`，表示序号 0 的测试点单卡显存峰值为 17,000 MiB。多个测试点可重复传入。没有测量时留空，在 PR 说明测量方式。
- 官网目录将记录放在对应方案的 metadata 内。内部离线索引通过 records 指向 `records/<作者>/<方案>.json`，使用前校验 records_sha256。原生导入包保持兼容，不写入历史跑分。
- CI 在评审摘要中展示作者自报数据。工具不公开原始响应、测试提示词、部署和测试 ID、实例 UUID 或运行环境快照。分享前仍需人工复核模板参数、附件与说明。
