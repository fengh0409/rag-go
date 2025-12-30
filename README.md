# RAG-Go

一个基于 Go 语言实现的 RAG (Retrieval-Augmented Generation) 应用，支持文档上传、向量检索和 AI 对话功能。

## ✨ 功能特性

- **文档问答**：基于本地文档内容进行 AI 智能回答。
- **多格式支持**：支持上传 PDF、Markdown (.md) 和文本 (.txt) 文件。
- **向量检索**：使用 ChromaDB 进行高效的向量存储和检索。
- **智能引用**：回答末尾自动标注引用的源文档。
- **会话管理**：
  - 支持多会话切换。
  - 自动保存会话历史到本地存储。
  - 记住上次活跃的会话。
- **现代化 UI**：
  - 响应式布局。
  - 左侧边栏管理上传文件和历史会话。
  - 实时打字机效果显示 AI 回答。

## 🛠 技术栈

- **后端**：Go (Golang)
- **Web 框架**：Gin
- **LLM 框架**：LangChainGo
- **向量数据库**：ChromaDB
- **PDF 处理**：LangChainGo Document Loaders
- **大模型**：DeepSeek (支持 OpenAI 兼容接口)
- **Embedding**：Zhipu AI (智谱)
- **前端**：原生 HTML/CSS/JavaScript (无复杂构建依赖)

## 🚀 快速开始

### 前置要求

- Go 1.21+
- ChromaDB (本地运行或 Docker)
- DeepSeek API Key
- Zhipu AI API Key

### 1. 克隆项目

```bash
git clone <repository-url>
cd rag-go
```

### 2. 启动 ChromaDB

确保你已经安装并启动了 ChromaDB。如果使用 Docker：

```bash
docker run -p 8000:8000 chromadb/chroma
```

### 3. 配置环境变量

复制示例配置文件并填入你的 API Key：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```env
# Deepseek Configuration
DEEPSEEK_API_KEY=your_deepseek_api_key
DEEPSEEK_MODEL=deepseek-chat

# Zhipu AI Configuration
ZHIPU_API_KEY=your_zhipu_api_key
ZHIPU_EMBEDDING_MODEL=embedding-3

# Server Configuration
SERVER_PORT=:8081
```

### 4. 运行服务

```bash
go mod tidy
go run cmd/server/main.go
```

服务启动后，访问浏览器：[http://localhost:8081](http://localhost:8081)

## 📂 项目结构

```
rag-go/
├── cmd/
│   └── server/          # 程序入口
├── data/
│   ├── docs/            # 预置文档
│   └── uploads/         # 上传文件存储目录
├── internal/
│   ├── ai/              # LLM 和 Embedding 客户端初始化
│   ├── api/             # HTTP 路由和处理函数
│   ├── config/          # 配置加载
│   ├── loader/          # 文档加载与切分逻辑
│   └── store/           # 向量数据库接口实现
├── web/                 # 前端静态资源
├── .env.example         # 环境变量示例
└── go.mod               # Go 依赖定义
```

## 🔌 API 接口

- `POST /api/v1/upload`: 上传文档并进行向量化入库。
- `POST /api/v1/chat`: 发送对话请求，包含历史记录和查询内容。

## 📝 注意事项

- 上传的 PDF 文件目前使用 `langchaingo` 的标准加载器处理。
- 请确保 `data/uploads` 目录有写入权限。
