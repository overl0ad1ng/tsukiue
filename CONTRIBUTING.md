# Contributing to Tsukiue

<p align="center">
  English | <a href="./CONTRIBUTING.zh.md">简体中文</a>
</p>

Thank you for considering contributing to Tsukiue! Whether you're reporting bugs, improving documentation, or submitting pull requests, every contribution matters.

## Reporting Bugs and Suggesting Features

- **Search first**: Before opening a new issue, please check existing issues to avoid duplicates.
- **Bug reports**: Please include your operating system, Go version (`go version`), steps to reproduce the issue, and a comparison of the expected and actual behavior.
- **Feature requests**: Clearly describe the use case, the motivation behind the proposed change, and what it aims to achieve.

## Local Development

### Prerequisites

- **Go**: Make sure you have a recent version of Go installed. Refer to the `go.mod` file in the project root for the minimum required version.
- **Task (optional)**: This project uses Task (`Taskfile.yml`) to simplify common build and test commands.

### Development Workflow

1. Fork and clone the repository:

```bash
git clone https://github.com/<your-username>/tsukiue.git
cd tsukiue
```

2. Download dependencies and run tests:

```bash
go mod download
task test # Alternatively: go test -race -v ./...
```

## Coding Guidelines and Standards

- **Code formatting**: All Go code must be formatted using `gofmt` (or `goimports`).
- **Static analysis**: Before submitting your changes, ensure that `task lint` (or `go vet ./...` / `golangci-lint run`) passes without warnings.
- **Unit tests**: When adding or modifying application logic, include corresponding table-driven tests and ensure that all tests pass with the race detector (`-race`) enabled.
- **Dependency management**: Avoid introducing unnecessary third-party dependencies. If you modify `go.mod`, run `go mod tidy` to keep dependencies clean.

## Pull Request Process

1. Create a feature branch from `main`:

```bash
git checkout -b feat/your-feature-name
```

2. **Keep changes focused**: Each pull request should address a single bug or introduce a standalone feature whenever possible.
3. **Commit conventions**: We recommend following the Conventional Commits specification (e.g., `feat: add timeout option`, `fix: handle EOF on close`).
4. **Submit a pull request**: Clearly describe your changes and reference any relevant issues (e.g., `Closes #12`).

## AI-Generated Code Policy

This project does not accept large amounts of AI-generated code that have not been thoroughly reviewed ("AI slop"). You are welcome to use AI tools to assist with local development, but you must take full responsibility for every line of code you submit.

- **No bulk submissions of AI-generated code**: Do not submit entire features, large-scale refactors, or unnecessary filler code generated entirely by AI.
- **Full understanding is required**: Before submitting a pull request, you must personally review, test, and thoroughly understand every change it introduces. If you are unable to clearly explain the implementation during code review, your pull request will be closed.
- **Disclose significant AI assistance**: If any portion of your code or tests was developed with substantial assistance from AI tools, you must disclose this in the pull request description.
- **Maintainer discretion**: Maintainers reserve the right to close pull requests suspected of containing low-quality or unverified AI-generated code without conducting a detailed review.
