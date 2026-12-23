package runtime

import (
	"context"
	"fmt"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/database"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/transport"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func valid(addr string) bool {
	h, p, e := net.SplitHostPort(addr)
	n, err := strconv.Atoi(p)
	return e == nil && err == nil && h != "" && n > 0 && n <= 65535
}
func Run(role string) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", role)
	if len(os.Args) > 1 && os.Args[1] == "probe" {
		c := http.Client{Timeout: 4 * time.Second}
		r, e := c.Get("http://127.0.0.1:8080/ready")
		if e != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		r.Body.Close()
		return
	}
	if e := serve(role, log); e != nil {
		log.Error(e.Error())
		os.Exit(1)
	}
}
func serve(role string, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, cache := os.Getenv("DB_ADDR"), os.Getenv("REDIS_ADDR")
	if !valid(db) || !valid(cache) {
		return fmt.Errorf("invalid DB_ADDR or REDIS_ADDR")
	}
	if os.Getenv("DB_PASSWORD") == "" {
		return fmt.Errorf("DB_PASSWORD required")
	}
	cfg, err := pgxpool.ParseConfig("user=edge dbname=edge sslmode=disable")
	if err != nil {
		return fmt.Errorf("database configuration invalid")
	}
	host, port, _ := net.SplitHostPort(db)
	n, _ := strconv.Atoi(port)
	cfg.ConnConfig.Host = host
	cfg.ConnConfig.Port = uint16(n)
	cfg.ConnConfig.Password = os.Getenv("DB_PASSWORD")
	limit := int64(4)
	if raw := os.Getenv("DB_POOL_LIMIT"); raw != "" {
		limit, err = strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return fmt.Errorf("invalid DB_POOL_LIMIT")
		}
	}
	pool, err := database.Open(ctx, cfg, int32(limit))
	if err != nil {
		return fmt.Errorf("database initialization failed")
	}
	defer pool.Close()
	client := redis.NewClient(&redis.Options{Addr: cache, ContextTimeoutEnabled: true, MaxRetries: -1})
	defer client.Close()
	r := chi.NewRouter()
	r.Get("/live", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	ready := func(ctx context.Context) bool { return pool.Ping(ctx) == nil && client.Ping(ctx).Err() == nil }
	if role == "api" {
		transport.Mount(r, database.New(pool), ready, log)
		transport.MountIdentity(r, pool, client, os.Getenv("MAIL_KEY"), log)
	}
	r.Get("/ready", func(w http.ResponseWriter, req *http.Request) {
		c, cancel := context.WithTimeout(req.Context(), 3*time.Second)
		defer cancel()
		if !ready(c) {
			http.Error(w, "unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	srv := http.Server{Addr: ":8080", Handler: r, ReadTimeout: 8 * time.Second, WriteTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("starting")
	select {
	case <-failed:
		return fmt.Errorf("listener failed")
	case <-ctx.Done():
		log.Info("stopping")
	}
	timeout, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return srv.Shutdown(timeout)
}
