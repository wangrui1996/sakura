package media

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

// 已发布题目的非字幕媒体公开访问；字幕及非公开媒体仍按原个人作答权限校验。
func Register(a p.API, root string) {
	a.Mux.HandleFunc("GET /api/v1/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			http.NotFound(w, r)
			return
		}
		var key, mime string
		err = a.DB.QueryRowContext(r.Context(), `select ma.storage_key,ma.mime_type from media_assets ma
 where ma.id=$1 and exists(select 1 from material_media mm join questions q on q.material_id=mm.material_id
 where mm.asset_id=ma.id and q.status='published' and mm.role<>'subtitle')
 and not exists(select 1 from material_media mm where mm.asset_id=ma.id and mm.role='subtitle')`, id).Scan(&key, &mime)
		if errors.Is(err, sql.ErrNoRows) && p.TokenHash(r) != nil {
			err = a.DB.QueryRowContext(r.Context(), `select ma.storage_key,ma.mime_type from media_assets ma join material_media mm on mm.asset_id=ma.id
 join questions q on q.material_id=mm.material_id join attempt_items ai on ai.question_id=q.id join attempts a on a.id=ai.attempt_id
 left join paper_items pi on pi.id=ai.paper_item_id left join paper_groups g on g.id=pi.group_id
 left join attempt_sections sec on sec.attempt_id=a.id and sec.paper_section_id=g.section_id
 join user_sessions s on s.user_id=a.user_id where ma.id=$1 and s.token_hash=$2 and s.expires_at>now() and (sec.id is null or (sec.started_at is not null and sec.submitted_at is null) or a.status='submitted') and (mm.role<>'subtitle' or ai.result is not null) limit 1`, id, p.TokenHash(r)).Scan(&key, &mime)
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "database unavailable", 500)
			return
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
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	})
}
