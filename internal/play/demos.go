package play

import "ebe-boilerplate/arcology"
import cottage "ebe-boilerplate/cozy-cottage"
import sc "ebe-boilerplate/salvagecorps"

// Demonstrations use real rules and never touch the player's saved sessions.
func NewDemonstrations() Collection {
	c := NewCollection()
	for id := 0; id < Count; id++ {
		c.New(id, 0, uint64(id+11))
	}
	for _, slot := range []int{0, 4, 5, 1, 1, 0, 3, 0, 4, 9, 2} {
		c.Cottage.Act(slot)
	}
	// Begin the capture as the resident gets up to choose a book.
	c.Cottage.Ritual = cottage.WalkEnd
	c.Cottage.Reading = 1
	c.Snake.Running = true
	c.Bounce.Serve()
	c.Bloom = BloomDemonstration(0)
	c.Arcology = arcology.New(true)
	c.Rival = arcology.New(false)

	c.Arcology.Build(arcology.Founding-1, arcology.Apartment)
	garden := c.Arcology.RoofDeckAt(arcology.FirstCol)*arcology.Cols + arcology.FirstCol
	c.Arcology.Build(garden, arcology.Beds)
	c.Arcology.Build(garden, arcology.SolarGarden)
	c.Arcology.Build(c.Arcology.RoofDeckAt(arcology.FirstCol+3)*arcology.Cols+arcology.FirstCol+3, arcology.Tank)
	c.Arcology.Export = true
	c.Arcology.DayTick = arcology.DayTicks - 115
	return c
}
func (c *Collection) Demonstrate(n int) {
	c.Cottage.Tick()
	if n == 360 {
		c.Cottage.Act(1)
		c.Cottage.Act(1)
	}
	if n%40 == 0 {
		c.Merge.Move([4]int{0, 3, 2, 1}[(n/40)%4])
	}
	s := &c.Snake
	if s.Over {
		*s = NewSnake(0, 12)
		s.Running = true
	}
	if n%12 == 0 {
		h := s.Body[0]
		food := s.Food
		if h%SnakeW < food%SnakeW {
			s.Turn(2)
		} else if h%SnakeW > food%SnakeW {
			s.Turn(0)
		} else if h/SnakeW < food/SnakeW {
			s.Turn(3)
		} else {
			s.Turn(1)
		}
	}
	s.Tick()
	t := &c.Territory
	if t.Winner != 0 {
		*t = NewTerritory(31)
	}
	if n%TerritoryAITicks == 0 {
		t.ComputerOrder(1)
	}
	t.Tick()

	if n%45 == 0 {
		l := &c.Linear
		step := (n/45 - 1) % 9
		if step == 0 {
			*l = NewLinear(true, 1)
		}
		if step < 7 {
			l.Drop([]int{0, 0, 1, 1, 2, 2, 3}[step])
		}
	}
	b := &c.Bounce
	if n < 240 {
		b.Move(b.Y + .02)
	} else {
		b.Move(.15)
	}
	if b.Over {
		*b = NewBounce(0, 15)
	}
	if !b.Running && n%60 == 0 {
		b.Serve()
	}
	b.Tick()
	// Climb the recon wreck's ladder, walk along the roof and return below.
	ship := sc.Site{X: 1, Slot: sc.Stealth}
	dir := ship.LadderDirection()
	phase := n % 96
	if c.Salvage.Interior == nil && c.Salvage.Roof == nil || phase == 0 {
		c.Salvage.Enter(ship)
		ladder, origin := ship.Ladder(), ship.Origin()
		c.Salvage.Cabin = sc.Point{X: ladder.X - origin.X - dir.X, Y: ladder.Y - origin.Y - dir.Y}
	}
	if phase < 25 || phase >= 57 {
		c.Salvage.Move(dir.X, dir.Y)
	} else {
		c.Salvage.Move(-dir.X, -dir.Y)
	}
	c.demonstrateAdditions(n)
	c.demonstrateExpansion(n)
	c.Arcology.Tick()
	if n == 180 {
		c.Arcology.Build(arcology.Founding-2, arcology.Biogas)
	}
	if n == 360 {
		c.Arcology.Build(arcology.Founding+6, arcology.Recycler)
	}
	if n%24 == 0 {
		c.Robinson.Demonstrate(n / 24)
	}
}
