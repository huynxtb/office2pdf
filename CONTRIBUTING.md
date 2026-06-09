# Contributing to office2pdf

Thanks for your interest in contributing! This document explains how to set up
the project, the conventions we follow, and how to submit changes.

By participating in this project you agree to abide by our
[Code of Conduct](CODE_OF_CONDUCT.md).

## Getting started

office2pdf is a small Go service (standard library only, no third-party
dependencies) that converts Office documents to PDF via headless LibreOffice.

### Prerequisites

- Go 1.22 or newer
- LibreOffice (`soffice` on your `PATH`) for running conversions locally, or
- Docker / Docker Compose to run the full stack

### Build & run locally

```bash
# Build everything
go build ./...

# Run the server (API_KEY is required)
API_KEY=my-secret go run .
```

### Run with Docker

```bash
API_KEY=my-secret docker compose up --build
```

## Project layout

| Path | Responsibility |
|---|---|
| `main.go` | Startup: load config, create work dir, run server |
| `internal/config/` | Read configuration from environment variables |
| `internal/convert/` | Call LibreOffice (`soffice`) to convert |
| `internal/filename/` | Sanitize filenames, build the `Content-Disposition` header |
| `internal/server/` | HTTP `App`, routes, `/convert` handler, API-key middleware |

Keep packages focused and avoid global state — handlers are methods on `App` so
they stay testable.

## Development conventions

- **Formatting:** run `gofmt -s -w .` (or `go fmt ./...`) before committing.
- **Vetting:** `go vet ./...` must pass.
- **Build:** `go build ./...` must succeed.
- **Tests:** add tests for new behavior and run `go test ./...`.
- Prefer the standard library; introduce a dependency only with a clear reason.
- Match the style and comment density of the surrounding code.

Quick pre-commit check:

```bash
gofmt -s -w . && go vet ./... && go build ./... && go test ./...
```

## Submitting changes

1. Fork the repo and create a feature branch (`git checkout -b feature/my-change`).
2. Make your change with focused, descriptive commits.
3. Ensure the pre-commit checks above all pass.
4. Update `README.md` and other docs if behavior or configuration changed.
5. Open a pull request describing **what** changed and **why**.

## Reporting bugs & requesting features

Open an issue with:

- What you expected to happen and what actually happened.
- Steps to reproduce (sample file type, request, config).
- Relevant logs and your environment (OS, Go version, LibreOffice version).

For security-sensitive reports, please contact the maintainer privately at
<huy.nguyen@arentvn.com> rather than opening a public issue.
