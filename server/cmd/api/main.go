package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sakura/server/internal/account"
	"sakura/server/internal/admin"
	"sakura/server/internal/attempt"
	"sakura/server/internal/learning"
	"sakura/server/internal/media"
	"sakura/server/internal/paper"
	p "sakura/server/internal/platform"
	"sakura/server/internal/question"
	"sakura/server/internal/review"
	"sakura/server/internal/site"
	"sakura/server/migrations"
	"syscall"
	"time"
)

func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}
func run() error {
	demo := flag.Bool("demo", false, "load original N3 sample")
	migrateOnly := flag.Bool("migrate-only", false, "apply migrations then exit")
	flag.Parse()

	dataSourceName := os.Getenv("DATABASE_URL")
	if dataSourceName == "" {
		return fmt.Errorf("请设置 DATABASE_URL，或从项目根目录使用 docker compose up --build")
	}
	dataBase, e := sql.Open("pgx", dataSourceName)
	if e != nil {
		return e
	}
	defer dataBase.Close()
	dataBase.SetMaxOpenConns(16)
	dataBase.SetMaxIdleConns(4)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	initCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if e = migrations.Apply(initCtx, dataBase); e != nil {
		return e
	}
	if *demo {
		if e = migrations.SeedDemo(initCtx, dataBase); e != nil {
			return e
		}
	}
	if *migrateOnly {
		return nil
	}
	a := p.API{DB: dataBase, Mux: http.NewServeMux()}
	if err := account.Register(ctx, a); err != nil {
		return err
	}
	question.Register(a)
	learning.Register(a)
	paper.Register(a)
	attempt.Register(a)
	review.Register(a)
	site.Register(a, os.Getenv("SITE_DIR"))
	root := env("MEDIA_ROOT", "./media")
	media.Register(a, root)
	if err := admin.Register(a, root, os.Getenv("ADMIN_IMPORT_TOKEN")); err != nil {
		return err
	}
	a.Route("GET /healthz", false, func(r p.Request) (any, error) {
		return map[string]string{"status": "ok"}, dataBase.PingContext(r.Context())
	})
	srv := &http.Server{Addr: env("LISTEN_ADDR", "127.0.0.1:8080"), Handler: a.Mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { log.Printf("listening on %s", srv.Addr); done <- srv.ListenAndServe() }()
	select {
	case e := <-done:
		return e
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
func main() {
	if e := run(); e != nil && !errors.Is(e, http.ErrServerClosed) {
		log.Fatal(e)
	}
}
