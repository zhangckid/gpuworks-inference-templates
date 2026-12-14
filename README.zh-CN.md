[English](README.md) · **简体中文**

# GPUWorks 推理模板

[从运行中的部署或文件生成投稿，选附 API 验证和历史 Benchmark](docs/evidence.zh-CN.md)

支持单个 PR 批量投稿，每个方案独立打包。参见[硬件适配范围与驱动检查](docs/format.zh-CN.md#硬件适配范围)。

[模型说明](docs/models.zh-CN.md) · [贡献指南](CONTRIBUTING.zh-CN.md) · [格式](docs/format.zh-CN.md) · [官网同步与撤回](docs/publication.zh-CN.md)

官网仅使用审核后的 dist/public/。保留内网镜像名的源码镜像和完整离线产物必须保持私有。无附件可下载 YAML，有附件必须导入完整包。

这里保存 GPUWorks 原生推理目录和可单独安装的社区档位。分享包可携带模型说明和轻量附件。模型权重、镜像和运行时需另行准备。

| 目录或标识 | 可据此判断什么 |
| --- | --- |
| `official/` 官方内置 | 从 [GPUWorks d3efd753b0](https://github.com/flitai-io/gpuworks/tree/d3efd753b0f3333ed7fa11773d68b9bc037da81c/internal/server/inferencecatalog/seed/catalog) 原样导出，417 个模型、1,360 个档位、333 份说明、28 个附件和 1 份清单 |
| 官方验证 | 仅限 `policy/verification.json` 中记录了模型、档位、硬件、平台提交和实测链接的组合。首份快照暂无单独登记的真机验证 |
| `community/<作者>/<方案>/` 社区提交 | 经静态检查和人工评审。导入后为用户模板，保留本机已有官方档位 |
| `examples/qwen3-06b/` | 可实际打包导入的示例，档位名为 `sample-turing`。示例不进入正式索引 |

## 试用 Qwen3-0.6B

下载维护者从 Catalog 工作流产出的 `examples/qwen3-06b.gpuworks-catalog.tar.gz`。管理员在「推理模板 → 导入模板」选择文件，查看 `qwen/qwen3-0.6b` 下的用户档位。和原有用户档位重名时先核对变更再确认覆盖。部署需要匹配的 GPU、镜像和权重。Turing 示例的 CC 为 7.5 至 7.9，实际计算使用 half。

官方快照的 `official.gpuworks-catalog.tar.gz` 供管理员在「设置 → 版本与更新」按官方目录包处理，操作前核对目标站点的目录版本。请勿通过该入口安装社区包。仓库产物没有平台发行渠道的签名和版本元数据，不能直接替换平台自动更新源。

## 构建与兼容

以 Linux、Git、Python 3 和 GPUWorks 的 `go.mod` 指定工具链运行。以下命令在本仓库根目录执行，使用单独干净的 GPUWorks 副本，输出目录须不存在。

```bash
git clone https://github.com/flitai-io/gpuworks.git ../gpuworks-source
git -C ../gpuworks-source checkout --detach "$(cat UPSTREAM)"
tools/check.sh ../gpuworks-source . dist
python3 tools/check_public.py . dist/public
python3 tools/test.py ../gpuworks-source
```

`dist/index.json` 列出官方整包和已合入社区包的相对路径、来源、兼容声明和归档 SHA-256。校验器逐文件对照官方快照，再用 GPUWorks 的解析器校验、打包、读回。全部成功后才输出目录。实测记录随包写入 `dist/verification.json`。可从 Actions 下载产物，发布由维护者操作。未配置自动上传或自动安装。

当前格式为 **schema 3**，解析基准见 `UPSTREAM`。支持 schema 3 的当前读取器可以读取既有 1、2、3 包。旧平台若仅支持 1 或 2，应继续使用对应版本的快照。不可只改清单版本来降级。社区投稿的 `gpuworks` 声明列出贡献者验证的版本，CI 自动验证固定基准版本的可解析性。平台版本、目录格式和硬件实测分别记录。

## 维护

- 投稿流程和人工审查清单见 `CONTRIBUTING.md`。包结构、镜像和附件约束见 `docs/format.md`。
- 官方目录保留历史镜像，包含内网地址。公开发布前须核对分发授权和公网可用性。其中 4 处主镜像使用 reg.docker.alibaba-inc.com，涉及 DeepSeek V4 Flash 0731、V4 Pro 0813、V4.1 Flash 和 Qwen3.8 Flash Next。静态门禁不联网拉取镜像。
- 更新官方快照时，从维护者确认过的 GPUWorks commit 取 `internal/server/inferencecatalog/seed/catalog` 完整替换 `official/`，同步更新 `UPSTREAM`、`policy/seed-published-at`（最后修改内置目录的提交的 UTC 作者时间）、示例兼容声明和验证证据，重跑上面的命令。保留历史版本的 Git tag 和离线包。变更解析器的提交由维护者在独立分支核对并使用受信的基准，常规投稿 PR 不能更换解析器。
- 建议保护 main，要求 Catalog / validate 及维护者审核，禁止投稿者自行批准。为工作流、工具、策略、官方目录和 `UPSTREAM` 指定实际项目负责人。配置 GPU 冒烟环境时限制为 main 并启用审批。

## 从目录同步到站点

维护者可将内部离线产物解压到受控的 HTTPS 目录，保留原有层级，通过可信渠道公布 `index.json` 的 SHA-256。也可把整个目录带进离线区。使用 Python 3.9 以上版本。以下以复制到本地的 dist 目录为例，请将 alice/qwen 换成索引中实际存在的作者和方案。

```bash
python3 tools/sync.py dist
python3 tools/sync.py dist alice/qwen --output selected.gpuworks-catalog.tar.gz
python3 tools/sync.py dist alice/qwen --index-sha256 "$REVIEWED_SHA256" --site "$GPUWORKS_URL"
python3 tools/sync.py dist alice/qwen --index-sha256 "$REVIEWED_SHA256" --site "$GPUWORKS_URL" --install
```

第一条列出来源、版本及摘要，第二条校验并下载到新文件。后两条需要通过环境变量 `GPUWORKS_TOKEN` 提供目标站点令牌，`GPUWORKS_URL` 取站点的 HTTPS 源地址。先在站点评估，只有显式使用 `--install` 才导入用户模板。同名冲突停止，覆盖需回到平台核对。摘要需来自审核通过的版本，避免只信任下载站点自身给出的值。命令不改动官方发布渠道、不自动部署。首次提交前正式索引只有官方快照，试用请直接选择前述示例包。

版权归 GPUWorks 作者所有，适用 Apache 2.0 许可。详见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。
