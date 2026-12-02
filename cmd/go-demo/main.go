package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	buildInfo "github.com/epam/edp-common/pkg/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v2"

	"github.com/KubeRocketCI/go-demo/internal/api"
)

const (
	healthPath      = "/healthz"
	requestTimeout  = 60 * time.Second
	shutdownTimeout = 30 * time.Second
)

func main() {
	config := api.GetConfig()
	logger := initLogger()
	info := buildInfo.Get()

	logger.Info("Starting the go-demo API server",
		"version", info.Version,
		"git-commit", info.GitCommit,
		"git-tag", info.GitTag,
		"build-date", info.BuildDate,
		"go-version", info.Go,
		"platform", info.Platform,
		"port", config.Port,
	)

	server := &http.Server{
		Handler:           api.NewHTTPHandler(api.BuildHandler(), newRouter(logger)),
		Addr:              ":" + config.Port,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}

		return
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("Graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}

func newRouter(logger *httplog.Logger) *chi.Mux {
	r := chi.NewMux()
	r.Use(httplog.RequestLogger(logger, []string{healthPath}))
	r.Use(middleware.Timeout(requestTimeout))
	r.Use(middleware.Heartbeat(healthPath))

	return r
}

func initLogger() *httplog.Logger {
	l := httplog.NewLogger("go-demo", httplog.Options{
		JSON:            true,
		LogLevel:        slog.LevelDebug,
		Concise:         true,
		RequestHeaders:  false,
		TimeFieldFormat: time.RFC3339,
		QuietDownRoutes: []string{
			"/",
		},
		QuietDownPeriod: 10 * time.Second,
	})

	slog.SetDefault(l.Logger)

	return l
}
