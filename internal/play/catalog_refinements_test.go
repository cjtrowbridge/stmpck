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

func TestMergeMarkIdentifiesOnlyResult(t *testing.T) {
	m := NewMerge(6, 23)
	m.Cells = [36]int{0, 2, 2, 0, 8}
	if !m.Move(0) || m.Merged != 1 || m.Cells[0] != 4 || m.Cells[1] != 8 || m.Spawn == 0 {
		t.Fatal("travel or spawn marked as a merge")
	}
	if !m.Undo() || m.Merged != 0 {
		t.Fatal("stale mark after undo")
	}
}

func TestClearFeedbackIdentifiesTheResolvedCells(t *testing.T) {
	s := NewStack(42)
	for i := 180; i < 200; i++ {
		s.Cells[i] = 1
	}
	s.clearRows()
	if s.ClearRows != 3<<18 || s.ClearTicks <= 0 {
		t.Fatal("incorrect line outline")
	}
	c := NewCluster(1)
	c.Cells = [80]int{}
	c.Cells[0], c.Cells[1], c.Cells[8], c.Cells[16] = 1, 1, 1, 2
	c.resolve(8)
	if c.Removed[0] != 1 || c.Removed[1] != 1 || c.Removed[8] != 1 || c.Removed[16] != -2 || c.Score != 4 || c.ResultTicks == 0 {
		t.Fatal("match and detached branch confused")
	}
}

func TestDriftSeamHitMatchesInteriorSplit(t *testing.T) {
	for _, at := range []Point{{0, .5}, {1, .5}, {.5, 0}, {.5, 1}} {
		d := NewDrift(2)
		r := SpaceRock{X: at.X, Y: at.Y, Size: 2}
		d.Rocks = []SpaceRock{r}
		shot := SpaceShot{X: at.X, Y: at.Y, Life: 10}
		if at.X != .5 {
			shot.X = 1 - at.X
		}
		if at.Y != .5 {
			shot.Y = 1 - at.Y
		}
		d.Shots = []SpaceShot{shot}
		d.Tick()
		if d.Hits != 1 || len(d.Rocks) != 2 || d.Rocks[0].Size != 1 || d.Rocks[1].Size != 1 {
			t.Fatal("wrapped hit", at)
		}
	}
}

func TestCrossingLossMarkerSurvivesReset(t *testing.T) {
	c := NewCrossing(1)
	c.X, c.Y, c.Shield = 2.8, 2, 0
	c.Phases[1] = 0
	c.Move(1)
	if c.Lives != 2 || c.Y != 10 || c.Loss != (Point{2.8, 1}) || c.LossTicks == 0 {
		t.Fatal("water contact marker lost")
	}
}

func TestShiftAcceptsInputDuringTravel(t *testing.T) {
	s := NewShift(9)
	first := s.Empty()
	tile := first + 1
	if first%4 == 3 {
		tile = first - 1
	}
	before := s.Cells
	if !s.Move(tile) || s.TravelTicks <= 0 {
		t.Fatal("no travel")
	}
	moved := s.Cells
	if !s.Move(first) || s.Cells != before {
		t.Fatal("rapid second tap ignored")
	}
	s.Undo()
	if s.Cells != moved || s.TravelTicks != 0 {
		t.Fatal("undo retained stale presentation")
	}
}

func TestTerritoryTwoOwnersResumeInFlight(t *testing.T) {
	c := NewCollection()
	c.Ready[TerritoryID] = true
	c.Territory = territoryFixture()
	tr := &c.Territory
	tr.Owners[1] = 1
	tr.Units[1] = 3
	if !tr.Order(1, 0, 1) || !tr.Order(2, 2, 1) {
		t.Fatal("simultaneous adjacent orders")
	}
	for range 20 {
		tr.Tick()
	}
	if len(tr.Movements) != 2 || tr.Units[0] != 1 || tr.Units[2] != 1 {
		t.Fatal("commitment")
	}
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for range 500 {
		tr.Tick()
		loaded.Territory.Tick()
	}
	other := loaded.Territory
	if tr.Owners != other.Owners || tr.Units != other.Units || tr.Battles != other.Battles || tr.Random != other.Random {
		t.Fatal("outcomes diverged")
	}
}
