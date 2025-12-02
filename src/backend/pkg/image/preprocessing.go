package image

import (
	"image"
	"image/color"
	"math"

	"github.com/IRK-23/algeo2-boelangoesonk/pkg/matrix"
)

const (
	TargetHeight = 200
	TargetWidth  = 300
)

func ResizeAndGrayscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	srcW, srcH := bounds.Max.X, bounds.Max.Y

	dst := image.NewGray(image.Rect(0, 0, TargetWidth, TargetHeight))

	xRatio := float64(srcW) / float64(TargetWidth)
	yRatio := float64(srcH) / float64(TargetHeight)

	for y := 0; y < TargetHeight; y++ {
		for x := 0; x < TargetWidth; x++ {
			startX := int(math.Floor(float64(x) * xRatio))
			endX := int(math.Ceil(float64(x+1) * xRatio))
			startY := int(math.Floor(float64(y) * yRatio))
			endY := int(math.Ceil(float64(y+1) * yRatio))

			if endX > srcW {
				endX = srcW
			}
			if endY > srcH {
				endY = srcH
			}

			var sumR, sumG, sumB, count float64

			for sy := startY; sy < endY; sy++ {
				for sx := startX; sx < endX; sx++ {
					c := img.At(sx, sy)
					r, g, b, _ := c.RGBA()
					// Go RGBA is 16-bit, shift to 8-bit
					sumR += float64(r >> 8)
					sumG += float64(g >> 8)
					sumB += float64(b >> 8)
					count++
				}
			}

			if count == 0 {
				count = 1
			}

			avgR := sumR / count
			avgG := sumG / count
			avgB := sumB / count

			grayVal := 0.2126*avgR + 0.7152*avgG + 0.0722*avgB

			dst.SetGray(x, y, color.Gray{Y: uint8(grayVal)})
		}
	}

	dst = applyGaussianBlur(dst)

	dst = applyHistogramEqualization(dst)

	return dst
}

func applyGaussianBlur(img *image.Gray) *image.Gray {
	bounds := img.Bounds()
	w, h := bounds.Max.X, bounds.Max.Y
	output := image.NewGray(bounds)

	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			sum := 0.0
			sum += float64(img.GrayAt(x-1, y-1).Y) * 1.0
			sum += float64(img.GrayAt(x, y-1).Y) * 2.0
			sum += float64(img.GrayAt(x+1, y-1).Y) * 1.0
			sum += float64(img.GrayAt(x-1, y).Y) * 2.0
			sum += float64(img.GrayAt(x, y).Y) * 4.0 // Pusat
			sum += float64(img.GrayAt(x+1, y).Y) * 2.0
			sum += float64(img.GrayAt(x-1, y+1).Y) * 1.0
			sum += float64(img.GrayAt(x, y+1).Y) * 2.0
			sum += float64(img.GrayAt(x+1, y+1).Y) * 1.0

			val := math.Round(sum / 16.0)
			output.SetGray(x, y, color.Gray{Y: uint8(val)})
		}
	}

	for x := 0; x < w; x++ {
		output.SetGray(x, 0, img.GrayAt(x, 0))
		output.SetGray(x, h-1, img.GrayAt(x, h-1))
	}
	for y := 0; y < h; y++ {
		output.SetGray(0, y, img.GrayAt(0, y))
		output.SetGray(w-1, y, img.GrayAt(w-1, y))
	}

	return output
}

func applyHistogramEqualization(img *image.Gray) *image.Gray {
	bounds := img.Bounds()
	w, h := bounds.Max.X, bounds.Max.Y
	area := float64(w * h)

	// 1. Hitung Histogram
	histogram := make([]int, 256)
	for i := 0; i < len(img.Pix); i++ {
		histogram[img.Pix[i]]++
	}

	// 2. Hitung CDF
	cdf := make([]int, 256)
	cdf[0] = histogram[0]
	for i := 1; i < 256; i++ {
		cdf[i] = cdf[i-1] + histogram[i]
	}

	// Cari CDF Min (nilai non-zero pertama)
	cdfMin := 0
	for i := 0; i < 256; i++ {
		if cdf[i] > 0 {
			cdfMin = cdf[i]
			break
		}
	}

	// 3. Buat Lookup Table (LUT)
	lut := make([]uint8, 256)
	denom := area - 1
	if denom < 1 {
		denom = 1
	}

	for i := 0; i < 256; i++ {
		val := math.Round(float64(cdf[i]-cdfMin) / denom * 255.0)
		if val < 0 {
			val = 0
		}
		if val > 255 {
			val = 255
		}
		lut[i] = uint8(val)
	}

	// 4. Terapkan LUT ke gambar
	output := image.NewGray(bounds)
	for i := 0; i < len(img.Pix); i++ {
		output.Pix[i] = lut[img.Pix[i]]
	}
	return output
}

func ImageToVector(img *image.Gray) []float64 {
	width := img.Bounds().Max.X
	height := img.Bounds().Max.Y
	size := width * height
	vec := make([]float64, size)

	idx := 0
	for j := 0; j < width; j++ { // Kolom
		for i := 0; i < height; i++ { // Baris
			pixel := img.GrayAt(j, i)
			vec[idx] = float64(pixel.Y)
			idx++
		}
	}
	return vec
}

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
