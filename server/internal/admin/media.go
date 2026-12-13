package admin

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	p "sakura/server/internal/platform"
)

func detect(data []byte, extension string) string {
	if len(data) == 0 {
		return ""
	}
	if extension == ".srt" || extension == ".vtt" || extension == ".lrc" || extension == ".ass" {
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
func upload(r p.Request, root string) (any, error) {
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			return nil, err
		}
		return nil, p.Bad("请上传 multipart/form-data 文件")
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File["file"]
	if len(files) != 1 || len(r.MultipartForm.File) != 1 {
		return nil, p.Bad("需要一个 file 文件")
	}
	if files[0].Size > 64<<20 {
		return nil, p.Failure{Status: 413, Msg: "文件超过 64 MiB"}
	}
	f, err := files[0].Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// 字幕校验完整 UTF-8，其余媒体仅检查文件头。
	ext := strings.ToLower(filepath.Ext(files[0].Filename))
	size := int64(512)
	if ext == ".vtt" || ext == ".srt" || ext == ".lrc" || ext == ".ass" {
		if files[0].Size > 4<<20 {
			return nil, p.Bad("字幕超过 4 MiB")
		}
		size = files[0].Size
	}
	head, err := io.ReadAll(io.LimitReader(f, size))
	if err != nil {
		return nil, err
	}
	typ := detect(head, ext)
	if typ == "" {
		return nil, p.Failure{Status: 415, Msg: "不支持的媒体格式"}
	}
	var duration *int
	if v := r.MultipartForm.Value["duration_ms"]; len(v) > 0 {
		n, e := strconv.Atoi(v[0])
		if e != nil || n < 1 || n > 2147483647 || !strings.HasPrefix(typ, "audio/") {
			return nil, p.Bad("duration_ms 应为音频时长正整数")
		}
		duration = &n
	}
	if err = os.MkdirAll(root, 0750); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(root, ".upload-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, hash), io.MultiReader(bytes.NewReader(head), f))
	closeErr := tmp.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	key := "sha256-" + digest
	dest := filepath.Join(root, key)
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
		return os.Rename(tmp.Name(), dest)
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
