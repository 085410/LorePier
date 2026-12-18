# LorePier capabilities

| Area | Implementation | Acceptance evidence |
|---|---|---|
| Workspaces, roles and administration | Tenant and authentication routes, workspace settings | Isolated installation, registration, scoped access and database restore |
| Document libraries, FAQ and Wiki | Knowledge base routes, library views, Wiki and FAQ handlers | Document library created for live retrieval; additional modes follow their own setup |
| Parsing and indexing | Python gRPC DocReader, Go processing and indexing | Markdown, DOCX and native PDF indexed with live embeddings |
| Lexical and semantic search, fusion and model rerank | Retrieval pipeline, RRF and model adapters | Live hybrid search and on-CPU reranking of relevant and unrelated candidates |
| Evidence and document previews | Chunk locators, source preview components | Text ranges, paragraph blocks and page/bounds returned according to document format |
| MCP and Agent integration | Workspace-scoped MCP endpoints | LoreHelm Agent called retrieval through a published Skill; token rejection and out-of-scope access tested |
| Advanced model, storage, graph and multimodal options | Model catalog, retriever drivers, parser profiles and graph services | Available options depend on the configured model services and deployment; each provider has its own acceptance scope |
| Connectors and CLI | Data source connectors, `cli/` | Separate entry points, server-side permissions and automated contract coverage |

[Architecture](architecture.md) · [Publish an MCP endpoint](mcp-knowledge.md)
