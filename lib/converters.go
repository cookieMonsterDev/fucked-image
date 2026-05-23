package lib

import (
	"image"
	"image/jpeg"
	"image/png"
	"os"
)

func FromPNG(filename string) (Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Image{}, err
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		return Image{}, err
	}

	return fromImage(img), nil
}

func FromJPEG(filename string) (Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Image{}, err
	}
	defer file.Close()

	img, err := jpeg.Decode(file)
	if err != nil {
		return Image{}, err
	}

	return fromImage(img), nil
}

func fromImage(img image.Image) Image {
	bounds := img.Bounds()
	width := int32(bounds.Dx())
	height := int32(bounds.Dy())
	content := make([]Pixel, width*height)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			idx := (y-bounds.Min.Y)*int(width) + (x - bounds.Min.X)
			content[idx] = Pixel{
				Red:   uint8(r >> 8),
				Green: uint8(g >> 8),
				Blue:  uint8(b >> 8),
				Alpha: uint8(a >> 8),
			}
		}
	}

	return Image{
		Width:   width,
		Height:  height,
		Content: content,
	}
}
