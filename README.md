<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo/lorepier-wordmark-dark.svg">
    <img alt="LorePier" width="320" src="docs/assets/logo/lorepier-wordmark-light.svg">
  </picture>
</div>

# LorePier Community Edition

**Organize knowledge. Empower agents.**

[English](README.md) · [简体中文](README.zh-CN.md)

**v0.1.0-beta.1** · For community evaluation, research and testing with non-sensitive data. Review the [deployment precautions](SECURITY.md) before use.

LorePier is a self-hosted knowledge platform for AI agents. It organizes documents, indexes their content, and serves hybrid retrieval through APIs and scoped MCP endpoints.

LorePier runs independently. In development acceptance, Markdown, DOCX, and PDF documents were indexed using a live embedding model. The retrieval API returned text, paragraph, or page locations according to the format.

## Workspace preview

![Nine views of LorePier](docs/assets/screenshots/workspace.png)

## From a document to an answer

Index a document and scope the MCP endpoint to its library. A LoreHelm Agent can use a published Skill to search that endpoint, answer from matching passages and cite the filename. The retrieval API can also return page and bounding-box metadata for native PDFs.

[Models and workspace settings](docs/en/operations.md) · [Joint deployment and tool flow](https://github.com/085410/LoreHelm/blob/main/docs/en/lorepier.md)

## Source installation

Run the installer from the source directory. It creates a private `.env` with fresh credentials on first use, builds the images, and starts the services. The default frontend address is `http://127.0.0.1:4680`.

```sh
git clone --branch v0.1.0-beta.1 --depth 1 https://github.com/085410/LorePier.git lorepier
cd lorepier
./scripts/install.sh --build
```

Use `./scripts/install.sh --check` to initialize and validate the Compose configuration without starting services. Configure an embedding model in LorePier before indexing documents.

[Architecture](docs/en/architecture.md) · [Backup and restore](docs/en/backup.md) · [Publish knowledge through MCP](docs/en/mcp-knowledge.md) · [Roadmap](ROADMAP.md) · [Brand assets](docs/en/brand.md)

[Capabilities and validation](docs/en/capabilities.md)

[Release and demo materials](docs/release/launch.md)

[CHANGELOG](CHANGELOG.md) · [CONTRIBUTING](CONTRIBUTING.md) · [LICENSE](LICENSE) · [NOTICE](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
