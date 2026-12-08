package cottage

import (
	"bytes"
	"image"
	"testing"
)

func TestAddAndRemoveFairyLights(t *testing.T) {
	for house := range homes {
		s := State{Scene: Decorate, House: house}
		bounds := image.Rect(0, -32, Width, Height)
		dark, lit := image.NewRGBA(bounds), image.NewRGBA(bounds)
		Paint(dark, s, 1, 0)
		if !s.Act(8) || !s.FairyLights || s.Actions()[8] != "Remove fairy lights" {
			t.Fatal(house, s)
		}
		Paint(lit, s, 1, 0)
		for _, wall := range []image.Rectangle{image.Rect(13, -32, 72, 74), image.Rect(72, -32, 132, 74)} {
			warm := 0
			for y := wall.Min.Y; y < wall.Max.Y; y++ {
				for x := wall.Min.X; x < wall.Max.X; x++ {
					a, b := dark.RGBAAt(x, y), lit.RGBAAt(x, y)
					if int(b.R) > int(a.R)+8 && b.R > b.B {
						warm++
					}
				}
			}
			if warm < 60 {
				t.Fatal("missing warm light", house, wall, warm)
			}
		}
		if !s.Act(8) || s.FairyLights {
			t.Fatal("could not remove", house)
		}
		Paint(lit, s, 1, 0)
		if !bytes.Equal(lit.Pix, dark.Pix) {
			t.Fatal("residual lights", house)
		}
	}
}
