package site

import (
	"bytes"

	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

func validImage(data []byte, expected string) bool {
	const maxPixels = 4096 * 4096
	c, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != expected || c.Height <= 0 || c.Width <= 0 || c.Width > maxPixels/c.Height {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}
