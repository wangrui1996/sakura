package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.Stage(strings.NewReader("abc"), 2); err != ErrTooLarge {
		t.Fatal(err)
	}
	u, err := s.Stage(strings.NewReader("abc"), 3)
	if err != nil {
		t.Fatal(err)
	}
	defer u.Discard()
	for _, key := range []string{"../escape", "/absolute", "a/../../b", "a\\b", "."} {
		if err = u.Commit(Media, key); err == nil {
			t.Fatal(key)
		}
		if _, err = s.Open(Media, key); err == nil {
			t.Fatal(key)
		}
	}
	if err = u.Commit(Media, "audio/test"); err != nil {
		t.Fatal(err)
	}
	if data, e := os.ReadFile(filepath.Join(dir, Media, "audio/test")); e != nil || string(data) != "abc" {
		t.Fatal(e)
	}
	if files, e := os.ReadDir(filepath.Join(dir, temp)); e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
}

func TestInvalidRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, Media), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := New(dir); err == nil {
		s.Close()
		t.Fatal("accepted blocked media directory")
	}
}
