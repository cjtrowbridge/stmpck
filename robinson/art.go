package robinson

// Eight-pixel shore tiles. Dots are transparent. Each tile has a distinct silhouette.
var Art = map[string][8]string{
	"surf":   {"........", "........", "..aa....", ".a..aaaa", "........", "....aa..", "aaaa..aa", "........"},
	"forest": {"...g....", "..ggg...", "...g..g.", ".gggg.g.", "..gg.ggg", ".gggg.g.", "...w.ggg", "...w..w."},
	"wreck":  {"...w....", "...wii..", "...wi...", "wwwwwww.", ".wwwww..", "..ww...w", "....ww..", "........"},
	"person": {"..iiii..", "...ii...", "..abbb..", ".aabba..", "...bb...", "..w..w..", "..w..ww.", "........"},
	"crab":   {"r......r", "rr....rr", ".r.ii.r.", "..rrrr..", ".rrrrrr.", "r.rrrr.r", ".r....r.", "r......r"},
	"rat":    {"........", "...ii...", "..wwwi..", "..wwwwi.", "w.wwwww.", "ww.ww...", "..i..i..", "........"},
	"box":    {"........", ".wwwwww.", ".w.i..w.", ".w..i.w.", ".w.i..w.", ".w..i.w.", ".wwwwww.", "........"},
	"fence":  {"........", ".w..w.w.", ".w..w.w.", "wwwwwwww", ".w..w.w.", "wwwwwwww", ".w..w.w.", "........"},
	"gate":   {"........", ".wwwwww.", ".ww..ww.", ".w.ww.w.", ".w.ww.w.", ".ww..ww.", ".wwwwww.", "........"},
	"open":   {"........", ".w....w.", ".w....w.", ".w....w.", ".w....w.", "........", "........", "........"},
	"bed":    {"........", "........", ".wwwwww.", "..wwww..", ".wwwwww.", "..wwww..", "........", "........"},
	"crop":   {"........", "..g..g..", ".gg.gg..", "..g..g..", ".wwwwww.", "..wwww..", "........", "........"},
	"fruit":  {"........", ".rr..rr.", ".rrggrr.", "..g..g..", ".wwwwww.", "..wwww..", "........", "........"},
	"store":  {"...ww...", "..wwww..", ".wwwwww.", "wwwwwwww", ".w.ii.w.", ".w.ii.w.", ".wwwwww.", "........"},
	"pile":   {"........", "..i..i..", "...ii...", "...ww...", "..wwww..", ".wwggww.", "wwwwwwww", "........"},
	"tree":   {"...gg...", "..gggg..", ".gggggg.", "gggggggg", "..gggg..", "...ww...", "...ww...", "..wwww.."},
	"sprout": {"........", "........", ".gg..gg.", "..gggg..", "...gg...", "...w....", "..www...", "........"},
	"trail":  {"........", "..w.....", "...w....", ".....w..", "....w...", "..w.....", "........", "........"},
}

func (c *Camp) Terrain(i int) string {
	switch {
	case c.hull(i):
		return "wreck"
	case !c.Beach() && !c.Coastal && i == Width+1:
		return "wreck"
	case !c.Beach() && !c.Coastal && i == Wreck:
		return "box"
	case i == c.site(Wreck):
		return "wreck"
	case i == c.site(Bed):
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
