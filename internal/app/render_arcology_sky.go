package app

import (
	a "ebe-boilerplate/arcology"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

func skyMix(from, to color.RGBA, f float64) color.RGBA {
	mix := func(v, w uint8) uint8 { return uint8(float64(v) + (float64(w)-float64(v))*f + .5) }
	return color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), 255}
}

// Fixed catalog directions, display brightness and B−V color are shared by every frame.
type skyStar struct {
	x, y, z, brightness float64
	tint                color.RGBA
}

var starPoints = func() [len(arcStars)]skyStar {
	var points [len(arcStars)]skyStar
	for i, s := range arcStars {
		ra, dec := s.ra*math.Pi/180, s.dec*math.Pi/180
		sinRA, cosRA := math.Sincos(ra)
		sinDec, cosDec := math.Sincos(dec)
		// Interpolate visual colors from blue-white through solar white to orange.
		tint := rgb(0xfff4e6)
		if s.bv < .6 {
			tint = skyMix(rgb(0xb3cbff), tint, min(1., max(0., (s.bv+.35)/.95)))
		} else {
			tint = skyMix(tint, rgb(0xffac78), min(1., (s.bv-.6)/1.3))
		}
		points[i] = skyStar{cosRA * cosDec, sinRA * cosDec, sinDec, math.Pow(10, -.13*(s.mag+1.44)), tint}
	}
	return points
}()

func drawArcSky(dst *ebiten.Image, s *a.Settlement, x, y, w, h float64, p palette, wire bool, sky a.NightSky) {
	dark := min(1., max(0., -sky.Sun.Height()/.23))
	night := rgb(0x101829)
	day := skyMix(p.panel, rgb(0x6891a5), .55)
	if wire {
		night = p.background
		day = p.panel
	}
	bg := skyMix(day, night, dark)
	if s.Rate() >= 5 {
		// Hold the large sky field at dusk while the small celestial details follow the clock.
		bg = skyMix(day, night, .80)
	}
	rect(dst, x, y, w, h, bg)
	scale := math.Min(w*.38, h*.27)
	cx, cy := x+w*.50, y+h*.15
	project := func(v a.SkyDirection) (float64, float64) { px, py := v.Chart(); return cx + .62*w*px, cy + .39*h*py }
	type spot struct{ x, y, light float64 }
	var spots [len(arcStars)]spot
	if dark > 0 {
		for i, s := range starPoints {
			v := sky.Rotate(s.x, s.y, s.z)
			if v.Height() <= 0 {
				continue
			}
			px, py := project(v)
			spots[i] = spot{px, py, min(1., max(0., dark*(1.1+s.brightness)-.24))}
		}
		for _, edge := range arcConnections {
			a, b := spots[edge[0]], spots[edge[1]]
			fade := min(a.light, b.light) * max(0., (dark-.55)/.45)
			if fade > 0 {
				line(dst, a.x, a.y, b.x, b.y, .7, skyMix(bg, p.ink, .21*fade))
			}
		}
		for i, star := range starPoints {
			pt := spots[i]
			if pt.light <= 0 {
				continue
			}
			tint := star.tint
			if wire {
				tint = p.ink
			}
			ink := skyMix(bg, tint, pt.light*(.32+.68*star.brightness))
			radius := (.48 + 1.55*star.brightness) * min(1., max(.55, w/320))
			vector.FillCircle(dst, float32(pt.x), float32(pt.y), float32(radius), ink, true)
		}
	}
	r := max(2., min(10., scale*.085))
	trackX, trackY := w*.49, h*.54
	horizon := func(v a.SkyDirection) (float64, float64) {
		west, down := v.Horizon()
		return cx + trackX*west, y + h*.55 + trackY*down
	}
	if sky.Sun.Height() > 0 {
		sx, sy := horizon(sky.Sun)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(r), p.b, true)
	}
	if sky.Moon.Height() > 0 && sky.Lit > .001 {
		mx, my := horizon(sky.Moon)
		drawArcMoon(dst, mx, my, r*.85, sky.Lit, math.Atan2(trackY*math.Sin(sky.LimbAngle), trackX*math.Cos(sky.LimbAngle)), p.ink)
	}
}

// Trace the bright limb, then return along the projected terminator.
func drawArcMoon(dst *ebiten.Image, x, y, r, lit, angle float64, ink color.RGBA) {
	sn, cs := math.Sincos(angle)
	var path vector.Path
	for i := 0; i <= 40; i++ {
		t := float64(i)*math.Pi/20 - math.Pi/2
		v, u := math.Sincos(t)
		if i > 20 {
			u *= 2*lit - 1
		}
		px, py := float32(x+r*(u*cs-v*sn)), float32(y+r*(u*sn+v*cs))
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	path.Close()
	vector.FillPath(dst, &path, nil, &vector.DrawPathOptions{ColorScale: colorScale(ink), AntiAlias: true})
}

// Profiles are sampled in viewport space so the horizon stays continuous across pans.
func drawArcHills(dst *ebiten.Image, x, w, y, h, bottom, dx, dy float64, sky a.NightSky, p palette, wire bool, speed int) {
	const samples = 72
	shade := .34 * min(1., max(0., -sky.Sun.Height()/.23))
	if speed >= 5 {
		shade = .24
	}
	layers := [...]struct {
		base, speed float64
		tint        uint32
	}{
		{.43, 0, 0x879bad}, {.51, .13, 0x657f86}, {.58, .29, 0x547969}, {.67, .52, 0x80ad4d},
	}
	for depth, layer := range layers {
		var outline, snow vector.Path
		var cap [samples + 1]float32
		for i := 0; i <= samples; i++ {
			u := float64(i) / samples
			t := u - dx*layer.speed/w
			var relief float64
			switch depth {
			case 0:
				relief = .085*math.Abs(math.Sin(11*t+.4)) + .033*math.Abs(math.Sin(28*t+.8))
			case 1:
				relief = .037*math.Sin(10*t) + .018*math.Cos(23*t)
			case 2:
				relief = .030*math.Cos(9*t+1) + .015*math.Sin(16*t)
			case 3:
				relief = .043*math.Cos(6*t-.5) + .014*math.Sin(10*t)
			}
			top := y + h*(layer.base+relief+.12*layer.speed*math.Tanh(dy/h*4))
			px, py := float32(x+w*u), float32(top)
			if i == 0 {
				outline.MoveTo(px, py)
			} else {
				outline.LineTo(px, py)
			}
			if depth == 0 && sky.SnowSeason {
				if i == 0 {
					snow.MoveTo(px, py)
				} else {
					snow.LineTo(px, py)
				}
				cap[i] = float32(top + h*max(0., .046-relief+.008*math.Sin(57*t)))
			}
		}
		outline.LineTo(float32(x+w), float32(bottom))
		outline.LineTo(float32(x), float32(bottom))
		outline.Close()
		ink := rgb(layer.tint)
		if wire {
			ink = skyMix(p.edge, p.background, .19*float64(depth))
		}
		ink = skyMix(ink, p.background, shade)
		vector.FillPath(dst, &outline, nil, &vector.DrawPathOptions{ColorScale: colorScale(ink)})
		if depth == 0 && sky.SnowSeason {
			for i := samples; i >= 0; i-- {
				snow.LineTo(float32(x+w*float64(i)/samples), cap[i])
			}
			snow.Close()
			vector.FillPath(dst, &snow, nil, &vector.DrawPathOptions{ColorScale: colorScale(skyMix(p.ink, ink, .2+shade))})
		}
	}
}
