<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo/lorepier-wordmark-dark.svg">
    <img alt="LorePier" width="320" src="docs/assets/logo/lorepier-wordmark-light.svg">
  </picture>
</div>

# LorePier Community Edition · 知港

**汇聚知识，赋能智能。**

[English](README.md) · [简体中文](README.zh-CN.md)

**v0.1.0-beta.1** · 本版供社区体验、技术研究与测试。请使用非敏感数据，先阅读[部署注意事项](SECURITY.md)。

LorePier 是可自托管、面向 AI 智能体的知识平台，支持文档管理、索引、混合检索，以及通过 API 和限定范围的 MCP 端点提供知识服务。

LorePier 可独立运行。开发验收中，真实 Embedding 模型完成了 Markdown、DOCX 和 PDF 文档的索引，检索 API 按文档格式返回文本范围、段落块或页码位置。

## 工作台预览

![LorePier 九个真实界面](docs/assets/screenshots/workspace.png)

## 从文档到回答

在 LorePier 中上传文档并设定知识库范围。LoreHelm 的 Agent 通过已发布的 Skill 调用 MCP 检索工具，再根据返回的片段回答并标注文件名。原生 PDF 的页码和坐标可从检索 API 获取。

[模型与工作区配置](docs/zh-CN/operations.md) · [联合部署与调用流程](https://github.com/085410/LoreHelm/blob/main/docs/zh-CN/lorepier.md)

## 从源码安装

在源码目录运行安装脚本。首次运行会生成带独立凭据的私有 `.env`、构建镜像并启动服务。默认前端地址为 `http://127.0.0.1:4680`。

```sh
git clone --branch v0.1.0-beta.1 --depth 1 https://github.com/085410/LorePier.git lorepier
cd lorepier
./scripts/install.sh --build
```

只初始化并验证 Compose 配置时，运行 `./scripts/install.sh --check`。索引文档前请在 LorePier 中配置 Embedding 模型。

[系统架构](docs/zh-CN/architecture.md) · [备份与恢复](docs/zh-CN/backup.md) · [通过 MCP 发布知识库](docs/zh-CN/mcp-knowledge.md) · [开发路线图](ROADMAP.md) · [品牌资源](docs/zh-CN/brand.md)

[功能与验收](docs/zh-CN/capabilities.md)

[发布与演示素材](docs/release/launch.md)

[CHANGELOG](CHANGELOG.md) · [CONTRIBUTING](CONTRIBUTING.md) · [LICENSE](LICENSE) · [NOTICE](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
