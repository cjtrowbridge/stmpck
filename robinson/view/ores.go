package view

import (
	"bytes"
	"ebe-boilerplate/robinson"
	_ "embed"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/png"
	"sync"
)

//go:embed ores.png
var orePNG []byte
var oreAtlas = sync.OnceValue(func() *ebiten.Image {
	im, err := png.Decode(bytes.NewReader(orePNG))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(im)
})

func Ore(dst *ebiten.Image, item robinson.Item, variant int, x, y, size float64, mono bool) {
	a, b := variant%10*48, int(item-robinson.StoneOre)*48
	im := oreAtlas().SubImage(image.Rect(a, b, a+48, b+48)).(*ebiten.Image)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/48, size/48)
	op.GeoM.Translate(x-size/2, y-size/2)
	op.Filter = ebiten.FilterLinear
	if mono {
		op.ColorM.ChangeHSV(0, 0, 1.35)
	}
	dst.DrawImage(im, &op)
}
