# 更新日志

月上（Tsukiue）的所有重要变更均会记录在此文件中。

本文件的格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
本项目遵循 [语义化版本规范（Semantic Versioning）](https://semver.org/lang/zh-CN/spec/v2.0.0.html)。

<p align="center">
  <a href="./CHANGELOG.md">English</a> | 简体中文
</p>

## [未发布]

## [0.1.0]

Tsukiue 的首个正式版本，建立了基于独立命令行工具的 SSH 隧道管理基础，
主要聚焦于单隧道的可靠运行与基础命令行交互体验。

### 新增

#### 命令行接口

- 新增 `connect` 命令，用于建立 SSH 隧道连接。
- 支持自定义 SSH 连接端口及端口转发参数。
- 支持指定 SSH 私钥文件路径。
- 支持命令行参数、主机名、IP 地址及端口号的合法性校验。

#### SSH 连接与隧道

- 支持基于私钥认证的 SSH 客户端连接。
- 支持通过 `known_hosts` 验证 SSH 主机密钥。
- 支持基于 SSH 隧道的本地端口转发。
- 支持单隧道运行模式。

#### 开发与测试

- 建立模块化的 Go 项目结构。
- 为核心功能添加表格驱动单元测试（Table-driven Tests）。
- 引入竞态检测与静态代码检查流程。
- 引入基于 Taskfile 的构建、测试及开发工作流。

#### 文档与社区

- 新增项目初始文档。
- 新增项目贡献指南（CONTRIBUTING.md）。
- 建立 AI 辅助代码贡献规范。
- 新增用于错误报告和功能建议的 GitHub Issue 表单。
- 新增标准化的 Pull Request 模板。

[未发布]: https://github.com/overl0ad1ng/tsukiue/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/overl0ad1ng/tsukiue/releases/tag/v0.1.0
