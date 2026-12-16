package play

import "math"

var Boards = [...]string{"Rain Garden", "Frog Hollow", "Clockwork Carnival", "Midnight Express", "Leviathan Reef", "Cloud Foundry", "World on a Turtle"}

type Ball struct {
	X, Y, VX, VY float64
	Stage, Ride  int
	Start, End   float64
}

type Pachinko struct {
	Board                        int
	Aim                          float64
	Balls                        []Ball
	Cups                         [5]uint64
	Clock, Switch, Transit, Load int
}

func NewPachinko(board int) Pachinko { return Pachinko{Board: max(0, min(6, board)), Aim: 50} }
func (p *Pachinko) Limit() int       { return [...]int{1, 2, 3, 3, 4, 5, 6}[p.Board] }
func (p *Pachinko) SetAim(x float64) { p.Aim = clamp(x, 4, 96) }
func (p *Pachinko) Drop() bool {
	if len(p.Balls) >= p.Limit() {
		return false
	}
	p.Balls = append(p.Balls, Ball{X: p.Aim, Y: 6})
	return true
}

// The two gaps between rows are reserved for switches and carriers.
func (p *Pachinko) Pegs(visit func(x, y float64)) {
	for row, y := range [...]float64{16, 28, 40, 64, 76, 99, 111} {
		offset := 8. + float64(row%2)*7
		if p.Board >= 2 {
			offset += 2 * math.Sin(float64(row+p.Board))
		}
		for x := offset; x <= 94; x += 14 {
			// Leave clear windows for the creatures' eyes and mouths.
			if p.Board == 1 && (row == 1 || row == 2) && (x < 38 || x > 62) ||
				p.Board == 4 && (row == 1 || row == 2) && math.Abs(x-50) < 21 ||
				p.Board == 6 && (row == 3 || row == 4) && x > 65 {
				continue
			}
			visit(x, y)
		}
	}
}

const RideTicks = 48

// Crossings happen in ball order. A busy carrier leaves the bypass open.
func (p *Pachinko) cross(b *Ball) {
	side := 1.
	if b.X < 50 {
		side = -1
	}
	switch b.Stage {
	case 0:
		if b.Y < 48 {
			return
		}
		b.Stage = 1
		switch p.Board {
		case 1:
			p.Switch ^= 1
			b.VX = side * 1.2
			if p.Switch == 1 {
				b.VX *= -1
			}
		case 2:
			p.Switch = (p.Switch + 1) % 8
			b.VX = 1.6 * math.Cos(p.Angle())
		case 3, 4:
			if p.Transit > 0 {
				return
			}
			if p.Switch == 0 {
				p.Switch = 1
				if side > 0 {
					p.Switch = 2
				}
			} else {
				// The train unloads on the signal side, the monster on the opposite.
				end := 18.
				if (p.Switch == 2) != (p.Board == 4) {
					end = 82
				}
				p.carry(b, end)
				p.Switch = 0
			}
		case 5:
			if p.Transit == 0 {
				if p.Load == 0 {
					p.Load = int(side)
				} else if p.Load == int(side) {
					p.Load *= 2
				} else if p.Load == 2 || p.Load == -2 {
					p.carry(b, 50-float64(p.Load)*16)
					p.Load = 0
				} else {
					p.Load = 0
				}
			}
		case 6:
			if p.Transit == 0 && p.Switch == 0 {
				p.Transit = RideTicks
				p.Switch = 1
			}
		}
	case 1:
		if b.Y < 85 {
			return
		}
		b.Stage = 2
		if p.Board == 6 {
			if p.Switch == 2 {
				p.Switch = 3
				p.carry(b, 50)
			} else if p.Switch == 4 {
				b.VX = side * 1.65
				p.Switch = 0
			}
		} else if p.Board == 2 {
			b.VX = 1.4 * math.Sin(p.Angle())
		}
	}
}
func (p *Pachinko) Angle() float64 { return float64(p.Clock)*math.Pi/120 + float64(p.Switch)*math.Pi/4 }
func (p *Pachinko) carry(b *Ball, end float64) {
	b.Start, b.End, b.Ride = b.X, end, RideTicks
	b.VX, b.VY = 0, 0
	p.Transit = RideTicks
}

// Tick returns the strongest contact in this frame and the last cup reached.
func (p *Pachinko) Tick() (impact float64, cup int) {
	cup = -1
	p.Clock = (p.Clock + 1) % 240
	if p.Transit > 0 {
		p.Transit--
		if p.Transit == 0 && p.Board == 6 {
			p.Switch++
		}
	}
	live := p.Balls[:0]
	for _, b := range p.Balls {
		if b.Ride > 0 {
			b.Ride--
			b.X = b.End + (b.Start-b.End)*float64(b.Ride)/RideTicks
			b.Y += 8. / RideTicks
			if b.Ride == 0 && p.Board == 4 {
				b.VY = -.7
				b.VX = (50 - b.X) * .03
			}
		} else {
			b.VY = min(1.95, b.VY+.055)
			for range 2 {
				b.X += b.VX * .5
				b.Y += b.VY * .5
				if b.X < 2 || b.X > 98 {
					b.X = clamp(b.X, 2, 98)
					b.VX *= -.78
				}
				p.Pegs(func(x, y float64) {
					dx, dy := b.X-x, b.Y-y
					if dx*dx+dy*dy >= 12.25 {
						return
					}
					distance := math.Hypot(dx, dy)
					if distance == 0 {
						dx, dy, distance = 0, -1, 1
					}
					nx, ny := dx/distance, dy/distance
					b.X, b.Y = x+3.5*nx, y+3.5*ny
					speed := nx*b.VX + ny*b.VY
					if speed >= 0 {
						return
					}
					impact = max(impact, -speed)
					b.VX = (b.VX - 1.62*speed*nx) * .94
					b.VY -= 1.62 * speed * ny
					if math.Abs(b.VX) < .14 {
						b.VX = .24
						if x > 50 {
							b.VX = -.24
						}
					}
				})
			}
			p.cross(&b)
		}
		if b.Y >= 122 {
			cup = int(clamp(b.X/20, 0, 4))
			p.Cups[cup]++
			continue
		}
		live = append(live, b)
	}
	p.Balls = live
	return
}

func (p *Pachinko) Valid() bool {
	if p.Board < 0 || p.Board >= len(Boards) || len(p.Balls) > p.Limit() || p.Aim < 4 || p.Aim > 96 || p.Clock < 0 || p.Clock >= 240 || p.Transit < 0 || p.Transit > RideTicks || p.Switch < 0 || p.Switch > [...]int{0, 1, 7, 2, 2, 0, 4}[p.Board] || p.Load < -2 || p.Load > 2 {
		return false
	}
	rides := 0
	for _, b := range p.Balls {
		if b.Ride > 0 {
			rides++
			if b.Ride != p.Transit {
				return false
			}
		}
		if b.X < 0 || b.X > 100 || b.Y < 0 || b.Y >= 122 || math.Abs(b.VX) > 4 || math.Abs(b.VY) > 4 || b.Stage < 0 || b.Stage > 2 || b.Ride < 0 || b.Ride > RideTicks || b.Start < 0 || b.Start > 100 || b.End < 0 || b.End > 100 {
			return false
		}
	}
	if p.Board == 6 && p.Switch == 3 && p.Transit == 0 {
		return false
	}
	if p.Board == 6 && p.Switch == 1 {
		return rides == 0 && p.Transit > 0
	}
	if p.Transit == 0 {
		return rides == 0
	}
	return rides == 1 && p.Board >= 3 && (p.Board != 6 || p.Switch == 3)
}
