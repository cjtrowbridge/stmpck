package salvagecorps

import (
	"image"
	"math"
	"strings"
)

// Room dimensions are in bays. Each bay adds eight tiles including its partition.
type roomSpec struct {
	name       string
	x, y, w, h int
	fittings   string
}

const utilities = "Air recycler|Electrical generator|Battery bank|Power distribution board|Cooling system|"
const workshop = "3D printer|Laser cutter|CNC mill|Service drone|Charging dock|"
const bridge = "Bridge navigation console|Control network|Ship AI core"
const medical = "Autodoc"
const engine = "Propulsion engine"
const water = "pump|hose"

var roomPlans = map[int][]roomSpec{
	Shuttle: {
		{"Cabin", 0, 0, 1, 1, "hatch|bench|" + water + "|" + workshop + medical},
		{"Cockpit", 0, -1, 1, 1, bridge + "|" + utilities + engine},
	},
	Stealth: {
		{"Main room", 0, 0, 1, 1, "hatch|bench|" + water + "|" + workshop + medical + "|Cloaking device"},
		{"Bridge", 0, -1, 1, 1, bridge + "|" + utilities + engine},
	},
	Survey: {
		{"Wet lab", 0, 0, 1, 1, "hatch|Sampling station|" + water + "|" + medical},
		{"Observation bridge", 0, -1, 1, 1, bridge + "|Survey mast"},
		{"Workshop", 1, 0, 1, 1, "bench|" + workshop + utilities + engine},
	},
	Hauler: {
		{"Main hold", 0, -1, 1, 2, "hatch|Cargo ramp|Overhead crane|bench|" + workshop + "Storage container"},
		{"Port cargo bay", -1, 0, 1, 1, water + "|" + medical},
		{"Starboard cargo bay", 1, 0, 1, 1, utilities + "Storage container"},
		{"Port nacelle", -1, -1, 1, 1, engine}, {"Starboard nacelle", 1, -1, 1, 1, engine},
		{"Bridge", 0, -2, 1, 1, bridge},
	},
	Tugship: {
		{"Working deck", 0, 0, 1, 1, "hatch|Salvage winch|Tow fitting"},
		{"Machinery room", 0, -1, 1, 1, "bench|" + workshop + utilities + engine + "|" + water + "|" + medical},
		{"Wheelhouse", 0, -2, 1, 1, bridge},
	},
	Corvette: {
		{"Armored bay", 0, 0, 1, 1, "hatch|bench|" + workshop + medical},
		{"Protected passage", 0, -1, 1, 1, "Perimeter defense station"},
		{"Engineering", 1, -1, 1, 1, utilities + engine + "|" + water},
		{"Bridge", 0, -2, 1, 1, bridge},
	},
	Donor: {
		{"Promenade", 0, 0, 1, 1, "hatch|Air recycler"},
		{"Cabins", -1, 0, 1, 1, "Passenger berth"},
		{"Infirmary", -1, -1, 1, 1, medical},
		{"Service spine", 1, 0, 1, 1, workshop + "Lifeboat door"},
		{"Stores", 1, 1, 1, 1, "Storage container"},
		{"Water plant", 1, -1, 1, 1, "cassette|Water recycler|Manifold"},
		{"Engineering", 2, 0, 1, 1, "Electrical generator|Battery bank|Power distribution board|Cooling system|" + engine},
		{"Bridge", 0, -1, 1, 1, bridge},
	},
	Battleship: {
		{"Vehicle deck", 0, 0, 1, 1, "hatch|Cargo ramp|Deck lift"},
		{"Machine shop", -1, 0, 1, 1, "bench|" + workshop + "Overhead crane"},
		{"Medical deck", 1, 0, 1, 1, medical + "|Air recycler|" + water},
		{"Service dock", 1, 1, 1, 1, "hatch|Cargo ramp"},
		{"Engineering", 0, -1, 1, 1, utilities + engine},
		{"Drive room", -1, -1, 1, 1, engine},
		{"Defense station", 1, -1, 1, 1, "Perimeter defense station"},
		{"Protected bridge", 0, -2, 1, 1, bridge},
	},
}

type DeckRoom struct {
	Name   string
	Bounds image.Rectangle
}
type deck struct {
	rooms    []DeckRoom
	floor    map[image.Point]string
	fixtures []Object
}

var decks = func() map[int]deck {
	all := map[int]deck{}
	for slot, specs := range roomPlans {
		d := deck{floor: map[image.Point]string{}}
		for _, s := range specs {
			r := image.Rect(s.x*8-3, s.y*8-3, (s.x+s.w)*8-4, (s.y+s.h)*8-4)
			d.rooms = append(d.rooms, DeckRoom{s.name, r})
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					d.floor[image.Pt(x, y)] = s.name
				}
			}
			// Leave the central aisles free. Stations sit along the four walls.
			var mounts []image.Point
			for x := r.Min.X; x < r.Max.X; x += 2 {
				mounts = append(mounts, image.Pt(x, r.Max.Y-1), image.Pt(x, r.Min.Y))
			}
			for y := r.Min.Y + 2; y < r.Max.Y-1; y += 2 {
				mounts = append(mounts, image.Pt(r.Min.X, y), image.Pt(r.Max.X-1, y))
			}
			mounts = append(mounts, image.Pt(r.Min.X+2, r.Min.Y+2), image.Pt(r.Max.X-3, r.Min.Y+2), image.Pt(r.Min.X+2, r.Max.Y-3), image.Pt(r.Max.X-3, r.Max.Y-3))
			for i, kind := range strings.Split(s.fittings, "|") {
				p := mounts[i]
				d.fixtures = append(d.fixtures, Object{Point: Point{float64(p.X), float64(p.Y)}, Kind: kind})
			}
		}
		for i, a := range d.rooms {
			for _, b := range d.rooms[i+1:] {
				a, b := a.Bounds, b.Bounds
				x0, x1 := max(a.Min.X, b.Min.X), min(a.Max.X, b.Max.X)
				y0, y1 := max(a.Min.Y, b.Min.Y), min(a.Max.Y, b.Max.Y)
				if x0 < x1 && (a.Max.Y+1 == b.Min.Y || b.Max.Y+1 == a.Min.Y) {
					d.floor[image.Pt((x0+x1-1)/2, min(a.Max.Y, b.Max.Y))] = "Doorway"
				}
				if y0 < y1 && (a.Max.X+1 == b.Min.X || b.Max.X+1 == a.Min.X) {
					d.floor[image.Pt(min(a.Max.X, b.Max.X), (y0+y1-1)/2)] = "Doorway"
				}
			}
		}
		all[slot] = d
	}
	return all
}()

func (y *Yard) DeckTile(x, yPos int) string { return decks[y.Interior.Slot].floor[image.Pt(x, yPos)] }
func (y *Yard) RoomAt(p Point) string       { return y.DeckTile(int(math.Round(p.X)), int(math.Round(p.Y))) }
