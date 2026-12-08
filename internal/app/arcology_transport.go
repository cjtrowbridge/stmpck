package app

import (
	a "ebe-boilerplate/arcology"
	"image"
	"slices"
)

// Return the module used to price and build one new landing.
func (g *Game) extensionChoice(i, stair int, down bool) (a.Room, int) {
	s := &g.games.Arcology
	if i < 0 || i >= len(s.Rooms) {
		return a.Empty, -1
	}
	row, col := i/a.Cols, i%a.Cols
	if down {
		if (stair != 0 || s.Rooms[i] == a.Stairwell) && s.CanLowerStair(col, row, stair != 0) {
			return a.Stairwell, i + a.Cols
		}
		if stair == 0 && s.BuiltStop(col, row) && !s.BuiltStop(col, row+1) {
			kind := a.Lift
			if s.FreightOnly(col) {
				kind = a.FreightShaft
			}
			if slices.Contains(s.Options(i+a.Cols), kind) {
				return kind, i + a.Cols
			}
		}
		return a.Empty, -1
	}
	if stair != 0 {
		side := stair - westStair
		if arcStairTopRow(s, col) == row && s.CanRaiseFoundingStair(side, row) {
			return a.Stairwell, i
		}
		return a.Empty, -1
	}
	r, target := a.Empty, i
	if s.MachineryAt(col, row) {
		r = a.Lift
		if s.FreightOnly(col) {
			r = a.FreightShaft
		}
	} else if row > 0 && s.Rooms[i] == a.Stairwell && s.Rooms[i-a.Cols] != a.Stairwell {
		r = a.Stairwell
		target -= a.Cols
	}
	if r != a.Empty && slices.Contains(s.Options(target), r) {
		return r, target
	}
	return a.Empty, -1
}
func (g *Game) extendTransport(i, stair int, down bool) {
	s := &g.games.Arcology
	r, target := g.extensionChoice(i, stair, down)
	if r == a.Empty {
		return
	}
	var ok bool
	if r == a.Stairwell && down {
		ok = s.LowerStair(i%a.Cols, i/a.Cols, stair != 0)
	} else if stair != 0 {
		ok = s.RaiseFoundingStair(stair-westStair, i/a.Cols)
	} else {
		ok = s.Build(target, r)
	}
	if ok {
		g.arcMenu = false
		g.arcInspect.title = ""
		g.saveGames()
	}
}

// Hit testing and drawing share the same arrow bounds.
func (g *Game) extensionArrow(mx, my, gx, gy, gw, gh float64) (image.Rectangle, int, int, bool) {
	s := &g.games.Arcology
	u, v := (mx-gx)/gw, (my-gy)/gh
	i := arcTarget(s, u, v)
	stair := 0
	row := int((v - arcTop) * a.Rows / arcHeight)
	if row < 0 || row >= s.Floors() {
		return image.Rectangle{}, 0, 0, false
	}
	var left float64
	if i == westStair || i == eastStair {
		stair = i
		col := s.StairWest
		left = arcBayLeft(s, col) - arcBay
		if stair == eastStair {
			col = s.StairEast
			left = arcBayLeft(s, col) + arcBay
		}
		i = row*a.Cols + col
	} else if i >= 0 && i < len(s.Rooms) {
		left = arcBayLeft(s, i%a.Cols)
	} else {
		return image.Rectangle{}, 0, 0, false
	}
	// A one-landing stairwell can have a choice at both ends.
	down := v >= arcTop+(float64(row)+.5)*arcHeight/a.Rows
	if r, _ := g.extensionChoice(i, stair, down); r == a.Empty {
		down = !down
		if r, _ := g.extensionChoice(i, stair, down); r == a.Empty {
			return image.Rectangle{}, 0, 0, false
		}
	}
	size := int(min(28., gw*arcBay*.65))
	right := int(gx + (left+arcBay)*gw)
	top := int(gy + (arcTop+float64(row)*arcHeight/a.Rows)*gh)
	if down {
		// Leave the floor-number toggle on the left accessible.
		size = min(size, int(gw*arcBay*.45))
		top = int(gy+(arcTop+float64(row+1)*arcHeight/a.Rows)*gh) - size
	}
	return image.Rect(right-size, top, right, top+size), i, stair, down
}
