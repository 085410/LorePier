# LorePier architecture

```mermaid
flowchart LR
  UI["Vue knowledge workspace"] --> API["Go API"]
  Client["LoreHelm or another client"] --> Access["REST or MCP authentication"]
  Access --> API
  API --> Parser["Python gRPC document parser"]
  Parser --> Chunk["Text, source locations and chunks"]
  Chunk --> Embed["Embedding provider"]
  Chunk --> Lexical["Lexical index"]
  Embed --> Vector["Vector index"]
  API --> Query["Knowledge base scope and retrieval settings"]
  Query --> Vector
  Query --> Lexical
  Vector --> Fusion["Reciprocal rank fusion"]
  Lexical --> Fusion
  Fusion --> Evidence["Results and supporting source references"]
  Fusion -. "When configured" .-> Rerank["Model rerank"]
  Rerank --> Evidence
```

The Go API manages users, workspaces, knowledge bases, and retrieval settings. PostgreSQL stores application data and provides a supported indexing path. Redis supports background work. The selected deployment and retrieval settings determine which optional storage, index, graph, and model services are active.

Document parsing and retrieval are separate steps. Parser-level source locations have been tested with a synthetic two-page native PDF. The file returned the expected passage, page number, and bounding region through gRPC. Indexed retrieval returned text ranges for Markdown, block numbers for DOCX, and page and bounding-box metadata for native PDF. The MCP validation exercised hybrid retrieval, and the model configuration endpoint accepted a locally hosted cross-encoder. With that model, the rerank adapter placed the relevant candidate first for two independent queries.
