package view

import (
	"bytes"
	_ "embed"
	"github.com/hajimehoshi/ebiten/v2"
	"image/png"
	"sync"
)

//go:embed landing-banner.png
var bannerPNG []byte

//go:embed pirate-hat.png
var hatPNG []byte
var chartMarks = sync.OnceValue(func() [2]*ebiten.Image {
	var marks [2]*ebiten.Image
	for i, data := range [][]byte{bannerPNG, hatPNG} {
		im, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		marks[i] = ebiten.NewImageFromImage(im)
	}
	return marks
})

func ChartMark(dst *ebiten.Image, hat bool, x, y, width float64) {
	i := 0
	if hat {
		i = 1
	}
	im := chartMarks()[i]
	var op ebiten.DrawImageOptions
	scale := width / float64(im.Bounds().Dx())
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(im, &op)
}
