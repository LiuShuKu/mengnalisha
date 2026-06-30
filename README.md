# 萌娜丽莎 · 原型对齐工作台（mengnalisha）

> 通用的「**输入 → 参考 → 输出**」桌面 AI 工作台。
> 把本地项目 / 原型 / 资料作为**参考**，结合**输入**，产出对齐既有风格的**结果**与**文档**。
> 桌面应用，本地优先，凭据只存本机，不联网上传。

技术栈：**Wails v2 + Go + Vue3 + Naive UI + SQLite**，界面取灵感自 [open-design](https://github.com/nexu-io/open-design) 的内容优先风格，配色取自「萌娜丽莎」logo 的暖珊瑚色。

---

## ✨ 功能

- **多项目**：可建多个项目，各自独立的参考与历史。
- **三屏工作台**：`输入 | 参考 | 输出`。
  - **输入**：需求 / 原始内容，可导入单个文件或**整个文件夹**。
  - **参考**：本地项目目录（自动摘要结构 + 关键文件）/ HTML / 文字 / 图片（多模态），每条可加备注，LLM 自动加载。
  - **输出**：`结果.html` + `总结.html`；也可生成项目级 **Skills / 开发文档 / 设计文档**。
- **流式输出**：边生成边逐字显示。
- **模型可换**：默认 `gpt-5.5 · 高度思考`，支持 OpenAI 兼容的 `Chat Completions` 与 `Responses(Codex)` 两种调用方式。
- **提示词 & Skills 可调**：内置系统提示词可编辑，Skills 可增删、启停、排执行顺序。
- **一键导出**：导出到文件夹并自动打开。

## 🔒 隐私

- API Key（`sk`）、Base URL、项目、参考、历史**只存本机** SQLite：`%AppData%/align-workbench/data.db`。
- 仓库源码不含任何密钥（见 `.gitignore`）。

## 🛠 开发 / 构建

需要 [Go](https://go.dev/) 1.23+、[Node.js](https://nodejs.org/) 18+、[Wails CLI](https://wails.io/) v2。

```bash
# 开发（热重载）
wails dev

# 打包生产 exe → build/bin/
wails build
```

首次 clone 后 `frontend/wailsjs/`（Wails 绑定）与 `frontend/dist/`（前端产物）会在 `wails dev` / `wails build` 时自动生成。

## 📁 结构

```
align-workbench/
├── main.go            # 窗口入口
├── app.go             # 暴露给前端的方法
├── store.go           # SQLite：项目/参考/输出/Skills/配置
├── refs.go            # 文件/文件夹读取、本地项目摘要
├── llm.go             # OpenAI 兼容客户端（流式 + 多模态）
├── prompts.go         # 内置提示词与解析
└── frontend/src/      # Vue3 + Naive UI
```

## 📄 License

MIT
