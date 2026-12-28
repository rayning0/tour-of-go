package main

// Define your own Image type and implement required methods to satisfy Image interface

// https://pkg.go.dev/image#Image
// type Image interface {
//     ColorModel() color.Model  // color.Model is an interface
//     Bounds() Rectangle        // image.Rectangle is a concrete struct
//     At(x, y int) color.Color  // color.Color is an interface
// }

// Output is same 3 images as "Exercise: Slices"
// https://go.dev/tour/moretypes/18

import (
	"image"
	"image/color"

	"golang.org/x/tour/pic"
)

// Image represents a procedurally generated image of size Width x Height.
// Instead of storing a 2D slice of pixels in memory, it implements the 3
// methods of the image.Image interface to compute pixels on the fly.
type Image struct {
	Height, Width int
}

// ColorModel returns the color model used by this image (standard 8-bit RGBA).
// color.RGBAModel satisfies the color.Model interface.
func (m Image) ColorModel() color.Model {
	return color.RGBAModel
}

// Bounds returns the dimensions of the image as a concrete image.Rectangle
// spanning from (0, 0) to (Width, Height).
func (m Image) Bounds() image.Rectangle {
	return image.Rect(0, 0, m.Height, m.Width)
}

// At() computes and returns the color of a single pixel at coordinate (x, y).
// color.RGBA is a concrete struct {R, G, B, A uint8} that automatically
// satisfies the color.Color interface because it implements RGBA().
func (m Image) At(x, y int) color.Color {
	c := uint8(x * y)
	return color.RGBA{c, c, 255, 255}
}

func main() {
	// Instantiate an Image struct value (256x256).
	m := Image{256, 256}

	// pic.ShowImage expects an image.Image interface.
	// Because Image defines ColorModel(), Bounds(), and At() with value receivers,
	// both 'm' and '&m' satisfy image.Image. ShowImage loops over Bounds() and
	// calls At(x, y) for every pixel to render the PNG output.
	pic.ShowImage(m)
}
