[English](CONTRIBUTING.md) · **简体中文**

# 一次提交一个或多个推理档位

[从运行中的部署或文件生成投稿，选附 API 验证和历史 Benchmark](docs/evidence.zh-CN.md)

一个 PR 可以提交多个模型或同一模型的多个方案。例如同时提交 `community/alice/qwen-interactive/` 和 `community/alice/qwen-batch/`。每个目录独立包含 submission.json 与 catalog/，使用稳定的投稿 ID。同一模型的不同方案使用不同档位名。PR 表格逐行填写证据、适配范围及附件。任一方案校验失败会阻止整批产物生成。合并后各方案可独立下载、下架和撤回。

放宽型号限制前请先阅读[硬件适配范围](docs/format.zh-CN.md#硬件适配范围)。

## 逐个准备目录

先在私有工作区执行校验，清除部署身份和注释。社区服务代提时由服务绑定作者并创建 PR。更新沿用当前 PR。参考[发布与撤回](docs/publication.zh-CN.md)。

1. Fork 仓库，新建分支。每个方案使用一个稳定的作者名与方案名，只用小写字母、数字、连字符，首字符为字母或数字，最长 63 字符。
2. 复制示例，或从支持按档位下载的平台导出原生目录包。以展开后的可审查文件提交。请勿提交压缩包、镜像、权重、本机日志、密钥或私有资源地址。

```bash
mkdir -p community/alice
cp -R examples/qwen3-06b community/alice/qwen-turing
```

若使用新增的 GPUWorks 解包子命令，改用以下流程，目标 catalog 目录必须尚不存在。

```bash
mkdir -p community/alice/qwen-turing
cp examples/qwen3-06b/submission.json community/alice/qwen-turing/
gpuworks-pack-catalog unpack --input download.gpuworks-catalog.tar.gz --output community/alice/qwen-turing/catalog
```

3. 在 `model.yaml` 把主模型来源设为 `user`，为档位取稳定且不与本站旧档冲突的名字。确认清单计数、权重 revision、镜像主地址与全部备选地址，保留引用的附件和 README。修改附件后重算 SHA-256。只依赖官方包的隐式文件会导致独立导入失败。
4. 填写 `submission.json`。标题描述模型、硬件和用途。声明实际测试过的平台版本，未做真机测试时在 PR 写明只做了哪项验证。根据 `README.zh-CN.md` 的构建命令自检，再将产物在测试站点导入。
5. 提交 PR，说明实际 GPU、节点数、引擎版本、输入和预期。若动了命令、容器参数、环境变量、插件或挂载，说明原因与风险。新投稿经合并后出现在 Catalog 工作流的社区目录和索引中。

## 维护者评审

逐行检查可执行内容，包括预启动脚本、手动命令、Starlark、容器权限、挂载、Python 插件、下载行为和环境变量。检查第三方权重和附件的再分发权。比较老档位的匹配与默认行为，避免重新命名破坏既有引用。PR 只对代码和数据做静态校验，禁止自动执行投稿中的命令。

镜像例外须单独提交维护者评审。说明上游发布者、架构、固定摘要和迁回官方镜像的条件。普通 PR 使用目标分支的工具及准入规则，不能随投稿自行加白。官方实测记录由维护者逐档补充，每次更换基准重新核验。社区案例的成功回执可以附到 PR。

## 可选的真机冒烟

在隔离测试站点用默认参数部署已审查的档位。在 GitHub 的 `gpu-smoke` 环境设置 HTTPS 站点源 `GPUWORKS_URL`、受限管理令牌 `GPUWORKS_TOKEN` 和审批人。在 main 手动运行 Hardware smoke，填写部署 ID、模型 ID 和档位名。工作流核对就绪和模板快照，调用 GPUWorks 的另存接口发起实际操作探测。所有操作通过才成功。不能另存、跳过探测或站点不可达都会报错。探测不创建部署，也不自动授予官方验证。另行核对全 rank 命令、资源占用、输出内容及流式响应，并附脱敏证据。
