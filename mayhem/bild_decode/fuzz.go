// Package bilddecode fuzzes the image decoders bild's imgio.Open relies on
// (png, jpeg, bmp via the stdlib/x-image, webp via nativewebp) and then bild's
// own imgio encoders on whatever was decoded.
package bilddecode

import (
	"bytes"
	"image"
	"image/draw"

	"github.com/HugoSmits86/nativewebp"
	"github.com/anthonynsimon/bild/imgio"
	"github.com/anthonynsimon/bild/transform"
	_ "golang.org/x/image/webp" // registers webp with image.Decode
)

func Fuzz(data []byte) int {
	// image.DecodeConfig is the documented way to read an image's dimensions without decoding it
	// (image package docs). The decoders allocate width*height up front from the header, so a header
	// declaring a huge image is an allocation-size request (DoS by design), not a parser bug; those
	// are rejected so the fuzzer spends its time in the parsers.
	if cfg, _, cerr := image.DecodeConfig(bytes.NewReader(data)); cerr == nil && int64(cfg.Width)*int64(cfg.Height) > 1<<22 {
		return -1
	}
	var img image.Image
	var err error
	if len(data) > 4 && string(data[:4]) == "RIFF" && len(data) > 12 && string(data[8:12]) == "WEBP" {
		img, err = nativewebp.Decode(bytes.NewReader(data))
	} else {
		img, _, err = image.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return -1
	}
	b := img.Bounds()
	if b.Dx()*b.Dy() > 1<<20 {
		return 0 // encoders are only exercised on images small enough to encode quickly
	}
	// Normalize to an RGBA copy the way bild's processing functions would see it.
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, img, b.Min, draw.Src)
	small := transform.Resize(rgba, 1+b.Dx()/2, 1+b.Dy()/2, transform.Linear)
	for _, enc := range []imgio.Encoder{
		imgio.PNGEncoder(), imgio.JPEGEncoder(75), imgio.BMPEncoder(), imgio.WEBPEncoder(nil),
	} {
		var buf bytes.Buffer
		_ = enc(&buf, rgba)
		buf.Reset()
		_ = enc(&buf, small)
	}
	return 1
}
