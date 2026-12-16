package play

import (
	"encoding/json"
	"math/bits"
	"reflect"
	"testing"
)

func TestPachinkoRail(t *testing.T) {
	for board := range Boards {
		p := NewPachinko(board)
		for x := 4; x <= 96; x++ {
			p.SetAim(float64(x))
			for range p.Limit() {
				if !p.Drop() {
					t.Fatal("drop")
				}
			}
			if p.Drop() {
				t.Fatal("over limit")
			}
			for n := 0; n < 1500 && len(p.Balls) > 0; n++ {
				p.Tick()
				if !p.Valid() {
					t.Fatalf("invalid %+v", p)
				}
			}
			if len(p.Balls) > 0 {
				t.Fatalf("stalled at %d: %+v", x, p)
			}
		}
		var tally uint64
		for _, v := range p.Cups {
			tally += v
		}
		if tally != uint64(93*p.Limit()) {
			t.Fatal(board, tally)
		}
	}
}

func TestConnectLines(t *testing.T) {
	c := Connect3{}
	for i := range c.Cells {
		c.Cells[i] = uint8((i + i/8) % 5)
	}
	for _, i := range []int{17, 18, 19, 20, 21, 3, 11, 27, 35, 56, 57, 58, 59} {
		c.Cells[i] = 5
	}
	if bits.OnesCount64(c.Matches()) != 13 {
		t.Fatal("cross or disjoint line")
	}
	if c.Swap(7, 8) || c.Swap(1, 10) {
		t.Fatal("wrapped or diagonal swap")
	}
}

func TestConnectTurns(t *testing.T) {
	c := NewConnect3(17)
	invalid, cascade := false, false
	for n := 0; n < 300; n++ {
		if !c.Valid() || c.Matches() != 0 {
			t.Fatal(n, c)
		}
		a, b, ok := c.Move()
		if !ok {
			t.Fatal("dead board")
		}
		if n%2 == 0 {
			a, b = 0, 1
		}
		before := c
		c.Choose(a)
		c.Choose(b)
		if c.Swap(2, 3) {
			t.Fatal("busy")
		}
		for i := 0; i < 2000 && c.Phase != Ready3; i++ {
			if !c.Valid() {
				t.Fatal(n, c)
			}
			c.Tick()
		}
		if c.Phase != Ready3 {
			t.Fatal("unresolved")
		}
		if c.Total == before.Total {
			invalid = true
			if c.Cells != before.Cells || c.RNG != before.RNG {
				t.Fatal("invalid swap changed board")
			}
		} else if c.Chain > 1 {
			cascade = true
		}
	}
	if !invalid || !cascade {
		t.Fatal("missing coverage")
	}
}

func TestNewGamesResume(t *testing.T) {
	old, err := Decode([]byte(`{"Version":1,"Plays":[7]}`))
	if err != nil || old.Plays[0] != 7 || old.Ready[PachinkoID] || old.Ready[Connect3ID] {
		t.Fatal("legacy")
	}
	c := NewCollection()
	c.New(PachinkoID, 3, 1)
	c.New(Connect3ID, 0, 5)
	c.Pachinko.Switch = 1
	c.Pachinko.Drop()
	for i := 0; i < 1500 && c.Pachinko.Transit == 0; i++ {
		c.Pachinko.Tick()
	}
	if c.Pachinko.Transit == 0 {
		t.Fatal("train never started")
	}
	a, b, _ := c.Connect3.Move()
	c.Connect3.Swap(a, b)
	for range 15 {
		c.Connect3.Tick()
	}
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for range 400 {
		c.Pachinko.Tick()
		restored.Pachinko.Tick()
		c.Connect3.Tick()
		restored.Connect3.Tick()
	}
	if !reflect.DeepEqual(c.Pachinko, restored.Pachinko) || c.Connect3 != restored.Connect3 {
		t.Fatal("resume mismatch")
	}
	for _, mutate := range []func(*Collection){func(c *Collection) { c.Pachinko.Board = 7 }, func(c *Collection) { c.Connect3.Cells[0] = 6 }} {
		bad := c
		mutate(&bad)
		raw, _ := json.Marshal(bad)
		if _, err := Decode(raw); err == nil {
			t.Fatal("corruption accepted")
		}
	}
}

func TestConnectReshuffle(t *testing.T) {
	c := Connect3{Phase: Falling, Delay: 1, Selected: -1, RNG: 19}
	for i := range c.Cells {
		c.Cells[i] = uint8((i%8 + i/8) % 6)
	}
	if _, _, ok := c.Move(); ok {
		t.Fatal("fixture has move")
	}
	c.Tick()
	if c.Phase != Shuffling || !c.Valid() {
		t.Fatal("shuffle", c)
	}
}

func TestTurtleSequence(t *testing.T) {
	p := NewPachinko(6)
	p.Drop()
	seen := [5]bool{}
	for i := 0; i < 1000; i++ {
		p.Tick()
		seen[p.Switch] = true
		if len(p.Balls) == 0 && p.Switch != 0 {
			p.Drop()
		}
		if seen[4] && p.Switch == 0 {
			break
		}
	}
	for i, ok := range seen {
		if !ok {
			t.Fatal(i, seen)
		}
	}
}

func TestPachinkoTraffic(t *testing.T) {
	for board := range Boards {
		p := NewPachinko(board)
		rng := RNG(731)
		var launched uint64
		for tick := 0; tick < 24000; tick++ {
			if tick < 22000 && tick%7 == 0 {
				p.SetAim(float64(rng.Next(100000)) / 1000)
				if p.Drop() {
					launched++
				}
			}
			p.Tick()
			if !p.Valid() {
				t.Fatalf("tick %d, %+v", tick, p)
			}
		}
		var caught uint64
		for _, v := range p.Cups {
			caught += v
		}
		if caught != launched {
			t.Fatalf("board %d lost balls: %d of %d caught, %+v", board, caught, launched, p)
		}
	}
}

func TestPachinkoTransfers(t *testing.T) {
	for _, test := range []struct {
		board, next int
		end         float64
	}{{3, 1, 18}, {3, 2, 82}, {4, 1, 82}, {4, 2, 18}, {5, 2, 18}, {5, -2, 82}} {
		p := NewPachinko(test.board)
		if p.Board == 5 {
			p.Load = test.next
		} else {
			p.Switch = test.next
		}
		p.Balls = []Ball{{X: 50, Y: 48}, {X: 50, Y: 48}}
		p.Tick()
		if p.Balls[0].End != test.end || p.Balls[1].Ride != 0 {
			t.Fatal("carrier and bypass", p)
		}
		for range RideTicks {
			p.Tick()
		}
		if p.Balls[0].X != test.end || p.Transit != 0 || !p.Valid() {
			t.Fatal("exit", p)
		}
	}
}
