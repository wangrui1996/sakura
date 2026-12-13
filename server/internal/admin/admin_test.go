package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	p "sakura/server/internal/platform"
)

func TestAdminAccess(t *testing.T) {
	token := strings.Repeat("a", 40)
	for _, tc := range []struct {
		setting, auth, body string
		length              int64
		want                int
	}{
		{"", "", "", 0, 404},
		{token, "", "{}", 2, 401},
		{token, "Bearer user", "{}", 2, 401},
		{token, "Bearer " + token, "{}", 17 << 20, 413},
		{token, "Bearer " + token, `{"unknown":true}`, 16, 400},
		{token, "Bearer " + token, `{} {}`, 5, 400},
	} {
		a := p.API{Mux: http.NewServeMux()}
		if err := Register(a, t.TempDir(), tc.setting); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api/v1/admin/import/questions", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", tc.auth)
		req.ContentLength = tc.length
		w := httptest.NewRecorder()
		a.Mux.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("got %d want %d", w.Code, tc.want)
		}
	}
}
func TestMediaDetection(t *testing.T) {
	for _, tc := range []struct{ head, ext, want string }{
		{"<html>bad</html>", ".jpg", ""},
		{"\x89PNG\r\n\x1a\n", ".png", "image/png"},
		{"WEBVTT\n", ".vtt", "text/vtt"},
		{"ID3\x04", ".mp3", "audio/mpeg"},
		{"\x00\x00\x00\x20ftypM4A \x00", ".m4a", "audio/mp4"},
	} {
		if got := detect([]byte(tc.head), tc.ext); got != tc.want {
			t.Errorf("%s: %s", tc.ext, got)
		}
	}
}
