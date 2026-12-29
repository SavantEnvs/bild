// Package bildadjust fuzzes bild's adjust, blend, channel, histogram, noise and paint packages.
package bildadjust

import (
	"image"
	"image/color"

	"github.com/anthonynsimon/bild/adjust"
	"github.com/anthonynsimon/bild/blend"
	"github.com/anthonynsimon/bild/channel"
	"github.com/anthonynsimon/bild/histogram"
	"github.com/anthonynsimon/bild/mayhem/internal/fz"
	"github.com/anthonynsimon/bild/noise"
	"github.com/anthonynsimon/bild/paint"
	"github.com/anthonynsimon/bild/transform"
)

var blends = []func(bg, fg image.Image) *image.RGBA{
	blend.Normal, blend.Add, blend.Multiply, blend.Overlay, blend.SoftLight, blend.Screen,
	blend.Difference, blend.Divide, blend.ColorBurn, blend.Exclusion, blend.ColorDodge,
	blend.LinearBurn, blend.LinearLight, blend.Subtract, blend.Darken, blend.Lighten,
}

func Fuzz(data []byte) int {
	r := fz.New(data)
	op := r.Byte()
	img, ok := r.Image(24)
	if !ok {
		return -1
	}
	switch op % 16 {
	case 0:
		adjust.Brightness(img, r.Float(2))
	case 1:
		adjust.Gamma(img, r.Float(4))
	case 2:
		adjust.Contrast(img, r.Float(2))
	case 3:
		adjust.Hue(img, r.Int8()*3)
	case 4:
		adjust.Saturation(img, r.Float(2))
	case 5:
		blends[int(r.Byte())%len(blends)](img, flipped(img))
	case 6:
		blend.Opacity(img, flipped(img), r.Float(2)*50)
	case 7:
		channel.ExtractMultiple(img, channel.Channel(r.Byte()%4), channel.Channel(r.Byte()%4))
	case 8:
		channel.Extract(img, channel.Channel(r.Byte()%4))
	case 9:
		h := histogram.NewRGBAHistogram(img)
		h.Cumulative().Image()
		h.Image()
	case 10:
		noise.GeneratePerlin(1+int(r.Byte())%48, 1+int(r.Byte())%48, r.Float(2))
	case 11:
		fns := []noise.Fn{noise.Uniform, noise.Binary, noise.Gaussian}
		noise.Generate(1+int(r.Byte())%48, 1+int(r.Byte())%48,
			&noise.Options{NoiseFn: fns[int(r.Byte())%3], Monochrome: r.Byte()&1 == 1})
	case 12, 13, 14, 15:
		sp := image.Pt(r.Int8()%32, r.Int8()%32)
		paint.FloodFill(img, sp, color.RGBA{r.Byte(), r.Byte(), r.Byte(), r.Byte()}, r.Byte())
	}
	return 0
}

func flipped(img *image.NRGBA) *image.RGBA { return transform.FlipH(img) }
