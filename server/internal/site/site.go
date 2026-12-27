// Package site exposes the public contact address and optional support images.
package site

import (
	"net/http"
	"os"
	p "sakura/server/internal/platform"
	"strings"
)

const base = "/api/v1/site"

type config struct {
	Contact string            `json:"contact_email"`
	Support map[string]string `json:"support"`
}

func Register(a p.API, dir string) {
	dir = strings.TrimSpace(dir)
	var cache settingsCache
	load := func() (*os.Root, settings) {
		if dir == "" {
			return nil, settings{}
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			return nil, settings{}
		}
		return root, cache.load(root)
	}
	a.Route("GET "+base, false, func(r p.Request) (any, error) {
		root, s := load()
		out := config{Contact: s.email, Support: make(map[string]string)}
		if root != nil {
			defer root.Close()
			for name, img := range s.images {
				if img.read(root) != nil {
					out.Support[name] = base + "/support/" + name
				}
			}
		}
		return out, nil
	})
	a.Mux.HandleFunc("GET "+base+"/support/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		name := r.PathValue("name")
		root, s := load()
		if root != nil {
			defer root.Close()
		}
		img := s.images[name]
		if img == nil {
			http.NotFound(w, r)
			return
		}
		data := img.read(root)
		if data == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/"+img.format)
		w.Header().Set("Content-Disposition", `inline; filename="`+name+img.ext+`"`)
		_, _ = w.Write(data)
	})
}
