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

	outlets := s.foodOutlets()
	if len(outlets) == 0 {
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
		capacity := max(10, (150*s.farmQuarters()+63)/64)
		if s.Last.AI[AIFood].Bonus > 0 {
			capacity += (capacity + 1) / 2
		}
		load := min(capacity, s.RoofStock)
		if load == 0 {
			break
		}
		p.Delivery = Delivery{Amount: load, Garden: garden, Outlet: outlets[(s.Day+i)%len(outlets)], Stage: ToGarden}
		s.RoofStock -= load
	}
}

// Return interrupted shipments to their producer when that room still exists.
func (s *Settlement) returnHarvest(d Delivery) {
	if d.Amount == 0 {
		return
	}
	if s.Rooms[d.Garden].Industry() {
		if s.Production == nil {
			s.Production = make(map[int]ProductionBatch)
		}
		b := s.Production[d.Garden]
		b.Ready += d.Amount
		s.Production[d.Garden] = b
		return
	}
	s.RoofStock += d.Amount
}
func (s *Settlement) tickDeliveries() {
	freight := false
	for i := range s.People {
		p := &s.People[i]
		d := &p.Delivery
		t := &p.Travel
		if !s.DeliveryActive(p) {
			continue
		}
		if (s.Rooms[d.Garden] != Beds && !s.Rooms[d.Garden].Industry()) || !s.Rooms[d.Outlet].FoodOutlet() {
			s.returnHarvest(*d)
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
			if t.Level+s.LobbyRow() != from {
				s.request(p, from)
				continue
			}
			d.Walk++
			if d.Walk < WalkTicks {
				continue
			}
			d.Walk = 0
			// At pickup the worker can fill the outstanding order from finished
			// local stock. Deduct loads already picked up by other workers.
			need := len(s.People)*FoodDeliveryDays - s.Food - d.Amount
			if need > 0 {
				for j := range s.People {
					other := s.People[j].Delivery
					if other.Stage > ToGarden {
						need -= other.Amount
					}
				}
				if need > 0 {
					if s.Rooms[d.Garden] == Beds {
						extra := min(need, s.RoofStock)
						d.Amount += extra
						s.RoofStock -= extra
					} else {
						b := s.Production[d.Garden]
						extra := min(need, b.Ready)
						if extra > 0 {
							d.Amount += extra
							b.Ready -= extra
							s.Production[d.Garden] = b
						}
					}
				}
			}
			d.Stage = ToShaft
			col := s.routeShaft(from, to, d.Garden%Cols, true)
			d.Freight = col >= 0
			if d.Freight {
				col = s.bankShaft(from, to, d.Garden%Cols, col, true, p)
			} else {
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
				freight = true
				continue
			} else {
				if busy {
					continue
				}
				if t.Level+s.LobbyRow() != to {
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
	if freight {
		s.dispatchFreight()
	}
}

type freightTrip struct {
	riders                  [LiftCapacity]int
	count, dir, pickup, end int
	loaded                  bool
}

func (r *freightTrip) add(index, from, to int) {
	dir := direction(from, to)
	if r.count == 0 {
		r.pickup = from
		r.dir = dir
		r.end = to
	} else if (to-r.end)*dir > 0 {
		r.end = to
	}
	r.riders[r.count] = index
	r.count++
}

// Allocate each car once per tick. Only the car moves; each load retains its own outlet.
func (s *Settlement) dispatchFreight() {
	var trips [Cols][MaxCars]freightTrip
	for i := range s.People {
		d := &s.People[i].Delivery
		if !d.Freight || d.Stage != InTransit || d.Walk == 0 {
			continue
		}
		r := &trips[d.Column()][d.Car]
		r.add(i, d.Garden/Cols, d.Outlet/Cols)
		r.loaded = true
	}
	for i := range s.People {
		d := &s.People[i].Delivery
		if !d.Freight || d.Stage != InTransit || d.Walk > 0 {
			continue
		}
		col, from, to := d.Column(), d.Garden/Cols, d.Outlet/Cols
		best := -1
		if s.ShaftStop(col, from) && s.ShaftStop(col, to) {
			for j := 0; j < s.CarCount(col, true); j++ {
				r := &trips[col][j]
				if r.count >= LiftCapacity {
					continue
				}
				if r.count > 0 {
					if r.dir != direction(from, to) {
						continue
					}
					if r.loaded {
						delta := (from-s.LobbyRow())*FloorTicks - s.CarPositionAt(col, true, j)
						if delta*r.dir < 0 || (r.end-from)*r.dir < 0 {
							continue
						}
					} else if r.pickup != from {
						continue
					}
				}
				if best < 0 || r.count < trips[col][best].count {
					best = j
				}
			}
		}
		if best < 0 {
			passenger := s.PassengerShaft(from, to, d.Garden%Cols)
			_, stairs := s.stairRoute(from, to, d.Garden%Cols)
			if passenger >= 0 || stairs {
				d.Freight = false
				d.Elevator = passenger >= 0
				d.Shaft = passenger + 1
				d.Car = 0
			}
			continue
		}
		d.Car = best
		trips[col][best].add(i, from, to)
	}
	for col := range s.Cars {
		for j := 0; j < s.CarCount(col, true); j++ {
			r := &trips[col][j]
			if r.count == 0 {
				continue
			}
			pos := s.carPosition(col, true, j)
			old := *pos
			goal := r.pickup
			if r.loaded {
				goal = r.end
			}
			*pos += direction(old, (goal-s.LobbyRow())*FloorTicks)
			for _, n := range r.riders[:r.count] {
				p := &s.People[n]
				d := &p.Delivery
				from, to := d.Garden/Cols, d.Outlet/Cols
				if d.Walk > 0 {
					if *pos == (to-s.LobbyRow())*FloorTicks {
						p.Travel.Level = to - s.LobbyRow()
						d.Stage = ToOutlet
						d.Walk = 0
					}
				} else if old == (from-s.LobbyRow())*FloorTicks || *pos == (from-s.LobbyRow())*FloorTicks {
					d.Walk = 1
				}
			}
		}
	}
}
