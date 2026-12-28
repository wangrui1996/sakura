package media

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

// 音频额外校验会员权益，字幕及未公开媒体仍校验作答归属。
func Register(a p.API, root string) {
	a.Mux.HandleFunc("GET /api/v1/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			http.NotFound(w, r)
			return
		}
		req := p.Request{Request: r, DB: a.DB}
		if err = a.Identify(&req); err != nil {
			http.Error(w, "session unavailable", 500)
			return
		}
		var key, mime string
		err = a.DB.QueryRowContext(r.Context(), `select ma.storage_key,ma.mime_type from media_assets ma
 where ma.id=$1 and exists(select 1 from material_media mm join questions q on q.material_id=mm.material_id
 where mm.asset_id=ma.id and q.status='published' and mm.role<>'subtitle')
 and not exists(select 1 from material_media mm where mm.asset_id=ma.id and mm.role='subtitle')`, id).Scan(&key, &mime)
		if errors.Is(err, sql.ErrNoRows) && req.User.ID > 0 {
			err = a.DB.QueryRowContext(r.Context(), `select ma.storage_key,ma.mime_type from media_assets ma join material_media mm on mm.asset_id=ma.id
 join questions q on q.material_id=mm.material_id join attempt_items ai on ai.question_id=q.id join attempts a on a.id=ai.attempt_id
 left join paper_items pi on pi.id=ai.paper_item_id left join paper_groups g on g.id=pi.group_id
 left join attempt_sections sec on sec.attempt_id=a.id and sec.paper_section_id=g.section_id
 where ma.id=$1 and a.user_id=$2 and (sec.id is null or (sec.started_at is not null and sec.submitted_at is null) or a.status='submitted') and (mm.role<>'subtitle' or ai.result is not null) limit 1`, id, req.User.ID).Scan(&key, &mime)
		}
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
			if !grant.Audio {
				http.Error(w, "无音频播放权限", 403)
				return
			}
		}
		base, err := filepath.EvalSymlinks(root)
		if err != nil || !filepath.IsLocal(key) {
			http.NotFound(w, r)
			return
		}
		file, err := filepath.EvalSymlinks(filepath.Join(base, key))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		rel, err := filepath.Rel(base, file)
		if err != nil || !filepath.IsLocal(rel) {
			http.NotFound(w, r)
			return
		}
		if !(strings.HasPrefix(mime, "audio/") || mime == "image/png" || mime == "image/jpeg" || mime == "image/webp" || mime == "text/vtt" || mime == "text/plain") {
			http.Error(w, "unsupported media", 415)
			return
		}
		f, err := os.Open(file)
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
