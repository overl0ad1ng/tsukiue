# 为月上贡献您的代码

<p align="center">
  <a href="./CONTRIBUTING.md">English</a> | 简体中文
</p>

> **语言与版本说明**：本文档是 [CONTRIBUTING.md](./CONTRIBUTING.md) 的简体中文译本，旨在方便中文开发者阅读。若译文存在滞后、错漏或任何表述歧义，一切内容均以英文原版 [CONTRIBUTING.md](./CONTRIBUTING.md) 为准。

感谢您考虑为月上（Tsukiue）做贡献！无论是报告错误、改进文档还是提交拉取请求，您的每一份贡献都至关重要。

## 报告错误和提出功能建议

- **请先搜索**：在提交新问题之前，请先查看现有问题，以避免重复。
- **错误报告**：请提供您的操作系统、Go 版本（`go version`）、重现步骤以及预期行为与实际行为的对比。
- **功能请求**：请清晰描述使用场景以及此更改的用途。

## 本地开发环境

### 环境要求

- **Go**：请确保本地已安装较新版本的 Go（最低版本要求请参考项目根目录的 `go.mod`）。
- **Task（可选）**：本项目使用 Task（`Taskfile.yml`）来简化常用的构建与测试命令。

### 本地工作流

1. Fork 并克隆仓库：

```bash
git clone https://github.com/<your-username>/tsukiue.git
cd tsukiue
```

2. 拉取依赖并运行测试：

```bash
go mod download
task test # 或直接运行: go test -race -v ./...
```

## 代码规范与标准

- 代码格式化：所有 Go 代码必须使用 `gofmt`（或 `goimports`）进行格式化。
- 静态检查：提交前请确保 `task lint`（或 `go vet ./...` / `golangci-lint run`）检查通过且无警告。
- 单元测试：新增或修改业务逻辑时，请补充对应的表格驱动测试（`Table-driven tests`），并确保在开启 `-race` 竞态检测的情况下全部通过。
- 依赖管理：尽量避免引入非必要的第三方依赖；如果修改了 `go.mod`，请执行 `go mod tidy` 清理。

## Pull Request 流程

1. 从 `main` 创建功能分支：

```bash
git checkout -b feat/your-feature-name
```

2. 保持改动聚焦：每个 PR 尽量只解决一个具体的 Bug 或实现一个独立的功能。
3. Commit 规范：建议遵循 Conventional Commits 规范（例如：`feat: add timeout option`、`fix: handle EOF on close`）。
4. 提交 PR：清晰描述你的改动内容，并关联对应的 Issue（例如：`Closes #12`）。

## AI 生成代码规范

本项目不接受未经严格审查的大量 AI 生成代码（"AI slop"）。你可以将 AI 工具作为本地编码的辅助手段，但必须对你提交的每一行代码负全责：

- 禁止批量提交 AI 代码：请勿直接提交完全由 AI 生成的大型功能、大规模重构或凑数代码。
- 必须完全理解代码逻辑：提交前，你必须亲自审查、测试并彻底理解 PR 中的每一行改动。如果在代码审查（Review）期间无法清晰解释实现原理，该 PR 将被直接关闭。
- 主动披露说明：如果部分代码或测试在编写过程中大量借助了 AI 工具，请在 PR 描述中如实注明。
- 维护者直接关闭权：对于疑似低质量、未经人工验证的 AI 生成 PR，维护者保留不作详细评审、直接关闭的权利。
