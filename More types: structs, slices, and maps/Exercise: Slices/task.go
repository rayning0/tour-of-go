package main

// Type "go mod tidy" to install this Go package:
import "golang.org/x/tour/pic"

// Get image width (dx) and height (dy) in pixels from pic.Show.
func Pic(dx, dy int) [][]uint8 {

	// Build 2D grid ([][]uint8): Create outer slice of length dy (representing rows/Y-axis),
	// where each row is inner slice of length dx (representing columns/X-axis).

	// Step 1: Allocate the outer slice of 'dy' rows.
	// Right now, each p[i] is a nil []uint8 slice (len=0, cap=0).
	p := make([][]uint8, dy)

	// Step 2: Loop through each row and allocate an inner slice of 'dx' columns.
	// Without this loop, indexing row[x] later would panic with index out of range!
	for i := range p {
		p[i] = make([]uint8, dx)
	}

	// Fill each pixel with brightness value (0–255):
	// Each uint8 is a pixel's color intensity (0 = full blue, 255 = full white).
	// Compute each pixel using a math formula on its coordinates (x, y),
	// like (x+y)/2, x*y, or x^y, and cast result to uint8.

	// Step 3: Loop over every row (y) and every column (x) to calculate pixel values.
	for y, row := range p {
		for x := range row {
			// Compute int from coordinates (x, y) and convert to uint8 (0..255)
			row[x] = uint8(x * y)
		}
	}

	// Step 4: Return populated dy-by-dx 2D slice to pic.Show.
	return p
}

func main() {
	// Return 2D slice: pic.Show(Pic) calls your Pic function (passing dx=256, dy=256),
	// encodes your returned 2D grid into a base64 PNG string (IMAGE:...),
	// and Tour of Go site (https://go.dev/tour/moretypes/18) shows it as an image.

	pic.Show(Pic) // pic.Show() executes 2D grid and shows image!
}

// See task.md in this folder for what the 3 images look like
// for 3 math functions "(x+y)/2, x*y, and x^y"
