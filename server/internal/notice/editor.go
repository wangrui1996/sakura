package notice

import (
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	p "sakura/server/internal/platform"
)

type draft struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Kind     string `json:"kind"`
	LinkURL  string `json:"link_url"`
	LinkText string `json:"link_text"`
	Publish  bool   `json:"publish"`
}

// Store logical Vue routes. The client adds the deployment base path.
func internalURL(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.IsAbs() || u.Host != "" || u.User != nil || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return false
	}
	if strings.ContainsAny(raw, "\\ \t\r\n") || strings.ContainsAny(u.Path, "\\%") || strings.Contains(u.Path, "//") || strings.IndexFunc(u.Path, unicode.IsControl) >= 0 {
		return false
	}
	for _, segment := range strings.Split(u.Path, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func (b *draft) normalize() error {
	b.Title = strings.TrimSpace(b.Title)
	b.Content = strings.TrimSpace(b.Content)
	b.LinkURL = strings.TrimSpace(b.LinkURL)
	b.LinkText = strings.TrimSpace(b.LinkText)
	switch b.Kind {
	case "":
		b.Kind = "info"
	case "info", "update", "important", "maintenance":
	default:
		return p.Bad("请选择有效通知类型")
	}
	if b.Title == "" || utf8.RuneCountInString(b.Title) > 120 || strings.ContainsAny(b.Title, "\r\n") {
		return p.Bad("请输入 1 至 120 字的单行标题")
	}
	if utf8.RuneCountInString(b.Content) > 8000 {
		return p.Bad("正文最多 8000 字")
	}
	if b.LinkURL == "" {
		b.LinkText = ""
		return nil
	}
	if len(b.LinkURL) > 1024 || !internalURL(b.LinkURL) {
		return p.Bad("请填写以 / 开头的站内路径，例如 /papers/past")
	}
	if b.LinkText == "" {
		b.LinkText = "立即查看"
	}
	if utf8.RuneCountInString(b.LinkText) > 16 || strings.ContainsAny(b.LinkText, "\r\n") {
		return p.Bad("链接文字最多 16 字")
	}
	return nil
}

func save(r p.Request) (any, error) {
	var b draft
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := b.normalize(); e != nil {
		return nil, e
	}
	var id int64
	if r.Method == "PUT" {
		var e error
		id, e = r.ID("id")
		if e != nil {
			return nil, e
		}
	}
	return true, write(r, func(tx *sql.Tx) error {
		args := []any{b.Title, b.Content, b.Kind, b.LinkURL, b.LinkText}
		query := `insert into notices(title,content,kind,link_url,link_text) values($1,$2,$3,$4,$5) returning id`
		if id != 0 {
			query = `update notices set title=$1,content=$2,kind=$3,link_url=$4,link_text=$5 where id=$6 and published_at is null returning id`
			args = append(args, id)
		}
		err := tx.QueryRowContext(r.Context(), query, args...).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return p.Conflict("草稿已发布或已删除，请刷新列表")
		}
		if err != nil {
			return err
		}
		if b.Publish {
			return publish(r, tx, id)
		}
		return nil
	})
}
