package cottage

import (
	"image"
	"testing"
)

func TestCameraCropMatchesFullPainting(t *testing.T) {
	for _, scene := range []int{Home, ForestWalk, Visit, Dress} {
		s := State{Scene: scene, Reading: 280, Bookshelf: true}
		full := image.NewRGBA(image.Rect(-144, -128, 288, 256))
		Paint(full, s, 1, 48)
		for _, bounds := range []image.Rectangle{image.Rect(-32, -32, 160, 160), image.Rect(64, 32, 128, 96)} {
			crop := image.NewRGBA(bounds)
			Paint(crop, s, 1, 48)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if full.RGBAAt(x, y) != crop.RGBAAt(x, y) {
						t.Fatalf("scene %d differs at %d,%d", scene, x, y)
					}
				}
			}
		}
	}
}
