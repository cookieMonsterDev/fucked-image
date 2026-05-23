package lib

import (
	"encoding/binary"
	"fmt"
	"os"
)

func Save(filename string, image Image) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write the magic number
	if _, err := file.Write(MAGIC_NUMBER[:]); err != nil {
		return err
	}

	// Write the width and height as 4-byte integers
	if err := binary.Write(file, binary.LittleEndian, image.Width); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, image.Height); err != nil {
		return err
	}

	// Write the pixel data
	if err := binary.Write(file, binary.LittleEndian, image.Content); err != nil {
		return err
	}

	return nil
}

func Load(filename string) (Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Image{}, err
	}
	defer file.Close()

	// Read and validate the magic number
	var magic [4]byte
	if _, err := file.Read(magic[:]); err != nil {
		return Image{}, err
	}
	if magic != MAGIC_NUMBER {
		return Image{}, fmt.Errorf("invalid file format")
	}

	// Read the width and height
	var width, height int32
	if err := binary.Read(file, binary.LittleEndian, &width); err != nil {
		return Image{}, err
	}
	if err := binary.Read(file, binary.LittleEndian, &height); err != nil {
		return Image{}, err
	}

	// Read the pixel data
	pixelCount := int(width * height)
	content := make([]Pixel, pixelCount)
	if err := binary.Read(file, binary.LittleEndian, content); err != nil {
		return Image{}, err
	}

	return Image{
		Width:   width,
		Height:  height,
		Content: content,
	}, nil
}
