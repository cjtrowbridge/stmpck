package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"math"
	"testing"
	"time"
)

func TestNewGameGestures(t *testing.T) {
	for _, size := range [][2]int{{360, 720}, {720, 360}} {
		g := &Game{width: size[0], height: size[1], State: menu.New(), games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
		g.galleryOrder = g.Order()
		for i := range play.Boards {
			g.Open(play.PachinkoID)
			if g.resumeMenu {
				g.option = 1
				g.startGame()
			}
			x, y, w, h := g.boardChoice(i)
			g.playTap(x+w/2, y+h/2)
			if g.setup || g.games.Pachinko.Board != i {
				t.Fatal("board", i)
			}
			bx, by, bw, bh := g.gameRect()
			g.sx, g.sy = bx+bw/4, by+bh/2
			g.expansionSwipe(bx+bw*.75, g.sy)
			if p := g.games.Pachinko; len(p.Balls) != 1 || math.Abs(p.Balls[0].X-75) > 1e-8 {
				t.Fatal(p)
			}
			g.Back()
		}
		g.Open(play.Connect3ID)
		g.startGame()
		bx, by, w, _ := g.gameRect()
		c := &g.games.Connect3
		a, b, _ := c.Move()
		point := func(i int) (float64, float64) { return bx + (float64(i%8)+.5)*w/8, by + (float64(i/8)+.5)*w/8 }
		g.playTap(point(a))
		before := *c
		for set := range iconSets {
			x, y, w, h := g.iconChoice(set)
			if h > 0 {
				g.playTap(x+w/2, y+h/2)
				if g.icons != set || *c != before {
					t.Fatal("palette strip", set)
				}
			}
		}
		for range iconSets {
			g.gameAction(2)
			if *c != before {
				t.Fatal("palette changed game")
			}
		}
		g.playTap(point(b))
		for i := 0; i < 600 && c.Phase != play.Ready3; i++ {
			g.updateExpansion()
		}
		if c.Total == 0 || g.cues.enabled {
			t.Fatal("tap or default sound")
		}
		a, b, _ = c.Move()
		g.sx, g.sy = point(a)
		g.expansionSwipe(point(b))
		if c.Phase != play.Swapping {
			t.Fatal("swipe")
		}
		g.Back()
		g.Open(play.Connect3ID)
		g.startGame()
		if !g.paused || c.Phase != play.Swapping {
			t.Fatal("resume")
		}
	}
}
func TestCueSamples(t *testing.T) {
	for i := range (gameCues{}).players {
		data := cuePCM(i)
		if len(data)%4 != 0 || len(data) < 400 || len(data) > 44100 {
			t.Fatal(i, len(data))
		}
		audible := false
		for j := 0; j < len(data); j += 4 {
			if data[j] != data[j+2] || data[j+1] != data[j+3] {
				t.Fatal("channels", i)
			}
			audible = audible || data[j+1] != 0
		}
		if !audible {
			t.Fatal(i)
		}
	}
}

func TestClassicControls(t *testing.T) {
	for _, size := range [][2]int{{360, 720}, {720, 360}} {
		for _, id := range []int{play.ChessID, play.CheckersID} {
			g := &Game{width: size[0], height: size[1], State: menu.New(), games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
			g.galleryOrder = g.Order()
			g.Open(id)
			g.direction(2)
			g.confirmGame()
			b := g.games.Board(id)
			if b.Players != 2 || g.paused || g.setup {
				t.Fatal("local start")
			}
			x, y, w, h := g.gameRect()
			if w != h {
				t.Fatal("board shape")
			}
			m := b.Moves()[0]
			g.playTap(x+(float64(m.From%8)+.5)*w/8, y+(float64(m.From/8)+.5)*w/8)
			if b.Selected != m.From {
				t.Fatal("tap", id, b.Selected)
			}
			g.Back()
			g.Open(id)
			g.confirmGame()
			if g.paused || g.setup || b.Selected != m.From {
				t.Fatal("resume")
			}
			for range m.To % 8 {
				g.direction(2)
			}
			for range m.To / 8 {
				g.direction(3)
			}
			g.confirmGame()
			if b.LastTo != m.To || b.Turn != -1 || g.updateExpansion() {
				t.Fatal("local move", id, g.cursor, m)
			}
			g.gameAction(1)
			g.confirmGame()
			g.direction(0)
			g.confirmGame()
			if b.Players != 1 || b.Turn != 1 {
				t.Fatal("computer restart")
			}
			g.cursor = m.From
			g.confirmGame()
			g.cursor = m.To
			g.confirmGame()
			for until := time.Now().Add(4 * time.Second); b.Turn < 0 && time.Now().Before(until); {
				time.Sleep(time.Millisecond)
				g.updateExpansion()
			}
			if b.Turn != 1 || b.LastFrom == m.From {
				t.Fatal("computer reply")
			}
		}
	}
}

func TestDifficultyAndInterruptedSearch(t *testing.T) {
	g := &Game{width: 360, height: 720, State: menu.New(), games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
	g.galleryOrder = g.Order()
	g.Open(play.ChessID)
	if g.option != 1 || g.boardLevel != play.Medium {
		t.Fatal("default")
	}
	for i := 0; i < 5; i++ {
		r := g.boardOption(true, i)
		g.playTap(float64(r.Min.X+10), float64(r.Min.Y+10))
		if g.boardLevel != i+1 {
			t.Fatal("tap", i)
		}
	}
	g.confirmGame()
	b := &g.games.Chess
	if b.Players != 1 || b.Difficulty != 5 {
		t.Fatal("expert")
	}
	g.gameAction(3)
	if b.Difficulty != 5 {
		t.Fatal("upper limit")
	}
	b.Choose(52)
	b.Choose(36)
	before := b.Position
	for _, interrupt := range []func(){func() { g.gameAction(2) }, func() { g.gameAction(0); g.gameAction(0) }, func() { g.Back(); g.Open(play.ChessID); g.confirmGame() }} {
		done := make(chan boardAnswer, 1)
		g.boardJob = boardSearch{done: done}
		interrupt()
		done <- boardAnswer{move: b.Moves()[0]}
		if g.tickBoard(b) || b.Position != before {
			t.Fatal("stale answer")
		}
	}
	if b.Difficulty != 4 {
		t.Fatal("difficulty change lost")
	}
	for range 6 {
		g.gameAction(2)
	}
	if b.Difficulty != 1 {
		t.Fatal("lower limit")
	}
}

func TestZeroPlayerControls(t *testing.T) {
	for _, id := range []int{play.ChessID, play.CheckersID} {
		g := &Game{width: 360, height: 720, State: menu.New(), games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
		g.galleryOrder = g.Order()
		g.Open(id)
		r := g.boardOption(false, 0)
		g.playTap(float64(r.Min.X+10), float64(r.Min.Y+10))
		g.direction(3)
		g.direction(0)
		g.confirmGame()
		b := g.games.Board(id)
		if b.Players != 0 || b.Difficulty != 2 {
			t.Fatal("watch mode setup")
		}
		for i := 0; i < 2; i++ {
			before := b.Turn
			for until := time.Now().Add(6 * time.Second); b.Turn == before && time.Now().Before(until); {
				g.updateExpansion()
				time.Sleep(time.Millisecond)
			}
			if b.Turn == before {
				t.Fatal("missing reply", id, i)
			}
		}
		g.Back()
		g.loadGames()
		if b.Players != 0 || b.Difficulty != 2 || b.LastTo < 0 {
			t.Fatal("self-play save")
		}
	}
}

func TestBoardSearchFailureAndEnd(t *testing.T) {
	g := &Game{State: menu.New(), games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
	g.Selected = play.CheckersID
	g.games.New(g.Selected, 0, 42)
	b := &g.games.Checkers
	before := b.Position
	done := make(chan boardAnswer, 1)
	done <- boardAnswer{move: play.BoardMove{From: 0, To: 63}}
	g.boardJob.done = done
	if g.tickBoard(b) || !g.boardJob.failed || b.Position != before {
		t.Fatal("invalid reply changed board")
	}
	g.gameAction(2)
	if g.boardJob.failed || b.Difficulty != play.Medium {
		t.Fatal("retry changed level")
	}
	b.Cells = [64]int8{1: -play.King}
	for range 130 {
		if g.tickBoard(b) || g.boardJob.done != nil {
			t.Fatal("restarted completed match")
		}
	}
}
