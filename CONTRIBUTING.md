# Contributing to POLTERGEIST-ASTRAL

Thank you for your interest in contributing! This document outlines our process and expectations.

## Setup

1. Clone the repository
2. Install Go 1.23 or later
3. `go mod download` to fetch dependencies
4. `make test` to verify your setup

### Dev Containers / Codespaces

Prefer using **VS Code Dev Containers** or **GitHub Codespaces** for a consistent development environment:

- **VS Code Dev Containers**: Open the workspace in VS Code, install the Dev Containers extension, and select "Reopen in Container"
- **GitHub Codespaces**: Click "Code" → "Codespaces" → "Create codespace on main" to launch a fully-configured environment in the browser

The dev container is configured in [.devcontainer/devcontainer.json](.devcontainer/devcontainer.json) with Go 1.23, the golang.go extension, and golangci-lint pre-installed.

## Making Changes

### Branch and Commit Style

- **Branches**: Use descriptive names: `feature/`, `fix/`, `docs/`, `refactor/`, etc.
  - Example: `feature/horizon-client`, `fix/cors-headers`, `docs/architecture`
- **Commits**: Write clear, atomic commits
  - Prefix: `feat:`, `fix:`, `docs:`, `test:`, `chore:`, `refactor:`
  - Example: `feat: implement Horizon client`, `fix: validate configuration at startup`
  - Use present tense ("add" not "added")
- **PRs**: One feature or fix per PR. Link related issues.

### Code Standards

- Follow the technical standards in [.kiro/steering/tech.md](.kiro/steering/tech.md)
- Run `make lint` before submitting — your code must pass linting
- Write tests for new functionality (table-driven tests preferred)
- Ensure tests pass: `make test`
- No external dependencies without justification (see tech.md)

### Running Tests Locally

```bash
make verify        # Run all verification checks (vet, test, build)
make test          # Run all tests with coverage
```

Coverage report is generated at `coverage.html`.

## Picking an Issue

- Look for issues labeled `good first issue` or `help wanted`
- Ask questions in the issue discussion if anything is unclear
- Comment on the issue to let us know you're working on it
- Submit a draft PR early to get feedback

## PR Checklist

Before submitting a pull request:

- [ ] I have read the [technical standards](./kiro/steering/tech.md)
- [ ] My code follows the project style (run `make lint`)
- [ ] I have added tests for new functionality
- [ ] All tests pass (`make test`)
- [ ] No new external dependencies (or justified in the PR description)
- [ ] My commits are clear and atomic
- [ ] I have updated documentation if needed (README, ARCHITECTURE.md, etc.)
- [ ] I have not committed secrets, .env files, or sensitive data
- [ ] I have linked related issues

## Documentation

- **Code comments**: Explain _why_, not _what_. The code shows what; comments show intent.
- **Package docs**: Each package has a `doc.go` file with a one-line package comment
- **Architecture**: Changes to the system design should be reflected in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- **Config**: New environment variables must be documented in `.env.example` and [README.md](README.md)

## Safety & Ethics

- **Read-only**: Never submit changes that accept, store, or transmit secret keys
- **Hedged wording**: Use "may indicate", "consistent with", etc.; never label real accounts as malicious
- **Synthetic data only**: All examples and tests use synthetic or anonymized data
- **Input validation**: Validate all user input at the boundary

See [.kiro/steering/safety.md](.kiro/steering/safety.md) for details.

## Questions?

- Open a discussion: https://github.com/poltergeist-astral/poltergeist-astral/discussions
- Review existing issues and PRs
- Check the [architecture docs](docs/ARCHITECTURE.md)

Thank you for contributing!
