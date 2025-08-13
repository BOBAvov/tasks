package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tasks/internal/logger"
	"tasks/internal/repository/inmemory"
	"tasks/internal/service"
	httptransport "tasks/internal/transport/http"
)

func main() {
	// Flags
	addr := flag.String("addr", ":8080", "HTTP listen address")
	logBuffer := flag.Int("log-buffer", 1024, "async logger buffer size")
	shutdownTimeout := flag.Duration("shutdown-timeout", 10*time.Second, "graceful shutdown timeout")
	flag.Parse()

	// Async logger
	l := logger.NewAsyncLogger(os.Stdout, *logBuffer)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()

	// DI: repo -> service -> http handlers
	repo := inmemory.NewTaskRepository()
	svc := service.NewTaskService(repo, l)
	handler := httptransport.NewHandler(svc, l)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler.Routes(),
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		l.Info("http_server_start", map[string]any{"addr": *addr})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// OS signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		l.Info("signal_received", map[string]any{"signal": sig.String()})
	case err := <-errCh:
		l.Error("http_server_error", map[string]any{"error": err.Error()})
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), *shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		l.Error("http_server_shutdown_error", map[string]any{"error": err.Error()})
	} else {
		l.Info("http_server_shutdown_ok", nil)
	}

	stats := l.Stats()
	log.Printf("logger stats: dropped=%d\n", stats.Dropped)
}
