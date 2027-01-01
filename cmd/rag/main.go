package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/coe-dsai-tilp/rag/internal/rag"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := rag.LoadConfig()
	if err != nil {
		log.Error("invalid configuration", "err", err.Error())
		os.Exit(1)
	}

	searcher := rag.NewSearchClient(cfg.SearchURL, cfg.SearchTimeout)
	var gen rag.Generator
	if cfg.LLMURL != "" {
		gen = rag.NewOpenAIChatGenerator(cfg.LLMURL, cfg.LLMModel, cfg.LLMKey, cfg.LLMTimeout)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           rag.NewServer(cfg, searcher, gen, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.SearchTimeout + cfg.LLMTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("rag service listening", "addr", cfg.Addr, "explain_enabled", gen != nil)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err.Error())
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err.Error())
		os.Exit(1)
	}
	log.Info("rag service stopped")
}
