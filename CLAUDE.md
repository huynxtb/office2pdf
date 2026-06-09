# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

office2pdf is a small Go HTTP service that converts Office documents (Excel/Word and related formats) to PDF by shelling out to headless LibreOffice (`soffice`). It uses the Go standard library only — no third-party dependencies — and is intended to run in Docker, where LibreOffice and the required fonts are installed.

## Commands

```bash
# Build / vet everything
go build ./...
go vet ./...
gofmt -s -w .

# Run locally (API_KEY is required; soffice must be on PATH for conversions)
API_KEY=my-secret go run .

# Tests (no test files exist yet; this is the command to use when adding them)
go test ./...
go test ./internal/server -run TestName   # a single test

# Full pre-commit gate
gofmt -s -w . && go vet ./... && go build ./... && go test ./...

# Run the full stack (LibreOffice + fonts) in Docker
API_KEY=my-secret docker compose up --build
```

There is no separate lint config; `gofmt` + `go vet` are the standard checks.

## Architecture

Single binary. `main.go` (package `main`) only wires things together: `config.Load()` → `server.New(cfg)` → `http.Server` with `app.Handler()`. All logic lives under `internal/`:

- `internal/config` — `Config` struct + `Load()`, read entirely from environment variables. Missing `API_KEY` or an invalid integer env var calls `log.Fatal` (fail fast at startup).
- `internal/convert` — `ToPDF()` runs `soffice`, and `ExtFilter` maps each supported extension to a LibreOffice PDF export filter (`calc_pdf_Export` for spreadsheets, `writer_pdf_Export` for documents).
- `internal/filename` — `Sanitize()` and `ContentDisposition()`; pure string/encoding helpers with no other dependencies.
- `internal/server` — the HTTP layer. `App` (in `server.go`) holds `cfg` and a `sem` semaphore; handlers and middleware are methods on `App` so there is no global state. `handler.go` is the `/convert` flow; `middleware.go` is the API-key check and JSON error helper.

Dependency direction: `server` imports `config`, `convert`, and `filename`; those three never import each other or `server`.

### Key design points (the non-obvious parts)

- **Per-request isolation enables parallelism.** Each `/convert` request gets its own temp job dir (`os.MkdirTemp` under `WORK_DIR`) holding the input, the output PDF, and a dedicated LibreOffice profile passed via `-env:UserInstallation`. By default LibreOffice locks a single shared profile and allows only one instance — the per-job profile is what lets multiple `soffice` processes run concurrently. The job dir is `defer os.RemoveAll`'d, so temp files are gone right after the response is sent.
- **Concurrency is capped by a semaphore**, sized to `LO_CONCURRENCY`. `soffice` is RAM/CPU heavy, so excess requests block on the semaphore (and bail early if the client cancels) rather than forking freely.
- **Two distinct filenames.** The internal processing name is `YYYYMMDD_hhmmss_<sanitized>` (unique within the job dir); the user-supplied `filename` form field only controls the download name sent in `Content-Disposition`. `ContentDisposition()` emits both an ASCII `filename=` and an RFC 5987 `filename*=` so non-Latin names (Vietnamese/Japanese) survive.
- The output filter is chosen purely from the uploaded file's extension via `ExtFilter`; unknown extensions are rejected with 400 before any work starts.

## Configuration & deployment

- All config is environment variables (see `.env.example` and the README table): `API_KEY` (required), `PORT`, `LO_CONCURRENCY`, `CONVERT_TIMEOUT_SECONDS`, `MAX_UPLOAD_MB`, `WORK_DIR`.
- `WORK_DIR` must match the tmpfs mount path in `docker-compose.yml` (both default to `/tmp/office2pdf`) — keep them in sync if you change one. The Dockerfile sets `WORK_DIR` for the image.
- The runtime image is `debian:bookworm-slim` with `libreoffice-{calc,writer}-nogui` plus Noto CJK / IPA / Liberation fonts (covers Vietnamese + Japanese), running as a non-root user with a UTF-8 locale.

## Conventions

- The module path is `office2pdf` (imports are `office2pdf/internal/...`). The repo was renamed from `xlsx-to-pdf`; if you add references to the binary or work dir, use `office2pdf`.
- Comments and docs are in English. Error-response bodies are JSON: `{"error": "..."}`.
