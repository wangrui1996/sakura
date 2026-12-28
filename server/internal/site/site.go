package site

import (
	"net/http"
	p "sakura/server/internal/platform"
)

func Register(a p.API) {
	a.Admin("GET", "site", func(r p.Request) (any, error) { return read(r) })
	a.Admin("PUT", "contact", save("contact"))
	a.Admin("PUT", "support", save("support"))
	a.Admin("GET", "site/{provider}", func(r p.Request) (any, error) {
		var data []byte
		var mime string
		e := r.DB.QueryRowContext(r.Context(), "select data,mime from site_images where provider=$1", r.PathValue("provider")).Scan(&data, &mime)
		return map[string]any{"mime": mime, "data": data}, e
	})
	a.AdminLimit("PUT", "site/{provider}", 6<<20, func(r p.Request) (any, error) {
		provider := r.PathValue("provider")
		if provider != "wechat" && provider != "alipay" {
			return nil, p.Bad("不支持此渠道")
		}
		var b struct {
			Data   []byte
			Delete bool
		}
		if e := r.Decode(&b); e != nil {
			return nil, e
		}
		if b.Delete {
			_, e := r.DB.ExecContext(r.Context(), "delete from site_images where provider=$1", provider)
			return true, e
		}
		mime := http.DetectContentType(b.Data)
		format := map[string]string{"image/png": "png", "image/jpeg": "jpeg", "image/webp": "webp"}[mime]
		if len(b.Data) > 4<<20 || format == "" || !validImage(b.Data, format) {
			return nil, p.Bad("请上传 4 MB 内的 PNG、JPEG 或 WebP 图片")
		}
		_, e := r.DB.ExecContext(r.Context(), `insert into site_images values($1,$2,$3) on conflict(provider) do update set mime=$2,data=$3`, provider, mime, b.Data)
		return true, e
	})
	a.Route("GET /api/v1/site", false, Public)
	a.Mux.HandleFunc("GET /api/v1/site/support/{provider}", func(w http.ResponseWriter, r *http.Request) {
		var data []byte
		var mime string
		if a.DB.QueryRowContext(r.Context(), `select data,mime from site_images,console_settings where provider=$1 and site->>'Support'='true'`, r.PathValue("provider")).Scan(&data, &mime) != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(data)
	})
}

func Public(r p.Request) (any, error) {
	c, e := read(r)
	if e != nil {
		return nil, e
	}
	out := map[string]any{}
	if c.Contact {
		out["contact_email"] = c.Email
		out["contact_text"] = c.ContactText
	}
	if c.Support {
		urls := map[string]string{}
		for _, k := range c.Images {
			urls[k] = "/api/v1/site/support/" + k
		}
		out["support"] = urls
		out["support_text"] = c.SupportText
	}
	return out, nil
}
