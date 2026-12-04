package salvagecorps

import (
	"image"
	"math"
	"strings"
)

const engine = "Propulsion engine"
const medical = "Autodoc"

// A letter locates the top-left tile of a machine. Width and height describe
// both its illustrated footprint and its obstruction. Ramps and lifts are flush.
type fitting struct {
	kind, art string
	w, h      int
	passable  bool
}

var fittings = map[byte]fitting{
	'E': {engine, "engine", 2, 4, false}, 'W': {"pump", "pump", 2, 1, false},
	'A': {"Air recycler", "blower", 1, 1, false}, 'G': {"Electrical generator", "dynamo", 2, 2, false},
	'B': {"Battery bank", "cells", 2, 1, false}, 'P': {"Power distribution board", "breaker", 1, 1, false},
	'K': {"Cooling system", "radiator", 1, 2, false}, 'N': {"Bridge navigation console", "helm", 2, 1, false},
	'n': {"Control network", "switchboard", 1, 1, false}, 'I': {"Ship AI core", "core", 2, 3, false},
	'D': {"Service drone", "drone", 1, 1, true}, 'd': {"Charging dock", "dock", 1, 1, true}, 'M': {medical, "autodoc", 1, 2, false},
	'p': {"3D printer", "printer", 1, 1, false}, 'l': {"Laser cutter", "laser", 2, 1, false}, 'm': {"CNC mill", "mill", 2, 1, false},
	'b': {"bench", "bench", 2, 1, false}, 'C': {"Cloaking device", "cloak", 1, 2, false}, 'S': {"Sampling station", "sampler", 2, 1, false},
	's': {"Survey mast", "instrument", 1, 1, false}, 'r': {"Cargo ramp", "ramp", 3, 1, true}, 'c': {"Overhead crane", "crane", 2, 1, false},
	'o': {"Storage container", "bin", 2, 1, false}, 'w': {"Salvage winch", "winch", 2, 2, false},
	'F': {"Perimeter defense station", "lookout", 1, 2, false}, 'u': {"Passenger berth", "berth", 1, 2, false},
	'L': {"Lifeboat door", "hatch", 1, 1, true}, 'v': {"Deck lift", "lift", 2, 2, true},
	'a': {"Water recycler", "pump", 2, 1, false}, 'R': {"Recon scanner", "recon-scan", 2, 1, false},
}

type space struct {
	name string
	x, y int
	plan string
}
type hullPlan struct {
	rooms          []space
	doors, hatches []image.Point
}

// North is the bow. Underscores cut away the hull, ^ marks glazing, | the
// cargo rail and : the protected passage or lift landing. Dots are deck tiles.
const driveBay = `.......
.......
.......
.......
..G....
.......
..E....
.......
.......
.......`
const reconBridge = `__^^^__
_.N..._
n....I.
.......
R......`
const cockpit = `__^^^__
_.N..._
n....I.
.......
.......`
const shop = `b..p.l.
.......
m....Dd
.......
.......`
const plant = `...B..P
.......
A.....K
.......
.......
.......
W.....M
.......`
const sickbay = `M....
.....
.....
W....
A....`

