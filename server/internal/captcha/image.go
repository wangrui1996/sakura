// Package captcha renders local single-use numeric challenges without system fonts.
package captcha

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
)

var glyphs = [10][7]byte{
	{14, 17, 19, 21, 25, 17, 14}, {4, 12, 4, 4, 4, 4, 14}, {14, 17, 1, 2, 4, 8, 31}, {30, 1, 1, 14, 1, 1, 30}, {2, 6, 10, 18, 31, 2, 2},
	{31, 16, 16, 30, 1, 17, 14}, {6, 8, 16, 30, 17, 17, 14}, {31, 1, 2, 4, 8, 8, 8}, {14, 17, 17, 14, 17, 17, 14}, {14, 17, 17, 15, 1, 2, 12},
}

// Only decorative noise uses math/rand. The caller supplies cryptographically random digits.
func Image(code string) string {
	img := image.NewRGBA(image.Rect(0, 0, 144, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 144; x++ {
			img.SetRGBA(x, y, color.RGBA{231, 244, 242, 255})
		}
	}
	for i, d := range code {
		ox, oy := 9+i*34+rand.IntN(4), 8+rand.IntN(6)
		tilt := rand.Float64()*.4 - .2
		ink := color.RGBA{24, uint8(55 + rand.IntN(45)), 92, 255}
		for y := 0; y < 28; y++ {
			for x := 0; x < 20; x++ {
				if glyphs[d-'0'][y/4]&(16>>(x/4)) != 0 {
					img.SetRGBA(ox+x+int(float64(y-14)*tilt), oy+y, ink)
				}
			}
		}
	}
	for range 3 {
		phase := rand.Float64() * 6
		for x := 0; x < 144; x++ {
			img.SetRGBA(x, 24+int(14*math.Sin(phase+float64(x)/21)), color.RGBA{91, 155, 146, 255})
		}
	}
	for range 220 {
		img.SetRGBA(rand.IntN(144), rand.IntN(48), color.RGBA{110, 162, 162, 255})
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
