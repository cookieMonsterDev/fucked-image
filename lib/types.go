package lib

var EXTENSION string = ".fimg"

var MAGIC_NUMBER = [4]byte{'F', 'I', 'M', 'G'}

type Pixel struct {
	Red   uint8
	Green uint8
	Blue  uint8
	Alpha uint8
}

type Image struct {
	Width   int32
	Height  int32
	Content []Pixel
}
