---
title: Contributing to flow
description: "How to contribute to flow: set up a development environment, understand the project layout, run the test suites, and work with generated code."
---

# Contributing to flow

<p class="badge-row">
  <a href="https://deepwiki.com/flowexec/flow"><img src="https://img.shields.io/badge/DeepWiki-ask%20about%20flow-blue" alt="Ask DeepWiki"></a>
  <a href="https://pkg.go.dev/github.com/flowexec/flow"><img src="https://pkg.go.dev/badge/github.com/flowexec/flow.svg" alt="Go Reference"></a>
  <a href="https://github.com/flowexec/flow/actions?query=branch%3Amain"><img src="https://img.shields.io/github/check-runs/flowexec/flow/main" alt="GitHub branch check runs"></a>
  <a href="https://app.codecov.io/gh/flowexec/flow"><img src="https://img.shields.io/codecov/c/github/flowexec/flow" alt="Codecov"></a>
</p>

This document provides an overview of how to contribute to the flow project, including setting up your development environment, understanding the project structure, and running tests.

> [!TIP]
> Getting oriented in an unfamiliar codebase is the slow part.
> [DeepWiki](https://deepwiki.com/flowexec/flow) indexes this repository and answers questions
> against the source — use the **Ask AI** button in the nav on any page of this site, or read the
> generated wiki directly. It is a fast way to find the right file before you start reading.

Before getting started, please read our [Code of Conduct](https://github.com/flowexec/flow/blob/main/.github/CODE_OF_CONDUCT.md) and [Contributing Guidelines](https://github.com/flowexec/flow/blob/main/.github/CONTRIBUTING.md).

**Ways to Contribute**

- **Report bugs** - [Open an issue](https://github.com/flowexec/flow/issues/new) with reproduction steps
- **Suggest features** - Share ideas for new functionality
- **Improve documentation** - Fix typos, add examples, or clarify explanations
- **Write code** - Fix bugs, implement features, or optimize performance
- **Share examples** - Contribute to the [examples repository](https://github.com/flowexec/examples)

## Quick Start 

**Prerequisites**

- **Go** - See [go.mod](https://github.com/flowexec/flow/blob/main/go.mod) for the required version
- **flow CLI** - Install the [latest version](installation.md) before developing

```sh
# Clone and set up the repository
git clone https://github.com/flowexec/flow.git
cd flow

# Register the repo as a flow workspace
flow workspace add flow . --set

# Install development dependencies
flow install tools

# Verify everything works
flow validate
```

## Development Executables

The flow project uses flow itself for development! Here are the key commands:

```sh
# Build the CLI binary
flow build binary ./bin/flow

# Run all validation (tests, linting, code generation)
flow validate

# Run specific checks
flow test                 # All tests (unit + e2e)
flow test unit            # Unit tests only
flow test e2e             # E2E tests only
flow generate             # Code generation (CLI types + docs)
flow lint                 # Linting only
flow scan security        # Vulnerability scanning

# Install/update Go tools
flow install tools

# Update Go dependencies
flow update modules
```

## Project Structure

```
flow/
├── .execs/             # Development workflows
├── cmd/                # CLI entry point
├── docs/               # Documentation
├── internal/           # Core application logic
│   ├── cache/          # Executable and workspace caching logic
│   ├── context/        # Global application context
│   ├── io/             # Terminal user interface and I/O
│   ├── runner/         # Executable execution engine
│   ├── services/       # Business logic services
│   ├── templates/      # Templating system for workflows
│   └── vault/          # Secret management
├── tests/              # CLI end-to-end test suite
└── types/              # Generated types from schemas
```

_Some directories are omitted for brevity._

## Working with Generated Code

flow uses code generation extensively:

### Go CLI Type Generation <!-- {docsify-ignore} -->

Types are generated from YAML schemas using [go-jsonschema](https://github.com/atombender/go-jsonschema):

```sh
# Regenerate types after schema changes
flow generate cli
```

**Important**: When modifying types, edit the `schemas/*.yaml` files, not the generated Go files in `types/`.

After regenerating schemas you can validate existing flow files against the updated schema:

```sh
flow schema validate path/to/file.flow
# Use --strict to also catch unknown keys
flow schema validate --strict path/to/file.flow
```

### Documentation Generation

CLI and type documentation is generated automatically:

```sh
# Updates both CLI docs and type reference docs
flow generate docs
```

## TUI Development

flow uses [tuikit](tuikit.md) for terminal interface development:

**Local Development**

```sh
# Link to local tuikit for development
go mod edit -replace github.com/flowexec/tuikit=../tuikit

# Test TUI changes
flow build binary ./bin/flow-dev
./bin/flow-dev browse
```

## Development Tools

### Required Tools

These are installed at their pinned versions by `flow install tools`:

- [cobra-cli](https://github.com/spf13/cobra-cli) - CLI scaffolding
- [goreleaser](https://goreleaser.com/) - Binary builds and package distribution

These are pinned in `go.mod` with `tool` directives and run with `go tool`, so they need no install:

- [mockgen](https://github.com/uber-go/mock) - Generate test mocks
- [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) - Vulnerability scanning

[golangci-lint](https://golangci-lint.run/) runs at a pinned version through `go run` in `flow lint`.

### Additional Tools

- [go-jsonschema](https://github.com/atombender/go-jsonschema) - Generate Go types from YAML schemas (used by `flow generate cli`)
- [Docker Buildx](https://docs.docker.com/buildx/) - Multi-arch container builds (included with Docker Desktop)

## Testing Releases Locally

flow uses a hybrid release system combining goreleaser (for binaries) and Docker buildx (for multi-arch containers):

```sh
# Test binary builds locally (no publish)
flow build snapshot

# Test Docker build locally for current platform (no push)
flow build docker-local -p IMAGE_TAG=dev

# Verify release configuration
flow check release
```

**Dry-Run Safety**: All `build` executables are safe to run locally. They create artifacts in `dist/` without publishing to GitHub or container registries.

**CI-Only Publishing**: The `publish` executables are restricted to CI environments and will refuse to run locally unless explicitly confirmed.
