package robinson

func (c *Camp) Terrain(i int) string {
	s := c.structure(i)
	switch {
	case c.isForestPath(i):
		return "forest-path"
	case c.Rock(i):
		return "boulder"
	case c.hull(i):
		return "wreck"
	case !c.Beach() && !c.Coastal && i == Width+1:
		return "wreck"
	case !c.Beach() && !c.Coastal && i == Wreck:
		return "box"
	case i == c.site(Wreck):
		if c.Beach() && c.Wrack.BrokeAt != 0 {
			return "salvage-crate"
		}
		return "wreck"
	case s.Kind == "wild":
		if s.Yield == 0 {
			return "seed-bed"
		}
		return "wild-food"
	case s.Kind == "bed":
		if s.Seeds > 0 && s.Due == 0 && s.Yield == 0 {
			return "seed-bed"
		}
		if s.Yield > 0 {
			return "fruit"
		}
		if s.Due > 0 {
			return "crop"
		}
		return "bed"
	case s.Kind == "chest":
		return "salvage-crate"
	case s.Kind == "store":
		return "store"
	case s.Kind == "gate":
		if s.Active {
			return "open"
		}
		return "gate"
	case c.fenced(i):
		return "fence"
	case s.Kind == "box":
		if s.Yield > 0 {
			return "snare-sprung"
		}
		return "snare"
	case s.Kind == "pile":
		if s.Due > c.Turn {
			return "compost-working"
		}
		if s.Due > 0 || !c.Beach() {
			return "compost-ready"
		}
		return "pile"
	case s.Kind == "tree":
		if c.Turn >= s.Due {
			return "tree"
		}
		return "sprout"
	case i < c.firstSand():
		return "surf"
	case i >= c.cellCount()-c.Cols():
		return "forest"
	case i == c.Track:
		return "trail"
	}
	return ""
}