var roomPlans = map[int]hullPlan{
	Shuttle: {[]space{
		{"Cabin", -4, -3, `M.W.....A
.........
b......p.
...G.....
l.....m..
...E.....
K.....D.d
.........
......B.P`}, {"Cockpit", -3, -9, cockpit},
	}, []image.Point{{0, -4}}, []image.Point{{-5, 2}}},
	Stealth: {[]space{
		{"Main room", -5, -3, `M.W....P.A.
...........
C....D..b..
....G......
........p.d
B...E...l..
...........
.K.........
........m..`}, {"Bridge", -3, -9, reconBridge},
	}, []image.Point{{0, -4}}, []image.Point{{-6, 1}}},
	Survey: {[]space{
		{"Wet lab", -3, -3, `S......
.......
.......
.......
.......`}, {"Observation bridge", -3, -9, `__^^^__
_.N..._
s....I.
n......
.......`}, {"Workshop", 5, -3, shop}, {"Life support", 5, 3, plant}, {"Drive room", -3, 3, driveBay},
	}, []image.Point{{0, -4}, {4, -2}, {7, 2}, {0, 2}}, []image.Point{{-4, -2}, {-4, 10}}},
	Hauler: {[]space{
		{"Main hold", -3, -8, `c..|...
...|...
...|...
...|...
...|...
...|...
...|...
...|...
...|...
...|...
...|...
...|...
..r....`}, {"Bridge", -3, -14, cockpit},
		{"Port cargo bay", -11, -8, `o....o.
.......
.......
.......
.......`}, {"Workshop", -11, -14, shop}, {"Life support", 5, -14, sickbay}, {"Starboard cargo bay", 5, -8, `o....o.
.......
.......
.......
.......`},
		{"Port nacelle", -11, -2, `...K...
G......
.......
E......
.......
.......
.......`}, {"Starboard nacelle", 5, -2, `B.....P
.....G.
.......
.....E.
.......
.......
.......`},
	}, []image.Point{{-8, -9}, {7, -9}, {0, -9}, {-4, -7}, {4, -7}, {-4, 1}, {4, 1}}, []image.Point{{0, 5}}},
	Tugship: {[]space{
		{"Working deck", -3, 0, `^^...^^
.......
.......
.......
.w.....
.......`}, {"Machinery room", -4, 7, `........P
.........
.........
B..G.....
K........
...E.....
.........
.........
B........`}, {"Workshop", -12, 7, shop}, {"Life support", 6, 7, sickbay}, {"Wheelhouse", -3, -6, `__^^^__
_.N..._
n....I.
.......
^^...^^`},
	}, []image.Point{{0, -1}, {0, 6}, {-5, 8}, {5, 9}}, []image.Point{{-4, 3}, {-5, 13}}},
	Corvette: {[]space{
		{"Armored bay", -3, -3, `.......
.......
.......
.......
....r..`}, {"Protected passage", -1, -10, `.:.
.:.
.:.
.:.
.:.
.:.`}, {"Bridge", -3, -16, cockpit}, {"Workshop", 5, 3, shop}, {"Lookout", 3, -10, `..^..
....F
.....
.....`}, {"Life support", -11, -5, plant}, {"Drive room", -3, 3, driveBay},
	}, []image.Point{{0, -4}, {0, -11}, {2, -8}, {-4, 0}, {0, 2}, {4, 6}}, []image.Point{{4, 0}, {4, 10}}},
	Donor: {[]space{
		{"Promenade", -2, -7, `..:..
..:..
..:..
..:..
..:..
..:..
..:..
..:..
..:..
..:..
..:..`}, {"Bridge", -3, -13, cockpit}, {"Cabins", -8, -7, `u...u
.....
.....
u...u
.....`}, {"Infirmary", -8, -1, passengerWard},
		{"Service spine", 4, -7, `..L
...
...
...
...
...
...
...
...
...
...`}, {"Life support", 8, -7, `a...M
.....
....A`}, {"Workshop", 8, -3, shop}, {"Engineering", 8, 3, passengerPlant}, {"Drive room", -3, 5, driveBay},
	}, []image.Point{{0, -8}, {-3, -5}, {-3, 1}, {3, -6}, {3, 2}, {7, -6}, {7, -2}, {10, 2}, {0, 4}}, []image.Point{{-3, -2}, {-4, 12}}},
	Battleship: {[]space{
		{"Vehicle deck", -3, 0, `..:....
..v....
.......
..:....
..r....`}, {"Armored passage", -2, -9, `..:..
..:..
..:..
..:..
..:..
..:..
..:..
..:..`}, {"Protected bridge", -3, -15, cockpit},
		{"Workshop", -11, 0, shop}, {"Life support", 5, 0, sickbay},
		{"Engineering", -11, 6, `K...B......
...........
...........
G..........
...........
E.....P....
...........
...........
...........`}, {"Aft drive room", 1, 9, `______.G.
.........
.......E.
.........
.........
.........`}, {"Defense station", 4, -9, `..^^.
....F
.....
..v..
.....`}, {"Service dock", 5, 6, `..v..
.....
.r...`},
	}, []image.Point{{0, -1}, {0, -10}, {-4, 3}, {4, 2}, {-2, 5}, {0, 12}, {3, -6}, {7, 5}}, []image.Point{{-12, 1}, {10, 8}}},
}

const passengerWard = `u....
.....
.....
.....
.....`
const passengerPlant = `...B..P
.......
......K
.......
.......
.......
.......
.......`

type DeckRoom struct {
	Name   string
	Bounds image.Rectangle
}
type deck struct {
	broadsides [2]Point
	ladder     Point
	ladderDir  image.Point
	outlets    []Point
	core       Object
	routes     [2]droneRoute
	inventory  []InstalledMachine
	rooms      []DeckRoom
	floor      map[image.Point]string
	accents    map[image.Point]byte
	views      map[image.Point]image.Point
	windows    map[image.Point]int // clockwise quarter turns from the bow
	solid      map[image.Point]bool
	fixtures   []Object
	entry      Point
	bounds     image.Rectangle
}

func tile(p Point) image.Point { return image.Pt(int(math.Round(p.X)), int(math.Round(p.Y))) }

