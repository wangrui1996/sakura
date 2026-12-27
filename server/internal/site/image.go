package site

import (
	"bytes"
	"crypto/sha256"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sync"
)

type asset struct {
	file, ext, format string
	mu                sync.Mutex
	hash              [32]byte
	valid             bool
}

func (a *asset) read(root *os.Root) []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	data := readFile(root, a.file, 4<<20)
	if len(data) == 0 {
		return nil
	}
	hash := sha256.Sum256(data)
	if hash != a.hash {
		a.hash = hash
		a.valid = validImage(data, a.format)
	}
	if !a.valid {
		return nil
	}
	return data
}

func validImage(data []byte, expected string) bool {
	const maxPixels = 4096 * 4096
	c, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != expected || c.Height <= 0 || c.Width <= 0 || c.Width > maxPixels/c.Height {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}
