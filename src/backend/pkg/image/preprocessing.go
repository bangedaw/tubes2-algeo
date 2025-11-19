package image

import (
	"image"
	"image/color"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

const (
	TargetHeight = 200
	TargetWidth  = 300
)

// ResizeAndGrayscale performs the mandatory preprocessing steps:
// 1. Resize to 200x300 pixels.
// 2. Convert to grayscale using I = 0.2126R + 0.7152G + 0.0722B.
func ResizeAndGrayscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	width := bounds.Max.X
	height := bounds.Max.Y

	dst := image.NewGray(image.Rect(0, 0, TargetWidth, TargetHeight))

	xRatio := float64(width) / float64(TargetWidth)
	yRatio := float64(height) / float64(TargetHeight)

	for y := 0; y < TargetHeight; y++ {
		for x := 0; x < TargetWidth; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)

			c := img.At(srcX, srcY)
			r, g, b, _ := c.RGBA()

			r8 := float64(r >> 8)
			g8 := float64(g >> 8)
			b8 := float64(b >> 8)

			grayVal := 0.2126*r8 + 0.7152*g8 + 0.0722*b8

			dst.SetGray(x, y, color.Gray{Y: uint8(grayVal)})
		}
	}

	return dst
}

// ImageToVector converts a grayscale image into a column vector.
func ImageToVector(img *image.Gray) []float64 {
	width := img.Bounds().Max.X
	height := img.Bounds().Max.Y

	size := width * height
	vec := make([]float64, size)

	idx := 0
	for j := 0; j < width; j++ {
		for i := 0; i < height; i++ {
			pixel := img.GrayAt(j, i)
			vec[idx] = float64(pixel.Y)
			idx++
		}
	}

	return vec
}

// CreateDataMatrix constructs the matrix X where each column is an image vector.
func CreateDataMatrix(images map[string]image.Image) (*matrix.Matrix, []string) {
	if len(images) == 0 {
		return nil, nil
	}

	n := len(images)
	d := TargetHeight * TargetWidth

	X := matrix.New(d, n)
	filenames := make([]string, 0, n)

	colIdx := 0
	for name, img := range images {
		processed := ResizeAndGrayscale(img)
		vec := ImageToVector(processed)
		X.SetCol(colIdx, vec)
		filenames = append(filenames, name)
		colIdx++
	}

	return X, filenames
}
