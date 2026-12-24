// Command server runs the Tiiv Network app.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/brunoavila55/tiiv_network/internal/auth"
	"github.com/brunoavila55/tiiv_network/internal/backup"
	"github.com/brunoavila55/tiiv_network/internal/config"
	httpapi "github.com/brunoavila55/tiiv_network/internal/http"
	"github.com/brunoavila55/tiiv_network/internal/mcpserver"
	"github.com/brunoavila55/tiiv_network/internal/queue"
	"github.com/brunoavila55/tiiv_network/internal/store"
	"github.com/brunoavila55/tiiv_network/web"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tiiv-network:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.FromEnv()
	if err != nil {
		return fmt.Errorf("configuração inválida:\n%w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := store.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}

	queue.SetDiff(func(old, current []string) (removed, added []int) {
		for _, h := range backup.Diff(old, current, 0) {
			for _, line := range h.Lines {
				switch line.Op {
				case "-":
					removed = append(removed, *line.OldLine)
				case "+":
					added = append(added, *line.NewLine)
				}
			}
		}
		return removed, added
	})
	q := store.New(db)
	srv := &httpapi.Server{
		Cfg: cfg, DB: db, Q: q, Log: log,
		Auth: auth.NewService(db, cfg.SessionSecret),
		Web:  web.App(),
	}
	srv.MCP = mcpserver.New(db, srv.Auth, cfg.AppBaseURL)

	go func() {
		sweep := time.NewTicker(time.Minute)
		defer sweep.Stop()
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		cleanup := func() {
			if err := q.DeleteExpiredSessions(ctx); err != nil && ctx.Err() == nil {
				log.Error("delete expired sessions", "error", err)
			}
		}
		cleanup()
		for {
			if err := q.QueueExpire(ctx); err != nil && ctx.Err() == nil {
				log.Error("expire queue reservations", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				cleanup()
			case <-sweep.C:
			}
		}
	}()

	hs := &http.Server{
		Addr: cfg.HTTPListen, Handler: srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute,
	}
	errc := make(chan error, 1)
	go func() { errc <- hs.ListenAndServe() }()
	log.Info("server started", "listen", cfg.HTTPListen)
	select {
	case err := <-errc:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := hs.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// healthcheck is used by the container, which has no shell or curl.
func healthcheck() int {
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1:8080/healthz")
	if err != nil {
		return 1
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
