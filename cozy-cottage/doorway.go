package cottage

import "image"

// The same timeline runs backwards on the way home. Positive remaining ticks
// mean leaving, negative ticks mean returning. Zero is the ordinary forest.
const doorWalkTicks = 140
const reachDoor = 80
const openDoor = 111

func (s State) doorProgress() int { return doorWalkTicks - abs(s.Doorway) }
func (s State) doorOpening() int {
	if s.Doorway == 0 {
		return 0
	}
	return max(0, min(100, (s.doorProgress()-reachDoor)*100/(openDoor-reachDoor)))
}

func (s State) doorThreshold() image.Point {
	for _, o := range homes[s.House].openings {
		if !o.door {
			continue
		}
		if o.face == 0 {
			return image.Pt(13+59*o.center/100, 74-30*o.center/100)
		}
		return image.Pt(72+60*o.center/100, 44+30*o.center/100)
	}
	panic("cottage has no door")
}

func (s State) walkToDoor(from image.Point) (image.Point, int) {
	step := s.doorProgress()
	threshold := s.doorThreshold()
	dx := 4
	if threshold.X > 72 {
		dx = -4
	}
	landing := threshold.Add(image.Pt(dx, 6))
	to := landing
	n, total := min(step, reachDoor), reachDoor
	if step >= openDoor {
		from, to = landing, threshold
		n, total = min(step-openDoor, 20), 20
	}
	at := from.Add(to.Sub(from).Mul(n).Div(total))
	face := 0
	if (to.X < from.X) != (s.Doorway < 0) {
		face = 3
	}
	return at, face
}