var equipment = func() map[string]fitting {
	m := map[string]fitting{magazine: {magazine, "magazine", 1, 1, true}, "Roof ladder": {"Roof ladder", "ladder", 1, 1, true}, "hatch": {"hatch", "airlock", 1, 1, true}}
	for _, f := range fittings {
		m[f.kind] = f
	}
	return m
}()

func (o Object) Footprint() (float64, float64) {
	f := equipment[o.Kind]
	if o.Turn%2 != 0 {
		return float64(f.h), float64(f.w)
	}
	return float64(f.w), float64(f.h)
}
func (s Site) ladderArt(base string) string {
	switch d := decks[s.Slot].ladderDir; {
	case d.X > 0:
		return base + "-east"
	case d.X < 0:
		return base + "-west"
	case d.Y > 0:
		return base + "-south"
	}
	return base
}
func (o Object) DeckArt() string {
	if o.Kind == "Roof ladder" {
		return o.Site.ladderArt("ladder")
	}
	return equipment[o.Kind].art
}
func (o Object) Distance(p Point) float64 {
	w, h := o.Footprint()
	return math.Hypot(max(0, math.Abs(p.X-o.Point.X)-w/2), max(0, math.Abs(p.Y-o.Point.Y)-h/2))
}

var decks = func() map[int]deck {
	all := map[int]deck{}
	for slot, plan := range roomPlans {
		d := deck{floor: map[image.Point]string{}, accents: map[image.Point]byte{}, solid: map[image.Point]bool{}}
		for _, room := range plan.rooms {
			lines := strings.Split(room.plan, "\n")
			r := image.Rect(room.x, room.y, room.x+len(lines[0]), room.y+len(lines))
			d.rooms = append(d.rooms, DeckRoom{room.name, r})
			d.bounds = d.bounds.Union(r)
			for j, line := range lines {
				for i := 0; i < len(line); i++ {
					ch := line[i]
					if ch == '_' {
						continue
					}
					at := image.Pt(room.x+i, room.y+j)
					d.floor[at] = room.name
					f, ok := fittings[ch]
					if !ok {
						if ch != '.' {
							d.accents[at] = ch
						}
						continue
					}
					center := Point{float64(at.X) + float64(f.w-1)/2, float64(at.Y) + float64(f.h-1)/2}
					d.fixtures = append(d.fixtures, Object{Point: center, Kind: f.kind})
					if !f.passable {
						for dy := 0; dy < f.h; dy++ {
							for dx := 0; dx < f.w; dx++ {
								d.solid[at.Add(image.Pt(dx, dy))] = true
							}
						}
					}
				}
			}
		}
		for _, p := range plan.doors {
			d.floor[p] = "Doorway"
		}
		for _, p := range plan.hatches {
			d.floor[p] = "Airlock"
			d.fixtures = append(d.fixtures, Object{Kind: "hatch", Point: Point{float64(p.X), float64(p.Y)}})
			d.bounds = d.bounds.Union(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))})
		}
		d.alignFittings()
		entry := plan.hatches[0]
		for _, step := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := entry.Add(step)
			if d.floor[q] != "" && !d.solid[q] {
				d.entry = Point{float64(q.X), float64(q.Y)}
				break
			}
		}
		// Use a clear service tile near the entrance. Leave the boarding tile free.
		best := math.Inf(1)
		for z := d.bounds.Min.Y; z < d.bounds.Max.Y; z++ {
			for x := d.bounds.Min.X; x < d.bounds.Max.X; x++ {
				at := image.Pt(x, z)
				q := point(at)
				if d.floor[at] != d.floor[tile(d.entry)] || d.solid[at] || q == d.entry {
					continue
				}
				occupied := false
				for _, o := range d.fixtures {
					if o.Distance(q) == 0 {
						occupied = true
						break
					}
				}
				if occupied || d.accents[at] == '^' {
					continue
				}
				for _, v := range steps {
					approach := at.Sub(v)
					if d.floor[at.Add(v)] != "" || d.floor[approach] != d.floor[at] || d.solid[approach] {
						continue
					}
					if dist(q, d.entry) < best {
						d.ladderDir = v
						best = dist(q, d.entry)
						d.ladder = q
					}
				}
			}
		}
		d.fixtures = append(d.fixtures, Object{Kind: "Roof ladder", Point: d.ladder})
		for _, o := range d.fixtures {
			if o.Kind == engine {
				d.outlets = append(d.outlets, Point{o.Point.X, o.Point.Y + 2.5})
			}
			if o.Kind == "Ship AI core" {
				d.core = o
			}
			room := d.floor[tile(o.Point)]
			if o.Kind == "hatch" {
				room = "Hull entrance"
			}
			d.inventory = append(d.inventory, InstalledMachine{o.MachineName(), room})
		}
		d.placeWindows()
		d.placeBroadsides()
		for i := range d.routes {
			d.routes[i] = buildRoute(d, slot, i)
		}
		all[slot] = d
	}
	return all
}()

