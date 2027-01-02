package maintenance

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// Run is owned by the API process, independent of HTTP route registration.
func Run(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		sweep(ctx, db)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func sweep(ctx context.Context, db *sql.DB) {
	for _, job := range jobs {
		if ctx.Err() != nil {
			return
		}
		run, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err := db.ExecContext(run, job.query)
		cancel()
		if err != nil && ctx.Err() == nil {
			log.Printf("cleanup %s: %v", job.name, err)
		}
	}
}
