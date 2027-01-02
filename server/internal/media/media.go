package media

import (
	"database/sql"
	_ "embed"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"sakura/server/internal/storage"
)

//go:embed asset.sql
var assetQuery string

// 音频额外校验会员权益，字幕及未公开媒体仍校验作答归属。
func Register(a p.API, root *storage.Store) {
	const route = "GET /api/v1/media/{id}"
	a.Mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			http.NotFound(w, r)
			return
		}
		r, report := p.Measure(r, route)
		w = &timedResponse{ResponseWriter: w, report: report}
		req := p.Request{Request: r, DB: a.DB}
		if err = a.Identify(&req); err != nil {
			status := 500
			var failure p.Failure
			if errors.As(err, &failure) {
				status = failure.Status
			}
			http.Error(w, "session unavailable", status)
			return
		}
		var key, mime string
		err = a.DB.QueryRowContext(r.Context(), assetQuery, id, req.User.ID).Scan(&key, &mime)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "database unavailable", 500)
			return
		}
		if strings.HasPrefix(mime, "audio/") {
			grant, e := permission.For(req)
			if e != nil {
				http.Error(w, "暂时无法读取配置", 500)
				return
			}
			if !grant.CanPlayAudio {
				http.Error(w, "无音频播放权限", 403)
				return
			}
		}
		if !(strings.HasPrefix(mime, "audio/") || mime == "image/png" || mime == "image/jpeg" || mime == "image/webp" || mime == "text/vtt" || mime == "text/plain") {
			http.Error(w, "unsupported media", 415)
			return
		}
		f, err := root.Open(storage.Media, key)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")

		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	})
}

// Record the actual status (including 206 and 416) before streaming the body.
type timedResponse struct {
	http.ResponseWriter
	report func(http.ResponseWriter, int)
}

func (w *timedResponse) WriteHeader(status int) {
	if w.report != nil {
		w.report(w.ResponseWriter, status)
		w.report = nil
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *timedResponse) Write(data []byte) (int, error) {
	if w.report != nil {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}
func (w *timedResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }
