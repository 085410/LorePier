# 使用 uv 运行 LorePier MCP 服务器

> 更推荐使用`uv`来运行基于python的MCP服务。
>
> 从 LorePier 源码根目录运行 `uvx --from ./mcp-server lorepier-mcp-server` 也可启动。

## 1. 安装 uv

```bash
# macOS/Linux
curl -LsSf https://astral.sh/uv/install.sh | sh

# 或使用 Homebrew (macOS)
brew install uv

# Windows
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"
```

## 2. MCP 客户端配置

### Claude Desktop 配置

在 Claude Desktop 设置中添加:

```json
{
  "mcpServers": {
    "lorepier": {
      "args": [
        "--directory",
        "/path/LorePier/mcp-server",
        "run",
        "run_server.py"
      ],
      "command": "uv",
      "env": {
        "LOREPIER_API_KEY": "your_api_key_here",
        "LOREPIER_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

### Cursor 配置

在 Cursor 中，编辑 MCP 配置文件 (通常在 `~/.cursor/mcp-config.json`):

```json
{
  "mcpServers": {
    "lorepier": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/LorePier/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "LOREPIER_API_KEY": "your_api_key_here",
        "LOREPIER_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

### KiloCode 配置

对于 KiloCode 或其他支持 MCP 的编辑器，配置如下:

```json
{
  "mcpServers": {
    "lorepier": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/LorePier/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "LOREPIER_API_KEY": "your_api_key_here",
        "LOREPIER_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

### 其他 MCP 客户端

对于一般 MCP 客户端配置:

```json
{
  "mcpServers": {
    "lorepier": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/LorePier/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "LOREPIER_API_KEY": "your_api_key_here",
        "LOREPIER_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```
