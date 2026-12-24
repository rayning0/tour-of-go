# Exercise: Slices

Implement `Pic`. It should return a slice of length `dy`, each element of which is a slice of `dx` 8-bit unsigned integers. When you run the program, it will display your picture, interpreting the integers as grayscale (well, bluescale) values.

The choice of image is up to you. Interesting functions include `(x+y)/2`, `x*y`, and `x^y`.

(You need to use a loop to allocate each `[]uint8` inside the `[][]uint8`.)

(Use `uint8(intValue)` to convert between types.)

If `import "golang.org/x/tour/pic"` in [task.go](task.go) is highlighted in red, type `go mod tidy` to install the Go package.

```
package main

import "golang.org/x/tour/pic"

func Pic(dx, dy int) [][]uint8 {
	p := make([][]uint8, dy)
	for i := range p {
		p[i] = make([]uint8, dx)
	}

	for y, row := range p {
		for x := range row {
			row[x] = uint8(x * y)
		}
	}

	return p
}

func main() {
	pic.Show(Pic)
}
```



[Program output](test/output.txt) for `row[x] = uint8(x * y)`:

```
IMAGE:iVBORw0KGgoAAAANSUhEUgAAAQAAAAEACAIAAADTED8xAACAAElEQVR42uydBXQUWfb/e2ZHd2Rnx4UR3D0BAgESiBE3Ou5CkODu7q4J0U7Hm7g7IQmEhBDcHUYYn2Fmd3z+53vePfX6FRVg9z+2P5rzTp3PvfU6Xa/qfuveW90Jj6lUv6oM/wz/HtZ/j6lUqkceMQzDeEgHCeDRRw3DMB7G8YhK9evf/...
```

If copy text after "IMAGE" in [Base64 to Image decoder](https://base64.guru/converter/decode/image), we see this image:

![x*y image](x*y.png)

For `row[x] = uint8(x ^ y)` we see:

![x^y image](x^y.png)

For `row[x] = uint8((x + y)/2)` we see:

![(x+y)/2 image](x+y_2.png)
