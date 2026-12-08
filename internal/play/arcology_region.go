package play

import (
	a "ebe-boilerplate/arcology"
	"sort"
)

type Cargo struct {
	From, To int
	Good     string
	Quantity int
}

func (c *Collection) SiteAt(id int) *a.Settlement {
	if id == c.Arcology.Site {
		return &c.Arcology
	}
	return c.OtherSites[id]
}

// The founding treasury provides the new site's working capital. There is no second grant.
func (c *Collection) VisitSite(id int) bool {
	if id < 0 || id >= len(a.SiteNames) || id == c.Arcology.Site {
		return false
	}
	dest := c.OtherSites[id]
	if dest == nil {
		if c.Arcology.PeakResidents < 200 || c.Arcology.Cash < 2500000 {
			return false
		}
		s := a.New(c.Arcology.Coop)
		s.Site = id
		s.Cash = 0
		s.NameSeed = c.Arcology.NameSeed + uint32(id)*8191
		s.Day, s.DayTick, s.CalendarStart = c.Arcology.Day, c.Arcology.DayTick, c.Arcology.CalendarStart
		s.TransferCapital(2500000)
		c.Arcology.TransferCapital(-2500000)
		dest = &s
	}
	if c.OtherSites == nil {
		c.OtherSites = map[int]*a.Settlement{}
	}
	speed, pause := c.Arcology.Speed, c.Arcology.DontPause
	old := c.Arcology
	c.OtherSites[old.Site] = &old
	delete(c.OtherSites, id)
	c.Arcology = *dest
	c.Arcology.Speed, c.Arcology.DontPause = speed, pause
	return true
}
func (c *Collection) SendCargo(from, to int, g string, n int) bool {
	src, dst := c.SiteAt(from), c.SiteAt(to)
	if src == nil || dst == nil || from == to || n <= 0 || src.Goods(g) < n {
		return false
	}
	price := a.SalePrice(g)
	for t := range a.Grades {
		if g == a.Chip(t) {
			price = 0
			break
		}
	}
	if price > 0 {
		n = min(n, dst.Cash/price)
	}
	if n <= 0 {
		return false
	}
	cost := price * n
	src.FreightGoods(g, -n, cost)
	dst.PayFreight(cost)
	for i, load := range c.Cargo {
		if load.From == from && load.To == to && load.Good == g {
			c.Cargo[i].Quantity += n
			return true
		}
	}
	c.Cargo = append(c.Cargo, Cargo{from, to, g, n})
	return true
}
func (c *Collection) TickRegion() {
	closing := c.Arcology.DayTick == a.DayTicks-1
	if closing {
		for _, load := range c.Cargo {
			dest := c.SiteAt(load.To)
			dest.FreightGoods(load.Good, load.Quantity, 0)
			for id := range a.SiteNames {
				if s := c.SiteAt(id); s != nil {
					s.LinkRegion()
				}
			}
		}
		c.Cargo = nil
	}
	c.Arcology.Tick()
	for _, site := range c.OtherSites {
		site.Tick()
	}
	if !closing {
		return
	}
	var qualified [5]int
	for id := range a.SiteNames {
		if s := c.SiteAt(id); s != nil && s.Manufacture != nil {
			for t, n := range s.Manufacture.Qualified {
				qualified[t] += n
			}
		}
	}
	for to := range a.SiteNames {
		dst := c.SiteAt(to)
		if dst == nil {
			continue
		}
		if dst.Manufacture != nil {
			dst.Manufacture.RegionCounts = qualified
		}
		if len(c.OtherSites) == 0 {
			continue
		}
		needs := dst.Demand()
		keys := make([]string, 0, len(needs))
		for key := range needs {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, g := range keys {
			shortage := needs[g] - dst.Goods(g)
			for from := range a.SiteNames {
				if shortage <= 0 {
					break
				}
				src := c.SiteAt(from)
				if from == to || src == nil || src.Goods(g) == 0 {
					continue
				}
				qty := min(shortage, src.Goods(g)-src.Demand()[g])
				if price := a.SalePrice(g); price > 0 {
					qty = min(qty, dst.Cash/price)
				}
				if c.SendCargo(from, to, g, qty) {
					shortage -= qty
				}
			}
		}
	}
	for id := range a.SiteNames {
		if s := c.SiteAt(id); s != nil {
			s.ExportGoods()
		}
	}
}
func (c *Collection) validRegion() bool {
	for id, s := range c.OtherSites {
		if s == nil || id < 0 || id >= len(a.SiteNames) || id != s.Site || id == c.Arcology.Site || s.Coop != c.Arcology.Coop || !s.Valid() || s.Day != c.Arcology.Day || s.DayTick != c.Arcology.DayTick {
			return false
		}
	}
	for _, v := range c.Cargo {
		if v.Quantity <= 0 || v.From == v.To || v.Good == "" || c.SiteAt(v.From) == nil || c.SiteAt(v.To) == nil {
			return false
		}
	}
	return true
}
