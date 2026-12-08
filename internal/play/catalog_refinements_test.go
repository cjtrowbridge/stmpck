package play

import "testing"

func TestBrickCenteredReturnSurvivesPauseAndSave(t *testing.T) {
	c := NewCollection()
	c.New(BrickID, 0, 1)
	b := &c.Brick
	b.Running = true
	b.X = b.Paddle
	b.Y = .877
	b.VY = .6
	b.Tick()
	if b.VX != 0 || b.VY >= 0 {
		t.Fatal("fixture missed center return")
	}
	uninterrupted := *b
	c.Pause()
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	b = &loaded.Brick
	b.Move(.71)
	uninterrupted.Move(.71)
	b.Serve()
	b.Tick()
	uninterrupted.Tick()
	if *b != uninterrupted {
		t.Fatal("resume changed the trajectory")
	}
	b.Y = 1.025
	b.VY = .6
	b.Tick()
	b.Move(.4)
	b.Serve()
	if b.Lives != 2 || b.X != .4 || b.Y != .85 || b.VY >= 0 || b.VX == 0 {
		t.Fatal("fresh serve failed")
	}
}

func TestSalvagePreviewProducesWater(t *testing.T) {
	c := NewDemonstrations()
	for n := 1; n <= 360; n++ {
		c.Demonstrate(n)
		if n == 120 && (c.Salvage.Repaired || c.Salvage.CleanWater != 0) {
			t.Fatal("poster skips broken recycler")
		}
	}
	if !c.Salvage.Valid() || !c.Salvage.Repaired || c.Salvage.CleanWater <= 0 {
		t.Fatal("preview did not produce water")
	}
}
