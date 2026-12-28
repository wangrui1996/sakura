package platform

import (
	"context"
	"log"
	"sync"
	"time"
)

// Each section owns its response fields. Workers never write the response map.
type Section struct {
	Keys []string
	Load func(Request) (map[string]any, error)
}

func Field(key string, load Handler) Section {
	return Section{[]string{key}, func(r Request) (map[string]any, error) {
		v, e := load(r)
		return map[string]any{key: v}, e
	}}
}

// Limit database fan-out per HTTP request. A slow section cannot consume
// the entire client deadline or discard successful sibling queries.
func Collect(r Request, out map[string]any, jobs []Section, limit time.Duration) map[string]any {
	type result struct {
		values map[string]any
		err    error
	}
	results := make([]result, len(jobs))
	var wg sync.WaitGroup
	queue := make(chan int, len(jobs))
	for i := range jobs {
		queue <- i
	}
	close(queue)
	for range min(2, len(jobs)) {
		wg.Go(func() {
			for i := range queue {
				ctx, cancel := context.WithTimeout(r.Context(), limit)
				local := r
				local.Request = r.WithContext(ctx)
				results[i].values, results[i].err = jobs[i].Load(local)
				cancel()
			}
		})
	}
	wg.Wait()
	failures := map[string]string{}
	for i, res := range results {
		if res.err != nil {
			if r.Context().Err() == nil {
				log.Printf("%s %v: %v", r.URL.Path, jobs[i].Keys, res.err)
			}
			for _, key := range jobs[i].Keys {
				failures[key] = "unavailable"
			}
			continue
		}
		for k, v := range res.values {
			out[k] = v
		}
	}
	if len(failures) > 0 {
		out["errors"] = failures
	}
	return out
}
