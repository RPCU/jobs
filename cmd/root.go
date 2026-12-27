// Package cmd implements the jobs command line: `serve` (the default)
// and `version`.
package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sync"
	"syscall"
	"time"

	"github.com/RPCU/jobs/internal/auth"
	"github.com/RPCU/jobs/internal/bot"
	"github.com/RPCU/jobs/internal/config"
	"github.com/RPCU/jobs/internal/job"
	"github.com/RPCU/jobs/internal/server"
	"github.com/RPCU/jobs/internal/source"
)

// Version and Commit are set at build time with -ldflags -X.
var (
	Version = "dev"
	Commit  = "unknown"
)

// Execute runs the command named by args and returns the process exit code.
func Execute(args []string) int {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "serve":
		log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		if err := serve(log); err != nil {
			log.Error("stopped", "error", err)
			return 1
		}
		return 0
	case "version":
		fmt.Printf("jobs %s (%s)\n", Version, Commit)
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: jobs [serve|version]\n\nSettings are JOBS_* environment variables, see the README.")
		return 2
	}
}

// lockTimeout is longer than what Kubernetes leaves an old pod to stop.
const lockTimeout = 45 * time.Second

func newServer(ctx context.Context, cfg config.Config, log *slog.Logger, background *sync.WaitGroup) (*server.Server, error) {
	if cfg.Demo {
		// Nothing runs: the demo reads and posts nothing.
		board := source.Open("", log)
		board.Put(source.Demo(time.Now()))
		store := bot.Memory(bot.Start(time.Now()))
		return server.New(cfg, log, store, board, bot.NewPoster(store, board, log, cfg.PublicURL, cfg.Location), nil)
	}
	wait, cancel := context.WithTimeout(ctx, lockTimeout)
	defer cancel()
	if err := bot.Lock(wait, cfg.DataFile); err != nil {
		return nil, err
	}
	store, err := bot.Open(cfg.DataFile)
	if err != nil {
		return nil, err
	}
	a, err := auth.New(cfg, log)
	if err != nil {
		return nil, err
	}
	debug.SetMemoryLimit(384 << 20) // the pod has 512 MiB
	board := source.Open(filepath.Join(filepath.Dir(cfg.DataFile), "found.json"), log)
	board.Filters = func() []job.Filter {
		var out []job.Filter
		for _, b := range store.Read().Bots {
			if b.On {
				out = append(out, b.Filter)
			}
		}
		return out
	}
	poster := bot.NewPoster(store, board, log, cfg.PublicURL, cfg.Location)
	background.Go(func() { board.Run(ctx) })
	background.Go(func() { poster.Run(ctx) })
	return server.New(cfg, log, store, board, poster, a)
}

func serve(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	var background sync.WaitGroup
	srv, err := newServer(ctx, cfg, log, &background)
	if err != nil {
		return err
	}
	h := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
	errCh := make(chan error, 1)
	go func() { errCh <- h.ListenAndServe() }()
	log.Info("serving", "addr", h.Addr, "demo", cfg.Demo, "version", Version, "commit", Commit)
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	err = h.Shutdown(shutdown)
	// A post on its way out has to be saved, or it goes out twice.
	done := make(chan struct{})
	go func() { background.Wait(); close(done) }()
	select {
	case <-done:
	case <-shutdown.Done():
	}
	return err
}
