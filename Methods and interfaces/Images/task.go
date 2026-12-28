package main

import (
	"fmt"
	"image"
)

func main() {
	m := image.NewRGBA(image.Rect(0, 0, 100, 100))
	fmt.Println(m.Bounds())
	fmt.Println(m.At(0, 0).RGBA())
}

// Output:
// (0,0)-(100,100)
// 0 0 0 0

This lesson is a real-world showcase of how Go composes small interfaces together (image.Image returning color.Model and color.Color interfaces) to decouple data storage from rendering. [1] (https://go.dev/tour/methods/24)

In the earlier Pic exercise, you had to allocate an entire [][]uint8 grid of pixels upfront in memory. By defining image.Image as an interface instead of a concrete pixel array, Go lets anything act as an image—whether it's a PNG loaded from disk or a mathematical formula computing pixels on the fly. [1] (https://go.dev/tour/methods/25), [2] (https://go.dev/tour/methods/24)

4 Core Go Lessons to Take Away

1. Interfaces Can Return Other Interfaces (Nested Abstraction)
Look at the image.Image definition:

type Image interface {
    ColorModel() color.Model  // color.Model is an interface
    Bounds() Rectangle        // image.Rectangle is a concrete struct
    At(x, y int) color.Color  // color.Color is an interface
}

	• Why this matters: Image doesn't force you to use a specific color format (RGBA, Grayscale, CMYK). At(x, y) just promises to return some type that satisfies color.Color (which only requires a .RGBA() method), while Bounds() returns a concrete image.Rectangle struct because dimensions don't need polymorphism.

2. Behavior Over Data Storage (Lazy / Procedural Computation)
	• A concrete struct like image.NewRGBA(...) allocates an underlying byte slice in memory to store every pixel.
	• Because image.Image is an interface, your own struct doesn't need to store a single pixel in memory. It can compute At(x, y) dynamically whenever a renderer (like pic.ShowImage or image/png.Encode) asks for pixel (x, y).
3. Concrete Types Implement Interfaces Automatically
	• Notice in the example code that m := image.NewRGBA(...) returns a concrete *image.RGBA pointer, and m.At(0, 0) returns a concrete color.RGBA struct wrapped inside the color.Color interface.
	• Neither color.RGBA nor color.RGBAModel declares implements ...—they simply have the right methods.
4. Package-Qualified Naming in Go
	• Inside package image, the method signature says Bounds() Rectangle.
	• When you implement it in package main in the next exercise (Lesson 25), you must prefix types from other packages with their package name: image.Rectangle, color.Model, and color.Color. [2] (https://go.dev/tour/methods/25)

Interview Tip: If an interviewer asks "How does Go's standard library design clean interfaces?", io.Reader and image.Image are the two canonical examples: keep interfaces tiny (1–3 methods), describe behavior rather than data layout, and return other small interfaces when formats can vary.

Would you like to jump straight into Lesson 25 (Exercise: Images) with hints, or explore how color.Color and color.RGBA work under the hood? (https://go.dev/tour/methods/25)
