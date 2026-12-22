<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./.assets/Tsukiue up_down bright.svg">
  <img src="./.assets/Tsukiue up_down dark.svg" alt="Tsukiue — SSH tunnels, simplified" width="100%">
</picture>

[![Release](https://img.shields.io/github/v/release/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://github.com/overl0ad1ng/tsukiue/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://go.dev/)
[![Stars](https://img.shields.io/github/stars/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://github.com/overl0ad1ng/tsukiue/stargazers)
[![License](https://img.shields.io/github/license/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](./LICENSE)

[English](./README.md) · 简体中文

</div>

## 关于月上

月上是一个使用 Go 编写的轻量级开源 SSH 隧道管理工具，旨在简化日常端口转发与隧道管理。当前处于早期开发阶段，首先专注于可靠的单隧道运行。

## 快速开始

正式发布后，可在 [Releases](https://github.com/overl0ad1ng/tsukiue/releases) 获取可用的构建产物。

从源码开发：

```bash
git clone https://github.com/overl0ad1ng/tsukiue.git
cd tsukiue
go mod download
go test -race ./...
```

最低 Go 版本请参考 `go.mod`。项目使用 Task 简化开发流程。

## 路线图

| 版本   | 目标                                             |
| ------ | ------------------------------------------------ |
| v0.1.0 | 单隧道、本地端口转发、私钥认证、主机密钥验证     |
| v0.2.0 | 后台守护进程、多隧道管理、状态查询与生命周期管理 |
| 未来   | TUI、端口检查与服务识别                          |

路线图描述开发目标，并不代表所有功能已经交付。

## 参与贡献

欢迎报告错误、提出建议或提交代码。请先阅读 [贡献指南](./CONTRIBUTING.md)，并参阅 [更新日志](./CHANGELOG.zh-CN.md)。

## 贡献者

感谢每一位为月上做出贡献的人。

<a href="https://github.com/overl0ad1ng/tsukiue/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=overl0ad1ng/tsukiue" alt="Tsukiue contributors">
</a>

## 开源协议

详情请参阅 [LICENSE](./LICENSE)。

---

<div align="center">
  <sub>Made with care, under the moon.</sub>
</div>
