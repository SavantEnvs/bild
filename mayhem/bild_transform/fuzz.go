// Package bildtransform fuzzes bild's geometric transforms.
package bildtransform

import (
	"image"

	"github.com/anthonynsimon/bild/mayhem/internal/fz"
	"github.com/anthonynsimon/bild/transform"
)

var filters = []transform.ResampleFilter{
	transform.NearestNeighbor, transform.Box, transform.Linear, transform.Gaussian,
	transform.MitchellNetravali, transform.CatmullRom, transform.Lanczos,
}

func Fuzz(data []byte) int {
	r := fz.New(data)
	op := r.Byte()
	img, ok := r.Image(24)
	if !ok {
		return -1
	}
	b := img.Bounds()
	switch op % 10 {
	case 0:
		transform.Resize(img, 1+int(r.Byte())%64, 1+int(r.Byte())%64, filters[int(r.Byte())%len(filters)])
	case 1:
		var o *transform.RotationOptions
		if r.Byte()&1 == 1 {
			o = &transform.RotationOptions{ResizeBounds: r.Byte()&1 == 1, Pivot: &image.Point{r.Int8(), r.Int8()}}
		}
		transform.Rotate(img, r.Float(360), o)
	case 2:
		transform.Crop(img, image.Rect(r.Int8(), r.Int8(), r.Int8(), r.Int8()))
	case 3:
		transform.ShearH(img, r.Float(80))
	case 4:
		transform.ShearV(img, r.Float(80))
	case 5:
		var o *transform.ZoomOptions
		if r.Byte()&1 == 1 {
			o = &transform.ZoomOptions{ResizeBounds: r.Byte()&1 == 1, Pivot: &image.Point{r.Int8() % (b.Dx() + 1), r.Int8() % (b.Dy() + 1)}}
		}
		transform.Zoom(img, r.Float(4), o)
	case 6:
		transform.Translate(img, r.Int8(), r.Int8())
	case 7:
		transform.FlipH(img)
	case 8:
		transform.FlipV(img)
	case 9:
		transform.Resize(transform.FlipH(img), 1+int(r.Byte())%32, 1+int(r.Byte())%32, filters[int(r.Byte())%len(filters)])
	}
	return 0
}