func (y *Yard) DeckRooms() []DeckRoom       { return decks[y.Interior.Slot].rooms }
func (y *Yard) DeckBounds() image.Rectangle { return decks[y.Interior.Slot].bounds }
func (y *Yard) DeckTile(x, z int) string    { return decks[y.Interior.Slot].floor[image.Pt(x, z)] }
func (y *Yard) DeckAccent(x, z int) byte    { return decks[y.Interior.Slot].accents[image.Pt(x, z)] }
func (y *Yard) RoomAt(p Point) string       { return decks[y.Interior.Slot].floor[tile(p)] }
func (y *Yard) canStand(p Point) bool {
	d := decks[y.Interior.Slot]
	for _, dx := range [...]float64{-.19, .19} {
		for _, dy := range [...]float64{-.19, .19} {
			t := tile(Point{p.X + dx, p.Y + dy})
			if d.floor[t] == "" || d.solid[t] {
				return false
			}
		}
	}
	return true
}

// A hatch can also be operated from its adjoining room.
func (y *Yard) InReachableRoom(o Object) bool {
	if o.Kind == "hatch" {
		return dist(o.Point, y.Cabin) <= 1.5
	}
	return y.RoomAt(y.Cabin) == y.RoomAt(o.Point)
}
func (y *Yard) UpgradeDeck() {
	if y.DeckVersion >= 6 {
		return
	}
	if y.Interior != nil && y.Interior.Boardable() && !math.IsNaN(y.Cabin.X) && !math.IsNaN(y.Cabin.Y) && math.Abs(y.Cabin.X) < 64 && math.Abs(y.Cabin.Y) < 64 && !y.canStand(y.Cabin) {
		y.Cabin = decks[y.Interior.Slot].entry
	}
	if y.DeckVersion < 4 {
		x, z := math.Round(y.Player.X/12), math.Round(y.Player.Y/10)
		y.Player = Point{y.Player.X + x*(sectorSize-12), y.Player.Y + z*(sectorSize-10)}
		if y.Interior != nil && y.Interior.Boardable() {
			y.Player = y.Interior.Object(y.Seed).Point
		} else if s, ok := y.hullAt(y.Player); ok {
			y.Player = s.Object(y.Seed).Point
		}
		for i := range y.Dogs {
			e := &y.Dogs[i]
			if e.Site.Slot != Dog {
				continue
			}
			old := e.Site.Object(y.Seed).Point
			e.At = y.groundPoint(plus(e.At, minus(y.groundPoint(old), old)))
		}
	}
	if y.DeckVersion == 4 {
		x, z := int(math.Round((y.Player.X-7)/40)), int(math.Round((y.Player.Y+2)/40))
		s := Site{X: x, Y: z}
		if y.Roof != nil {
			s = *y.Roof
		}
		old := Point{float64(s.X)*40 + 7, float64(s.Y)*40 - 2}
		y.Player = plus(s.Origin(), minus(y.Player, old))
		if y.Interior != nil && y.Interior.Boardable() {
			y.Player = y.Interior.Object(y.Seed).Point
		}
		if y.Interior == nil && y.Roof == nil {
			if s, ok := y.hullAt(y.Player); ok {
				y.Player = s.Object(y.Seed).Point
			}
		}
	}
	for i := range y.Dogs {
		e := &y.Dogs[i]
		if e.Site.Slot == Dog && dist(e.At, y.patrol(e.Site)) >= 21 {
			e.At = y.patrol(e.Site)
		}
	}
	y.DeckVersion = 6
}

// InstalledMachine records a floor fixture and the room where it can be inspected.
type InstalledMachine struct{ Name, Room string }

// Inventory reports a stock hull. Yard.Inventory also includes retrofits.
func (s Site) Inventory() []InstalledMachine { return (&Yard{}).Inventory(s) }

const magazine = "Projectile magazine"

func (s Site) magazineObject() Object {
	at := decks[s.Slot].broadsides[0]
	at.X++
	return Object{Kind: magazine, Site: s, Point: at}
}
func (y *Yard) Inventory(s Site) []InstalledMachine {
	rows := decks[s.Slot].inventory
	if !y.HasMount(s, false) {
		return rows
	}
	o := s.magazineObject()
	return append(rows[:len(rows):len(rows)], InstalledMachine{magazine, decks[s.Slot].floor[tile(o.Point)]})
}

func (y *Yard) BoardingHatch() Point {
	entry := roomPlans[y.Interior.Slot].hatches[0]
	return Point{float64(entry.X), float64(entry.Y)}
}
