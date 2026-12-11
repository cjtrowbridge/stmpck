package robinson

func (c *Camp) Terrain(i int) string {
	switch {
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
	case i == c.site(Bed):
		if c.Wave.SeedDrop > 0 && c.CropDue == 0 && c.Ripe == 0 {
			return "seed-bed"
		}
		if c.Ripe > 0 {
			return "fruit"
		}
		if c.CropDue > 0 {
			return "crop"
		}
		return "bed"
	case i == c.site(Store):
		return "store"
	case i == c.site(Gate):
		if c.Open {
			return "open"
		}
		return "gate"
	case c.fenced(i):
		return "fence"
	case i == c.Box:
		return "box"
	case i == c.Pile:
		return "pile"
	case i == c.Tree:
		if c.Turn >= c.TreeDue {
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
