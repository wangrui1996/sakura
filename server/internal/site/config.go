package site

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net/mail"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

type settings struct {
	email  string
	images map[string]*asset
}

// Each published snapshot is immutable except for per-image validation caches.
type settingsCache struct {
	mu      sync.Mutex
	raw     []byte
	current settings
}

func (c *settingsCache) load(root *os.Root) settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw := readFile(root, "config.json", 64<<10)
	if !bytes.Equal(c.raw, raw) {
		c.raw = raw
		c.current = parse(raw)
	}
	return c.current
}

func parse(raw []byte) settings {
	var doc struct {
		Contact struct {
			Email string `json:"email"`
		} `json:"contact"`
		Support []struct {
			Type  string `json:"type"`
			Image string `json:"image"`
		} `json:"support"`
	}
	if raw == nil {
		return settings{}
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		log.Printf("site: invalid config.json: %v", err)
		return settings{}
	}
	s := settings{images: make(map[string]*asset)}
	if v := strings.TrimSpace(doc.Contact.Email); v != "" {
		if a, err := mail.ParseAddress(v); err == nil && a.Address == v && !strings.ContainsAny(v, "\r\n\t ") {
			s.email = v
		} else {
			log.Print("site: invalid contact.email")
		}
	}
	for _, item := range doc.Support {
		if item.Type != "wechat" && item.Type != "alipay" {
			continue
		}
		ext := strings.ToLower(path.Ext(item.Image))
		format := map[string]string{".png": "png", ".jpg": "jpeg", ".jpeg": "jpeg", ".webp": "webp"}[ext]
		if format != "" && s.images[item.Type] == nil {
			s.images[item.Type] = &asset{file: item.Image, ext: ext, format: format}
		}
	}
	return s
}

// Reject links and non-regular files. Root also confines opens during renames.
func readFile(root *os.Root, name string, limit int64) []byte {
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") {
		return nil
	}
	local, err := filepath.Localize(name)
	if err != nil {
		return nil
	}
	for part := local; part != "."; part = filepath.Dir(part) {
		info, err := root.Lstat(part)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if part == local && (!info.Mode().IsRegular() || info.Size() > limit) {
			return nil
		}
	}
	f, err := root.Open(local)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) != info.Size() {
		return nil
	}
	return data
}
