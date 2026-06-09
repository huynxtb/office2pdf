// Package server provides the HTTP API /convert: it receives an Office file,
// calls LibreOffice to convert it to PDF, and returns the result.
package server

import (
	"net/http"

	"office2pdf/internal/config"
)

// App bundles the config and the semaphore; handlers are methods on App
// (no global state → easier to test and read).
type App struct {
	cfg config.Config
	sem chan struct{} // semaphore limiting how many soffice processes run in parallel
}

// New builds an App from config, sizing the semaphore to the configured
// concurrency level.
func New(cfg config.Config) *App {
	return &App{
		cfg: cfg,
		sem: make(chan struct{}, cfg.Concurrency),
	}
}

// Handler registers the routes and returns the http.Handler for the server.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/convert", a.requireAPIKey(a.handleConvert))
	return mux
}
