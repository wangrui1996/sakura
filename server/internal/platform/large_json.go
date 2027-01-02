package platform

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// LargeJSON opts a read endpoint into compression without changing its JSON schema.
// Only successful, pre-encoded results qualify. Authentication, errors and media
// stay on their normal response paths.
type largeJSON json.RawMessage

func LargeJSON(h Handler) Handler {
	return func(r Request) (any, error) {
		result, err := h(r)
		if data, ok := result.(json.RawMessage); ok && err == nil {
			return largeJSON(data), nil
		}
		return result, err
	}
}

func acceptsGzip(header string) bool {
	wildcard := false
	for _, part := range strings.Split(header, ",") {
		token, param, hasParam := strings.Cut(part, ";")
		token = strings.TrimSpace(token)
		enabled := true
		if hasParam {
			key, value, ok := strings.Cut(param, "=")
			q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			enabled = ok && strings.EqualFold(strings.TrimSpace(key), "q") && err == nil && q > 0 && q <= 1
		}
		if strings.EqualFold(token, "gzip") {
			return enabled
		}
		if token == "*" {
			wildcard = enabled
		}
	}
	return wildcard
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, out any) {
	var dst io.Writer = w
	if data, ok := out.(largeJSON); ok {
		out = json.RawMessage(data)
		w.Header().Add("Vary", "Accept-Encoding")
		if len(data) >= 2048 && w.Header().Get("Content-Encoding") == "" && acceptsGzip(strings.Join(r.Header.Values("Accept-Encoding"), ",")) {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Del("Content-Length")
			z, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
			defer z.Close()
			dst = z
		}
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(dst).Encode(out)
}
