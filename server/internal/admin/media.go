package admin

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	p "sakura/server/internal/platform"
	"sakura/server/internal/storage"
)

func detect(data []byte, extension string) string {
	if len(data) == 0 {
		return ""
	}
	if subtitle(extension) {
		if !utf8.Valid(data) || bytes.Contains(data, []byte{0}) {
			return ""
		}
		if extension == ".vtt" {
			return "text/vtt"
		}
		return "text/plain"
	}
	typ := http.DetectContentType(data)
	switch typ {
	case "image/png", "image/jpeg", "image/webp", "audio/mpeg", "audio/wave", "audio/ogg":
		return typ
	}
	if len(data) > 12 && string(data[4:8]) == "ftyp" && extension == ".m4a" {
		return "audio/mp4"
	}
	if len(data) > 4 && string(data[:4]) == "fLaC" {
		return "audio/flac"
	}
	if len(data) > 4 && data[0] == 255 && data[1]&0xe0 == 0xe0 {
		if data[1]&6 == 0 {
			return "audio/aac"
		}
		return "audio/mpeg"
	}
	return ""
}

// Stream multipart directly to STORAGE_ROOT, including uploads over 2 MiB.
func upload(r p.Request, store *storage.Store) (any, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, p.Bad("请上传 multipart/form-data 文件")
	}
	var tmp *storage.Pending
	var ext string
	var duration *int
	for {
		part, e := reader.NextPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		if part.FileName() != "" {
			if tmp != nil || part.FormName() != "file" {
				return nil, p.Bad("需要一个 file 文件")
			}
			ext = strings.ToLower(filepath.Ext(part.FileName()))
			limit := int64(64 << 20)
			if subtitle(ext) {
				limit = 4 << 20
			}
			tmp, e = store.Stage(part, limit)
			if errors.Is(e, storage.ErrTooLarge) {
				return nil, p.Failure{Status: 413, Msg: "媒体文件超过限制"}
			}
			if e != nil {
				return nil, e
			}
			defer tmp.Discard()
		} else if part.FormName() == "duration_ms" {
			raw, e := io.ReadAll(io.LimitReader(part, 11))
			if e != nil {
				return nil, e
			}
			n, e := strconv.ParseInt(string(raw), 10, 32)
			if e != nil || len(raw) > 10 || n <= 0 || duration != nil {
				return nil, p.Bad("duration_ms 应为音频时长正整数")
			}
			value := int(n)
			duration = &value
		}
	}
	if tmp == nil {
		return nil, p.Bad("需要一个 file 文件")
	}
	size := int64(512)
	if subtitle(ext) {
		size = tmp.Size
	}
	head, err := tmp.Head(size)
	if err != nil {
		return nil, err
	}
	typ := detect(head, ext)
	if typ == "" {
		return nil, p.Failure{Status: 415, Msg: "不支持的媒体格式"}
	}
	if duration != nil && !strings.HasPrefix(typ, "audio/") {
		return nil, p.Bad("仅音频可指定时长")
	}
	digest := tmp.Digest
	key := mediaKey(typ, digest)
	var id int64
	var actual sql.NullInt64
	err = r.Tx(func(tx *sql.Tx) error {
		ctx := r.Context()
		if _, e := tx.ExecContext(ctx, "select pg_advisory_xact_lock(hashtextextended($1,0))", key); e != nil {
			return e
		}
		var existing string
		e := tx.QueryRowContext(ctx, "select id,mime_type,duration_ms from media_assets where storage_key=$1", key).Scan(&id, &existing, &actual)
		if errors.Is(e, sql.ErrNoRows) {
			e = tx.QueryRowContext(ctx, "insert into media_assets(storage_key,mime_type,duration_ms) values($1,$2,$3) returning id,duration_ms", key, typ, duration).Scan(&id, &actual)
		} else if e == nil && (existing != typ || duration != nil && (!actual.Valid || actual.Int64 != int64(*duration))) {
			return p.Conflict("同一文件已登记其他类型或时长，请核对首次上传参数")
		}
		if e != nil {
			return e
		}
		return tmp.Commit(storage.Media, key)
	})
	if err != nil {
		return nil, err
	}
	out := map[string]any{"asset_id": id, "mime_type": typ, "sha256": digest}
	if actual.Valid {
		out["duration_ms"] = actual.Int64
	}
	return out, nil
}

func subtitle(ext string) bool {
	return ext == ".vtt" || ext == ".srt" || ext == ".ass" || ext == ".lrc"
}
func mediaKey(mime, digest string) string {
	folder := "subtitles"
	if strings.HasPrefix(mime, "audio/") {
		folder = "audio"
	} else if strings.HasPrefix(mime, "image/") {
		folder = "images"
	}
	return folder + "/" + digest[:2] + "/sha256-" + digest
}
