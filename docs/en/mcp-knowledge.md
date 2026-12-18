# Publish a knowledge base through MCP

A workspace administrator can publish a Streamable HTTP MCP endpoint for selected knowledge bases. The endpoint has its own Bearer token, tool allowlist, and knowledge-base scope.

1. Configure an embedding model, create a document knowledge base, and upload a document. Wait for indexing and test a query locally.
2. Create a workspace MCP endpoint, select the exact knowledge bases to expose, and enable `search_knowledge`. Enable `list_knowledge_bases` and `read_document` only when consumers need them.
3. Save the full endpoint URL and the one-time token securely. The consuming service sends the token in the `Authorization: Bearer …` header. For LoreHelm, choose the administrator-provided API key with Bearer authentication in MCP Center.
4. Test both an allowed query and a query explicitly scoped outside the endpoint's knowledge bases. Rotate the endpoint token if access changes, then update the consuming service.

Hybrid retrieval returns passages and document metadata. The retrieval API also exposes `source_locators` where available. In the tested fixtures, Markdown used a text range, DOCX used a block number, and a native text PDF returned a page number and bounding box. A tool result can cite the document title or filename. Page and paragraph navigation depend on what the consuming interface renders.

For two local Docker deployments, apply each product’s `compose.mcp.yaml` overlay after creating the shared internal network `lore-mcp`. The LorePier API is then reachable at `lorepier-mcp:8080` from the LoreHelm API.
