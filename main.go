// office2pdf: Web API that converts Excel/Word to PDF using headless LibreOffice.
//
// Source layout:
//
//	main.go                        — startup: load config, create work dir, run server
//	internal/config/config.go      — read configuration from environment variables
//	internal/convert/convert.go    — call LibreOffice (soffice) to convert
//	internal/filename/filename.go  — sanitize filenames, build Content-Disposition header
//	internal/server/server.go      — App + route registration
//	internal/server/handler.go     — /convert flow (receive file → name it → convert → return → delete)
//	internal/server/middleware.go  — check X-API-KEY, JSON error helper
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"office2pdf/internal/config"
	"office2pdf/internal/server"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.WorkDir, 0o755); err != nil {
		log.Fatalf("cannot create work dir %s: %v", cfg.WorkDir, err)
	}

	app := server.New(cfg)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("listening on :%s (concurrency=%d, timeout=%s, max-upload=%dMB)",
		cfg.Port, cfg.Concurrency, cfg.ConvertTimeout, cfg.MaxUploadBytes>>20)
	log.Fatal(srv.ListenAndServe())
}
