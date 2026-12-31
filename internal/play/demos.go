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
	c.Chess.Local, c.Checkers.Local = true, true
	c.Pachinko = NewPachinko(1)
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
	if n%60 == 5 || n%60 == 35 {
		// Scholar's mate and a sequence of forced exchanges.
		for _, demo := range []struct {
			game *BoardGame
			line []int
		}{
			{&c.Chess, []int{52, 36, 12, 28, 61, 34, 1, 18, 59, 31, 6, 21, 31, 13}},
			{&c.Checkers, []int{42, 35, 17, 26, 35, 17, 8, 26, 44, 37, 19, 28, 37, 19, 10, 28, 46, 39, 21, 30}},
		} {
			if i := n / 30; i < len(demo.line) {
				demo.game.Choose(demo.line[i])
			}
		}
	}
	if n%70 == 1 {
		c.Pachinko.SetAim(float64(12 + n*13%76))
		c.Pachinko.Drop()
	}
	c.Pachinko.Tick()
	if c.Connect3.Phase == Ready3 && n%60 == 10 {
		a, _, _ := c.Connect3.Move()
		c.Connect3.Choose(a)
	}
	if n%60 == 24 && c.Connect3.Selected >= 0 {
		_, b, _ := c.Connect3.Move()
		c.Connect3.Choose(b)
	}
	c.Connect3.Tick()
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
		if l.Over {
			*l = NewLinear(false, 1)
		}
		if l.Turn == 2 {
			l.Drop(l.BestColumn())
		} else {
			col := 0 // Repeating the outside column lets the opponent develop a central threat.
			for l.Landing(col) < 0 {
				col = (col + 1) % 7
			}
			l.Drop(col)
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
	// The yard clip starts at a recovered cartridge, then runs the real
	// installation and water production with the engineer beside the pump.
	yard := &c.Salvage
	if n == 1 {
		home := sc.Site{Slot: sc.Shuttle}
		yard.Enter(home)
		yard.Home = &home
		yard.Feeder, yard.Tug, yard.Cassette = true, true, true
		yard.Sorted, yard.Rig = 3, "defender"
		yard.ScrapSite = &sc.Site{Slot: sc.Pile}
		yard.SalvagedAt = &sc.Site{Y: 1, Slot: sc.Donor}
		yard.Objects(func(o sc.Object) {
			if o.Kind == "pump" {
				w, h := o.Footprint()
				for _, offset := range []sc.Point{{X: -w/2 - .5}, {X: w/2 + .5}, {Y: h/2 + .5}, {Y: -h/2 - .5}} {
					candidate := *yard
					candidate.Cabin = sc.Point{X: o.Point.X + offset.X, Y: o.Point.Y + offset.Y}
					if candidate.Valid() && candidate.InReachableRoom(o) && o.Distance(candidate.Cabin) <= 1.05 {
						yard.Cabin = candidate.Cabin
						break
					}
				}
			}
		})
	}
	if n == 240 {
		yard.Objects(func(o sc.Object) {
			if o.Kind == "pump" {
				for i, action := range yard.Actions(o) {
					if action == "Install water filter" {
						yard.Use(o, i)
						break
					}
				}
			}
		})
	}
	yard.Tick()
	c.demonstrateAdditions(n)
	c.demonstrateExpansion(n)
	c.Arcology.Tick()
	if n == 180 {
		c.Arcology.Build(arcology.Founding-2, arcology.Biogas)
	}
	if n == 360 {
		c.Arcology.Build(arcology.Founding+6, arcology.Recycler)
	}
	c.Robinson.Tick()
	if n%24 == 0 {
		c.Robinson.Demonstrate(n / 24)
	}
}
