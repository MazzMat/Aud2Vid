package media

import (
	"fmt"
	"image"
	"image/color"
)

// PPM converte un'immagine opaca nel formato non compresso P6.
func PPM(img image.Image) []byte {
	b := img.Bounds()
	out := []byte(fmt.Sprintf("P6\n%d %d\n255\n", b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			out = append(out, c.R, c.G, c.B)
		}
	}
	return out
}
