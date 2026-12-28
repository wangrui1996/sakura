package notice

import (
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, s := range []string{"/", "/papers/past", "/learning/grammar?level=N2#unit", "/training/specialized?skill=reading"} {
		if !internalURL(s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"https://example.org", "//example.org", "javascript:void(0)", "/\\host", "/%2fhost", "/%255chost", "/a/../b", "/a\nb", "/a%00b"} {
		if internalURL(s) {
			t.Error(s)
		}
	}
}
func TestNoticeFields(t *testing.T) {
	b := draft{Title: "  仅标题  ", LinkText: "清除"}
	if e := b.normalize(); e != nil || b.Title != "仅标题" || b.Kind != "info" || b.LinkText != "" {
		t.Fatal(b, e)
	}
	for _, bad := range []draft{{Title: "  "}, {Title: "x", Kind: "other"}, {Title: strings.Repeat("字", 121)}, {Title: "x", Content: strings.Repeat("字", 8001)}} {
		if bad.normalize() == nil {
			t.Error("invalid draft accepted")
		}
	}
}
