package lib

import (
	"fmt"
)

func CreateTestImage(width, height int32) Image {

	content := []Pixel{}

	for i := 0; i < int(height); i++ {
		for j := 0; j < int(width); j++ {

			idx := i*int(width) + j

			var r, g, b uint8

			switch idx % 3 {
			case 0: // 1st pixel: Pure Red
				r = 255
				g = 0
				b = 0
			case 1: // 2nd pixel: Pure Green
				r = 0
				g = 255
				b = 0
			case 2: // 3rd pixel: Pure Blue
				r = 0
				g = 0
				b = 255
			}

			content = append(content, Pixel{
				Red:   r,
				Green: g,
				Blue:  b,
				Alpha: 100,
			})
		}
	}

	return Image{
		Width:   width,
		Height:  height,
		Content: content,
	}
}

func DisplayTestImage(image Image) {

	for i := 0; i < int(image.Height); i++ {
		startIdx := i * int(image.Width)
		endIndx := startIdx + int(image.Width)

		rowSlice := image.Content[startIdx:endIndx]

		// Print the opening bracket for the row
		fmt.Print("[")

		for j, pixel := range rowSlice {
			var colorChar string

			if pixel.Red == 255 {
				colorChar = "R"
			} else if pixel.Green == 255 {
				colorChar = "G"
			} else if pixel.Blue == 255 {
				colorChar = "B"
			} else {
				colorChar = "?"
			}

			fmt.Print(colorChar)

			if j < len(rowSlice)-1 {
				fmt.Print(", ")
			}
		}

		fmt.Println("]")
	}
}
