# LorePier 系统与检索架构

```mermaid
flowchart LR
  UI["Vue 知识工作台"] --> API["Go API"]
  Client["LoreHelm 或兼容客户端"] --> Access["REST 或 MCP 鉴权"]
  Access --> API
  API --> Parser["Python gRPC 文档解析"]
  Parser --> Chunk["正文、原文位置与分块"]
  Chunk --> Embed["Embedding 模型"]
  Chunk --> Lexical["词法索引"]
  Embed --> Vector["向量索引"]
  API --> Query["知识库权限与检索配置"]
  Query --> Vector
  Query --> Lexical
  Vector --> Fusion["RRF 倒数排名融合"]
  Lexical --> Fusion
  Fusion --> Evidence["检索结果与来源引用"]
  Fusion -. "启用时" .-> Rerank["模型重排"]
  Rerank --> Evidence
```

Go API 管理用户、工作区、知识库和检索设置。PostgreSQL 存储应用数据，并提供一种索引路径。Redis 支持后台任务。其他存储、索引、图谱和模型服务由部署方案及知识库配置决定。

文档解析和检索分别验收。两页合成原生 PDF 已通过 gRPC 验证正文、页码及文本区域。

已验证的索引检索返回 Markdown 文本范围、DOCX 段落块和 PDF 页码与边界框。真实模型的联合问答覆盖了混合检索，并使用本地运行的交叉编码器验证了真实重排。两条查询均将正确候选排在首位。
