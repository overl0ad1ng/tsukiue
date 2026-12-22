<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./.assets/Tsukiue up_down bright.svg">
  <img src="./.assets/Tsukiue up_down dark.svg" alt="Tsukiue — SSH tunnels, simplified" width="100%">
</picture>

[![Release](https://img.shields.io/github/v/release/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://github.com/overl0ad1ng/tsukiue/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://go.dev/)
[![Stars](https://img.shields.io/github/stars/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](https://github.com/overl0ad1ng/tsukiue/stargazers)
[![License](https://img.shields.io/github/license/overl0ad1ng/tsukiue?style=flat-square&color=777da5)](./LICENSE)

English · [简体中文](./README.zh.md)

</div>

## About

Tsukiue is a lightweight, open-source SSH tunnel management tool written in Go. It aims to simplify everyday port forwarding and tunnel management, starting with reliable single-tunnel operation.

## Getting Started

Once published, available binaries can be found on the [Releases](https://github.com/overl0ad1ng/tsukiue/releases) page.

For local development:

```bash
git clone https://github.com/overl0ad1ng/tsukiue.git
cd tsukiue
go mod download
go test -race ./...
```

See `go.mod` for the minimum Go version. The project uses Task to simplify development workflows.

## Roadmap

| Version | Goals                                                                                           |
| ------- | ----------------------------------------------------------------------------------------------- |
| v0.1.0  | Single-tunnel operation, local forwarding, private key authentication and host key verification |
| v0.2.0  | Background daemon, multiple tunnels, status inspection and lifecycle management                 |
| Future  | TUI, port inspection and service discovery                                                      |

The roadmap describes development goals, not necessarily shipped features.

## Contributing

Bug reports, feature requests and contributions are welcome. Please read the [contribution guidelines](./CONTRIBUTING.md) and see the [changelog](./CHANGELOG.md).

## Contributors

Thanks to everyone who has contributed to Tsukiue.

<a href="https://github.com/overl0ad1ng/tsukiue/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=overl0ad1ng/tsukiue" alt="Tsukiue contributors">
</a>

## License

See [LICENSE](./LICENSE) for details.

---

<div align="center">
  <sub>Made with care, under the moon.</sub>
</div>
