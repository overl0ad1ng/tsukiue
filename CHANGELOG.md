# Changelog

All notable changes to Tsukiue will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

<p align="center">
  English | <a href="./CHANGELOG.zh.md">简体中文</a>
</p>

## [Unreleased]

## [0.1.0]

The initial release of Tsukiue, establishing the foundation for
SSH tunnel management through a standalone command-line interface.

### Added

#### Command-Line Interface

- Introduced the `connect` command for establishing SSH tunnels.
- Added configurable SSH connection and port forwarding options.
- Added support for specifying SSH private key paths.
- Added validation for command-line arguments, hostnames, IP addresses,
  and port numbers.

#### SSH Connectivity

- Added SSH client connections using private key authentication.
- Added host key verification through `known_hosts`.
- Added local port forwarding through SSH tunnels.
- Added support for single-tunnel operation.

#### Development and Testing

- Introduced a modular Go project structure.
- Added table-driven unit tests for core functionality.
- Added race detection and static analysis workflows.
- Introduced Taskfile-based build and development commands.

#### Documentation and Community

- Added initial project documentation.
- Added contribution guidelines.
- Established a policy for AI-assisted contributions.
- Added GitHub issue forms for bug reports and feature requests.
- Added a standardized pull request template.

[Unreleased]: https://github.com/overl0ad1ng/tsukiue/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/overl0ad1ng/tsukiue/releases/tag/v0.1.0
