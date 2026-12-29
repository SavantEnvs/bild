// Package bildeffect fuzzes bild's effect, blur, convolution and segment packages.
package bildeffect

import (
	"github.com/anthonynsimon/bild/blur"
	"github.com/anthonynsimon/bild/convolution"
	"github.com/anthonynsimon/bild/effect"
	"github.com/anthonynsimon/bild/mayhem/internal/fz"
	"github.com/anthonynsimon/bild/segment"
)

func Fuzz(data []byte) int {
	r := fz.New(data)
	op := r.Byte()
	img, ok := r.Image(24)
	if !ok {
		return -1
	}
	radius := float64(r.Byte()) / 16 // 0..16
	switch op % 17 {
	case 0:
		blur.Box(img, radius)
	case 1:
		blur.Gaussian(img, radius)
	case 2:
		effect.EdgeDetection(img, radius)
	case 3:
		effect.Emboss(img)
	case 4:
		effect.Sharpen(img)
	case 5:
		effect.UnsharpMask(img, radius, r.Float(8))
	case 6:
		effect.Sobel(img)
	case 7:
		effect.Median(img, radius)
	case 8:
		effect.Dilate(img, radius)
	case 9:
		effect.Erode(img, radius)
	case 10:
		effect.Invert(img)
	case 11:
		effect.Grayscale(img)
	case 12:
		effect.GrayscaleWithWeights(img, r.Float(2), r.Float(2), r.Float(2))
	case 13:
		effect.Sepia(img)
	case 14:
		segment.Threshold(img, r.Byte())
	case 15, 16:
		kw, kh := 1+int(r.Byte())%5, 1+int(r.Byte())%5
		k := convolution.NewKernel(kw, kh)
		for i := range k.Matrix {
			k.Matrix[i] = r.Float(4)
		}
		var m convolution.Matrix = k
		if op%17 == 16 {
			m = k.Normalized()
		}
		convolution.Convolve(img, m, &convolution.Options{Bias: r.Float(1), Wrap: r.Byte()&1 == 1, KeepAlpha: r.Byte()&1 == 1})
	}
	return 0
}
