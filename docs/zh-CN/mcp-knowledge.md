# 通过 MCP 发布知识库

工作区管理员可用 Streamable HTTP MCP 端点发布指定知识库。每个端点独立配置 Bearer 令牌、工具清单和可访问的知识库范围。

1. 配置 Embedding 模型，创建文档知识库并上传文档。等待索引完成，再在知识库内测试检索。
2. 创建工作区 MCP 端点，明确选中要发布的知识库并开启 `search_knowledge`。按客户端需求开启 `list_knowledge_bases` 或 `read_document`。
3. 妥善保存完整端点地址和一次性显示的令牌。调用方在 `Authorization: Bearer …` 请求头发送令牌。LoreHelm 用户可在 MCP Center 选择管理员提供 API Key 和 Bearer 认证。
4. 分别测试范围内检索和显式指定范围外知识库的请求。访问授权调整后，轮换端点令牌，并同步更新调用方配置。

混合检索返回相关片段和文档元数据。检索 API 在有定位信息时返回 `source_locators`。本次合成样例中，Markdown 返回文本范围，DOCX 返回段落块编号，原生文本 PDF 返回页码和坐标框。工具结果可作为文件名或文档标题引用，页码和段落的交互取决于客户端的展示能力。

两套应用均通过 Docker 部署时，可按 LoreHelm 的联合部署文档加载两个项目各自的 `compose.mcp.yaml`。
