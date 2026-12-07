package arcology

const WalkTicks = 48
const (
	ToGarden = 1 + iota
	ToShaft
	InTransit
	ToOutlet
)

type Delivery struct {
	Amount, Garden, Outlet, Stage, Walk int
	Freight, Elevator                   bool
}

func (s *Settlement) assignHarvest(amount int) {
	s.RoofStock += amount
	if s.RoofStock == 0 {
		return
	}
	var beds []int
	outlet := -1
	for i, r := range s.Rooms {
		if r == Beds {
			beds = append(beds, i)
		}
		if outlet < 0 && (r == Kitchen || r == Franchise) {
			outlet = i
		}
	}
	if len(beds) == 0 || outlet < 0 {
		return
	}
	for i := range s.People {
		p := &s.People[i]
		if p.Job != "Roof grower" || p.Delivery.Amount > 0 {
			continue
		}
		load := min(10, s.RoofStock)
		if load == 0 {
			break
		}
		p.Delivery = Delivery{Amount: load, Garden: beds[i%len(beds)], Outlet: outlet, Stage: ToGarden}
		s.RoofStock -= load
	}
}
func (s *Settlement) tickDeliveries() {
	rider := -1
	for i, p := range s.People {
		d := p.Delivery
		if d.Freight && d.Stage == InTransit && d.Walk > 0 {
			rider = i
			break
		}
	}
	freightBusy := false
	for i := range s.People {
		p := &s.People[i]
		d := &p.Delivery
		t := &p.Travel
		if d.Amount <= 0 {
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
			d.Elevator = s.LiftStop(from) && s.LiftStop(to)
			d.Freight = d.Elevator && s.Freight
		case ToShaft:
			d.Walk++
			if d.Walk >= WalkTicks {
				d.Walk = 0
				d.Stage = InTransit
			}
		case InTransit:
			if d.Freight {
				if freightBusy || (rider >= 0 && i != rider) {
					continue
				}
				freightBusy = true
				if !d.Elevator || !s.LiftStop(from) || !s.LiftStop(to) {
					d.Freight = false
					d.Elevator = false
					continue
				}
				goal := (from - Street) * FloorTicks
				if d.Walk > 0 {
					goal = (to - Street) * FloorTicks
				}
				s.FreightPosition += max(-1, min(1, goal-s.FreightPosition))
				if s.FreightPosition != goal {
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
