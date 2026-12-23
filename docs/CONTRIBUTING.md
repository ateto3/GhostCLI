# Contributing to GhostCLI

Thank you for your interest in contributing! GhostCLI is an open-core project and we welcome contributions of all kinds.

## Getting Started

1. Fork the repository.
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/ghostcli.git`
3. Create a branch: `git checkout -b feature/my-feature`
4. Make your changes.
5. Run tests: `go test ./internal/...`
6. Push and open a Pull Request.

## Development Guidelines

- Write tests for new functionality.
- Follow Go standard formatting (`gofmt`).
- Keep the TUI responsive: avoid blocking the main goroutine.
- Document public functions and types.

## Code of Conduct

See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

By contributing, you agree that your contributions will be licensed under the MIT License.