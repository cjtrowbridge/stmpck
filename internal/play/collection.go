package play

import (
	"ebe-boilerplate/arcology"
	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/salvagecorps"
	"encoding/json"
	"errors"
	"math"
)

type Collection struct {
	Chess, Checkers  BoardGame
	Pachinko         Pachinko
	Connect3         Connect3
	Cottage          cottage.State
	ArcBuildTab      int `json:",omitempty"`
	ArcFactoryScroll int `json:",omitempty"`

	OtherSites map[int]*arcology.Settlement `json:",omitempty"`
	Cargo      []Cargo                      `json:",omitempty"`
	Arcology   arcology.Settlement
	Rival      arcology.Settlement
	Version    int
	Ready      [Count]bool
	Plays      [Count]uint64
	Merge      Merge
	Snake      Snake
	Territory  Territory
	Linear     Linear
	Bounce     Bounce
	Flow       Flow
	Caliban    Caliban
	Bloom      Bloom
	Echo       Echo
	Brick      Brick
	Planets    Planets
	Drift      Drift
	Stack      Stack
	Deduction  Deduction
	Cluster    Cluster
	Wave       Wave
	Crossing   Crossing
	Shift      Shift
	Robinson   robinson.Camp
	Salvage    salvagecorps.Yard
}

func NewCollection() Collection { return Collection{Version: 1} }
func (c *Collection) New(id, option int, seed uint64) {
	switch id {
	case ChessID, CheckersID:
		b := c.Board(id)
		level := Medium
		if c.Ready[id] {
			level = b.Difficulty
		}
		*b = NewBoardGame(id == CheckersID, option)
		b.Difficulty = level
	case PachinkoID:
		c.Pachinko = NewPachinko(option)
	case Connect3ID:
		c.Connect3 = NewConnect3(seed)
	case MergeID:
		c.Merge = NewMerge(option+4, seed)
	case SnakeID:
		c.Snake = NewSnake(option, seed)
	case TerritoryID:
		c.Territory = NewTerritory(seed)
	case LinearID:
		start := 1
		if c.Ready[id] {
			start = 3 - c.Linear.Starting
		}
		c.Linear = NewLinear(false, start)
	case BounceID:
		c.Bounce = NewBounce(option, seed)
	case FlowID:
		c.Flow = NewFlow(seed)
	case CalibanID:
		c.Caliban = NewCaliban(seed)
	case BloomID:
		c.Bloom = NewBloom()
	case EchoID:
		c.Echo = NewEcho(seed)
	case BrickID:
		c.Brick = NewBrick(option)
	case PlanetsID:
		c.Planets = NewPlanets(option)
	case DriftID:
		c.Drift = NewDrift(seed)
	case StackID:
		c.Stack = NewStack(seed)
	case DeductionID:
		c.Deduction = NewDeduction(seed)
	case ClusterID:
		c.Cluster = NewCluster(seed)
	case WaveID:
		c.Wave = NewWave(seed)
	case CrossingID:
		c.Crossing = NewCrossing(seed)
	case CottageID:
		c.Cottage = cottage.New()
		c.Cottage.Feline.Seed = uint32(seed)
	case ArcologyID:
		c.OtherSites = nil
		c.Cargo = nil
		c.Arcology = arcology.New(option == 1)
		c.Rival = arcology.New(option != 1)
		c.Arcology.NameSeed = uint32(seed ^ (seed >> 32))
		c.Rival.NameSeed = c.Arcology.NameSeed ^ 0x619d
	case SalvageID:
		c.Salvage = salvagecorps.New(seed)
	case RobinsonID:
		c.Robinson = robinson.New()
		c.Robinson.InitTide(seed)
	case ShiftID:
		c.Shift = NewShift(seed)
	default:
		return
	}
	c.Ready[id] = true
	c.Plays[id]++
}
func (c *Collection) Pause() {
	c.Snake.Running = false
	c.Bounce.Running = false
	c.Brick.Running = false
	// End short presentation cues when leaving play.
	c.Stack.ClearRows, c.Stack.ClearTicks = 0, 0
	c.Shift.TravelTicks = 0
	c.Cluster.Removed, c.Cluster.ResultTicks = [80]int8{}, 0
	c.Crossing.Loss, c.Crossing.LossTicks = Point{}, 0
}
func (c *Collection) Encode() ([]byte, error) { return json.Marshal(c) }
func Decode(data []byte) (Collection, error) {
	var c Collection
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	// Saves before board difficulty had a single computer opponent.
	for _, id := range []int{ChessID, CheckersID} {
		if b := c.Board(id); c.Ready[id] && b.Difficulty == 0 {
			b.Difficulty = Medium
			b.Players = 1
			if b.LegacyLocal {
				b.Players = 2
				b.LegacyLocal = false
			}
		}
	}
	if c.Ready[RobinsonID] && !c.Robinson.UpgradeLayout() {
		return Collection{}, errors.New("invalid shore camp layout")
	}
	if c.Ready[SalvageID] {
		c.Salvage.UpgradeDeck()
	}
	if c.Cottage.Scene == cottage.LegacyRadioControls && c.Cottage.Radio {
		c.Cottage.Scene = cottage.Home
	}
	if err := c.Validate(); err != nil {
		return Collection{}, err
	}
	if c.Ready[ArcologyID] {
		c.Arcology.UpgradeStairs()
		c.Rival.UpgradeStairs()
		c.Arcology.BalanceLiftQueues()
		c.Rival.BalanceLiftQueues()
		for _, s := range c.OtherSites {
			s.BalanceLiftQueues()
		}
	}
	c.Arcology.CompactAccounts()
	c.Rival.CompactAccounts()
	c.Linear.TwoPlayers = false
	c.Pause()
	return c, nil
}
func (c *Collection) Validate() error {
	bad := func() error { return errors.New("invalid game save") }
	if c.Ready[ChessID] && !c.Chess.valid(false) || c.Ready[CheckersID] && !c.Checkers.valid(true) {
		return bad()
	}
	if c.Ready[PachinkoID] && !c.Pachinko.Valid() || c.Ready[Connect3ID] && !c.Connect3.Valid() {
		return bad()
	}
	if c.Version != 1 || (c.Ready[CottageID] && !c.Cottage.Valid()) {
		return bad()
	}
	if c.Ready[0] {
		m := &c.Merge
		if m.N < 4 || m.N > 6 || m.Score < 0 {
			return bad()
		}
		for _, pos := range []MergePosition{m.MergePosition, m.UndoPosition} {
			if pos.Score < 0 {
				return bad()
			}
			for i, v := range pos.Cells {
				if v < 0 || v > 1<<30 || (v != 0 && (v < 2 || v&(v-1) != 0)) || (i >= m.N*m.N && v != 0) {
					return bad()
				}
			}
		}
		m.Over = !m.CanMove()
	}
	if c.Ready[1] {
		s := &c.Snake
		if s.Speed < 0 || s.Speed > 2 || s.Direction < 0 || s.Direction > 3 || len(s.Body) < 1 || len(s.Body) > SnakeW*SnakeH || len(s.Queue) > 2 || s.Score < 0 || s.Clock < 0 || s.Clock > 12 {
			return bad()
		}
		seen := map[int]bool{}
		for _, v := range s.Body {
			if v < 0 || v >= SnakeW*SnakeH || seen[v] {
				return bad()
			}
			seen[v] = true
		}
		if !s.Won && (s.Food < 0 || s.Food >= SnakeW*SnakeH || seen[s.Food]) {
			return bad()
		}
		d := s.Direction
		for _, v := range s.Queue {
			if v < 0 || v > 3 || v == d || (v+2)%4 == d {
				return bad()
			}
			d = v
		}
	}
	if c.Ready[2] {
		t := &c.Territory
		if t.Players == 0 {
			t.Players = 2
		}
		if t.Terrain.Version == 0 {
			t.Terrain = LegacyTerrain()
		}
		if t.Terrain.Version != 1 || t.Players < 2 || t.Players > 4 {
			return bad()
		}
		if len(t.Terrain.Polygons[0]) == 0 {
			if t.Terrain.Seed == 0 {
				t.Terrain = LegacyTerrain()
			} else {
				t.Terrain = GenerateTerrain(t.Terrain.Seed)
			}
		}
		if t.Rules == 0 {
			t.Rules = 2
			t.Source = -1
			t.Target = -1
		}
		if t.Rules != 2 || t.Source < -1 || t.Source >= 12 || t.Target < -1 || t.Target >= 12 || t.Winner < 0 || t.Winner > t.Players || t.ProductionClock < 0 || t.ProductionClock >= TerritoryProductionTicks || t.AIClock < 0 || t.AIClock >= TerritoryAITicks || len(t.Movements) > 256 {
			return bad()
		}
		for i, o := range t.Owners {
			if o < 0 || o > t.Players || t.Units[i] < 0 || t.Units[i] > 100000 || o == 0 && t.Units[i] != 0 || o > 0 && t.Units[i] < 1 {
				return bad()
			}
		}
		for _, m := range t.Movements {
			if !t.Terrain.Adjacent(m.From, m.To) || m.Owner < 1 || m.Owner > t.Players || m.Units < 1 || m.Units > 100000 || m.Duration < 1 || m.Duration > 1000 || m.Elapsed < 0 || m.Elapsed >= m.Duration {
				return bad()
			}
		}

	}
	if c.Ready[3] {
		l := &c.Linear
		if l.Turn < 1 || l.Turn > 2 || l.Human != 1 || l.Starting < 1 || l.Starting > 2 {
			return bad()
		}
		for col := 0; col < 7; col++ {
			gap := false
			for row := 5; row >= 0; row-- {
				v := l.Cells[row*7+col]
				if v < 0 || v > 2 {
					return bad()
				}
				if v == 0 {
					gap = true
				} else if gap {
					return bad()
				}
			}
		}
		l.Winner = 0
		l.Over = false
		l.Winning = [4]int{-1, -1, -1, -1}
		l.check()
	}
	if c.Ready[4] {
		b := &c.Bounce
		if b.Speed < 0 || b.Speed > 2 || b.ServeDirection != 1 && b.ServeDirection != -1 {
			return bad()
		}
		for _, v := range []float64{b.X, b.Y, b.VX, b.VY, b.Player, b.Computer, b.AITarget} {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 2 {
				return bad()
			}
		}
		if b.X < -.1 || b.X > 1.1 || b.Y < 0 || b.Y > 1 || b.Player < .12 || b.Player > .88 || b.Computer < .12 || b.Computer > .88 {
			return bad()
		}
		for _, p := range b.Points {
			if p < 0 || p > 5 {
				return bad()
			}
		}
	}
	if c.Ready[RobinsonID] && !c.Robinson.Valid() {
		return bad()
	}
	if c.Ready[SalvageID] && !c.Salvage.Valid() {
		return bad()
	}
	if c.Ready[ArcologyID] && (!c.Arcology.Valid() || !c.validRegion() || !c.Rival.Valid() || c.Rival.Coop == c.Arcology.Coop) {
		return bad()
	}
	return c.validateAdditions()
}

func (c *Collection) Board(id int) *BoardGame {
	switch id {
	case ChessID:
		return &c.Chess
	case CheckersID:
		return &c.Checkers
	}
	return nil
}
