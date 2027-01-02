package dashboard

import (
	"context"
	"sakura/server/internal/learning"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"sakura/server/internal/review"
	"strings"
	"time"
)

func Register(a p.API) {
	a.Route("GET /api/v1/me/dashboard", true, load)
}

const all = "learning,positions,summary,mistakes,history,abilities"

func sections(raw string) (map[string]bool, error) {
	if raw == "" {
		raw = all
	}
	want := map[string]bool{}
	for _, key := range strings.Split(raw, ",") {
		switch key {
		case "learning", "positions", "summary", "mistakes", "history", "abilities":
			want[key] = true
		default:
			return nil, p.Bad("无效的首页模块")
		}
	}
	return want, nil
}
func load(r p.Request) (any, error) {
	want, e := sections(r.URL.Query().Get("sections"))
	if e != nil {
		return nil, e
	}
	out := map[string]any{"level": r.User.Level}
	var jobs []p.Section
	if want["learning"] {
		jobs = append(jobs, p.Field("learning", func(r p.Request) (any, error) { return learning.Statistics(r, r.User.Level, "") }))
	}
	if want["positions"] {
		jobs = append(jobs, p.Field("positions", learning.LatestPositions))
	}
	if want["mistakes"] {
		jobs = append(jobs, p.Field("mistakes", review.MistakeCount))
	}
	// Use one fresh permissions snapshot for the two restricted sections.
	var access permission.Access
	var grantErr error
	if want["history"] || want["abilities"] {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		local := r
		local.Request = r.WithContext(ctx)
		access, grantErr = permission.For(local)
		cancel()
	}
	if want["history"] {
		jobs = append(jobs, p.Section{Keys: []string{"history"}, Load: func(r p.Request) (map[string]any, error) {
			if grantErr != nil {
				return nil, grantErr
			}
			return review.Recent(r, access.HistoryDays)
		}})
	}
	if want["abilities"] && access.CanViewStatistics && grantErr == nil {
		keys := []string{"abilities"}
		if want["summary"] {
			keys = append(keys, "summary")
		}
		jobs = append(jobs, p.Section{Keys: keys, Load: func(r p.Request) (map[string]any, error) {
			data, err := review.Breakdown(r)
			if !want["summary"] {
				delete(data, "summary")
			}
			return data, err
		}})
	} else {
		if want["summary"] {
			jobs = append(jobs, p.Field("summary", func(r p.Request) (any, error) { return review.Summary(r, r.User.Level) }))
		}
		if want["abilities"] {
			jobs = append(jobs, p.Field("abilities", func(p.Request) (any, error) { return nil, grantErr }))
		}
	}
	return p.Collect(r, out, jobs, 3*time.Second), nil
}
