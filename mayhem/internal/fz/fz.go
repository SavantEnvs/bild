// Package fz derives small images and bounded parameters from fuzzer bytes.
package fz

import (
	"image"
	"image/color"
)

// Reader consumes parameter bytes; reads past the end return 0.
type Reader struct {
	data []byte
	pos  int
}

func New(data []byte) *Reader { return &Reader{data: data} }

func (r *Reader) Byte() byte {
	if r.pos >= len(r.data) {
		return 0
	}
	b := r.data[r.pos]
	r.pos++
	return b
}

func (r *Reader) Int8() int { return int(int8(r.Byte())) }

// Float returns a value in [-scale, scale).
func (r *Reader) Float(scale float64) float64 {
	return float64(r.Int8()) / 128.0 * scale
}

// Remaining reports unread bytes.
func (r *Reader) Remaining() int { return len(r.data) - r.pos }

// Image builds a small NRGBA image (1..maxDim per side) whose pixels are the
// remaining bytes, repeated. ok is false when there are no pixel bytes left.
func (r *Reader) Image(maxDim int) (img *image.NRGBA, ok bool) {
	w := 1 + int(r.Byte())%maxDim
	h := 1 + int(r.Byte())%maxDim
	if r.Remaining() == 0 {
		return nil, false
	}
	px := r.data[r.pos:]
	r.pos = len(r.data)
	img = image.NewNRGBA(image.Rect(0, 0, w, h))
	i := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c [4]byte
			for k := range c {
				c[k] = px[i%len(px)]
				i++
			}
			img.SetNRGBA(x, y, color.NRGBA{c[0], c[1], c[2], c[3]})
		}
	}
	return img, true
}
