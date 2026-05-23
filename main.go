package main

import (
	"fmt"

	fimg "fimg/lib"
)

func main() {
	fmt.Println("fuck-img")

	img, err := fimg.FromPNG("./assets/some-picture.png")
	if err != nil {
		fmt.Println("Error loading image:", err)
		return
	}

	// fimg.DisplayTestImage(img)

	fimg.Save("./assets/some-picture.fimg", img)
}
