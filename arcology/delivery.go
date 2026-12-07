package arcology

const WalkTicks = 48
const (
	ToGarden = 1 + iota
	ToShaft
	InTransit
	ToOutlet
)

type Delivery struct {
	Car                                 int `json:",omitempty"`
	Shaft                               int `json:",omitempty"`
	Amount, Garden, Outlet, Stage, Walk int
	Freight, Elevator                   bool
}

func (s *Settlement) assignHarvest(amount int) {
	s.RoofStock += amount
	if s.RoofStock == 0 {
		return
	}

	outlet := -1
	for i, r := range s.Rooms {
		if r == Kitchen || r == Franchise {
			outlet = i
			break
		}
	}
	if outlet < 0 {
		return
	}
	for i := range s.People {
		p := &s.People[i]
		if p.Job != "Roof grower" || p.Delivery.Amount > 0 {
			continue
		}
		garden := s.Workplace(p)
		if s.Rooms[garden] != Beds {
			continue
		}
		// A grower can carry a full day’s output, including a rounded-up meal.
		load := min(max(10, (150*s.farmQuarters()+63)/64), s.RoofStock)
		if load == 0 {
			break
		}
		p.Delivery = Delivery{Amount: load, Garden: garden, Outlet: outlet, Stage: ToGarden}
		s.RoofStock -= load
	}
}
func (s *Settlement) tickDeliveries() {
	var riders [Cols][MaxCars]int
	for i, p := range s.People {
		d := p.Delivery
		if d.Freight && d.Stage == InTransit && d.Walk > 0 {
			riders[d.Column()][d.Car] = i + 1
		}
	}
	var freightBusy [Cols][MaxCars]bool
	for i := range s.People {
		p := &s.People[i]
		d := &p.Delivery
		t := &p.Travel
		if !s.DeliveryActive(p) {
			continue
		}
		if s.Rooms[d.Garden] != Beds || (s.Rooms[d.Outlet] != Kitchen && s.Rooms[d.Outlet] != Franchise) {
			s.RoofStock += d.Amount
			*d = Delivery{}
			continue
		}
		from, to := d.Garden/Cols, d.Outlet/Cols
		busy := t.Wait > 0 || t.StairTick > 0 || t.Riding || t.EntryTicks > 0
		switch d.Stage {
		case ToGarden:
			if busy {
				continue
			}
			if t.Level+Street != from {
				s.request(p, from)
				continue
			}
			d.Walk++
			if d.Walk < WalkTicks {
				continue
			}
			d.Walk = 0
			d.Stage = ToShaft
			col := s.routeShaft(from, to, d.Garden%Cols, true)
			d.Freight = col >= 0
			if col < 0 {
				col = s.routeShaft(from, to, d.Garden%Cols, false)
			}
			d.Shaft = col + 1
			d.Elevator = col >= 0
		case ToShaft:
			d.Walk++
			if d.Walk >= WalkTicks {
				d.Walk = 0
				d.Stage = InTransit
			}
		case InTransit:
			if d.Freight {
				col := d.Column()
				if d.Walk == 0 {
					d.Car = 0
					for n := 1; n < s.CarCount(col, true); n++ {
						if !freightBusy[col][d.Car] && riders[col][d.Car] == 0 {
							break
						}
						d.Car = n
					}
				}
				if freightBusy[col][d.Car] || (riders[col][d.Car] != 0 && i+1 != riders[col][d.Car]) {
					continue
				}
				freightBusy[col][d.Car] = true
				if !d.Elevator || d.Walk == 0 && (!s.ShaftStop(col, from) || !s.ShaftStop(col, to)) {
					d.Freight = false
					d.Elevator = false
					continue
				}
				goal := (from - Street) * FloorTicks
				if d.Walk > 0 {
					goal = (to - Street) * FloorTicks
				}
				position := s.carPosition(col, true, d.Car)
				*position += max(-1, min(1, goal-*position))
				if *position != goal {
					continue
				}
				if d.Walk == 0 {
					d.Walk = 1
					continue
				}
				t.Level = to - Street
			} else {
				if busy {
					continue
				}
				if t.Level+Street != to {
					s.request(p, to)
					continue
				}
			}
			d.Stage = ToOutlet
			d.Walk = 0
		case ToOutlet:
			d.Walk++
			if d.Walk >= WalkTicks {
				s.Food += d.Amount
				*d = Delivery{}
			}
		}
	}
}
