package platform

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

type metricsKey struct{}
type startKey struct{}
type metrics struct {
	route string
	nanos atomic.Int64
	count atomic.Int64
}

func threshold(name string, fallback int) time.Duration {
	ms, e := strconv.Atoi(os.Getenv(name))
	if e != nil || ms < 0 {
		ms = fallback
	}
	return time.Duration(ms) * time.Millisecond
}

var slowRequest = threshold("SLOW_REQUEST_MS", 300)
var slowQuery = threshold("SLOW_QUERY_MS", 150)

type queryTiming struct{}

func (queryTiming) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if ctx.Value(metricsKey{}) == nil {
		return ctx
	}
	return context.WithValue(ctx, startKey{}, time.Now())
}
func (queryTiming) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	m, _ := ctx.Value(metricsKey{}).(*metrics)
	if m == nil {
		return
	}
	started, ok := ctx.Value(startKey{}).(time.Time)
	if !ok {
		return
	}
	elapsed := time.Since(started)
	m.nanos.Add(elapsed.Nanoseconds())
	m.count.Add(1)
	if slowQuery > 0 && elapsed >= slowQuery {
		log.Printf("slow_query route=%q duration=%s", m.route, elapsed)
	}
}

func OpenDatabase(dsn string) (*sql.DB, error) {
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil {
		return nil, e
	}
	cfg.Tracer = queryTiming{}
	return stdlib.OpenDB(*cfg), nil
}

// Measure tracks database calls until response headers are written.
func Measure(r *http.Request, route string) (*http.Request, func(http.ResponseWriter, int)) {
	started := time.Now()
	m := &metrics{route: route}
	return r.WithContext(context.WithValue(r.Context(), metricsKey{}, m)), func(w http.ResponseWriter, status int) {
		elapsed := time.Since(started)
		// SQL durations are cumulative. Concurrent dashboard reads can exceed wall time.
		db := float64(m.nanos.Load()) / 1e6
		w.Header().Set("Server-Timing", fmt.Sprintf("app;dur=%.2f, db;dur=%.2f, queries;desc=\"%d\"", float64(elapsed.Nanoseconds())/1e6, db, m.count.Load()))
		if slowRequest > 0 && elapsed >= slowRequest {
			log.Printf("slow_request route=%q status=%d duration=%s queries=%d db_ms=%.2f", route, status, elapsed, m.count.Load(), db)
		}
	}
}
