// Package storage confines application files to one directory. Database keys
// are portable names relative to their namespace, never host paths.
package storage

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	Media   = "media"
	Support = "site/support"
	temp    = "temp/uploads"
)

var ErrTooLarge = errors.New("upload exceeds limit")

type Store struct{ root *os.Root }

func New(dir string) (*Store, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("empty STORAGE_ROOT")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0750); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{root}
	for _, folder := range []string{temp, Media, Media + "/audio", Media + "/images", Media + "/subtitles", Support} {
		if err = s.check(folder); err != nil {
			root.Close()
			return nil, fmt.Errorf("STORAGE_ROOT %s: cannot write %s: %w", dir, folder, err)
		}
	}
	return s, nil
}

func (s *Store) Close() error { return s.root.Close() }
func (s *Store) check(folder string) error {
	if err := s.root.MkdirAll(folder, 0750); err != nil {
		return err
	}
	name := path.Join(folder, ".check-"+rand.Text())
	if err := s.root.WriteFile(name, nil, 0600); err != nil {
		return err
	}
	return s.root.Remove(name)
}

func validKey(folder, key string) bool {
	return (folder == Media || folder == Support) && fs.ValidPath(key) && key != "." && !strings.Contains(key, "\\")
}

func (s *Store) Open(folder, key string) (*os.File, error) {
	if !validKey(folder, key) {
		return nil, fs.ErrInvalid
	}
	return s.root.Open(path.Join(folder, key))
}

// Pending files share a filesystem with their destination for atomic rename.
type Pending struct {
	store  *Store
	name   string
	Digest string
	Size   int64
}

func (s *Store) Stage(src io.Reader, limit int64) (*Pending, error) {
	name := path.Join(temp, ".upload-"+rand.Text())
	f, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(src, limit+1))
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil && n > limit {
		err = ErrTooLarge
	}
	if err != nil {
		s.root.Remove(name)
		return nil, err
	}
	return &Pending{s, name, hex.EncodeToString(h.Sum(nil)), n}, nil
}

func (u *Pending) Discard() {
	if u.name != "" {
		u.store.root.Remove(u.name)
	}
}

func (u *Pending) Head(n int64) ([]byte, error) {
	f, err := u.store.root.Open(u.name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, n))
}

func (u *Pending) Commit(folder, key string) error {
	if !validKey(folder, key) {
		return fs.ErrInvalid
	}
	dest := path.Join(folder, key)
	if err := u.store.root.MkdirAll(path.Dir(dest), 0750); err != nil {
		return err
	}
	if err := u.store.root.Rename(u.name, dest); err != nil {
		return err
	}
	u.name = ""
	return nil
}

func (s *Store) PutSupport(data []byte) (string, error) {
	u, err := s.Stage(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	defer u.Discard()
	return u.Digest, u.Commit(Support, u.Digest)
}
