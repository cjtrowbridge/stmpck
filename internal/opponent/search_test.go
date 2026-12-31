package opponent

import (
	"ebe-boilerplate/internal/play"
	"testing"
)

func TestEveryLevel(t *testing.T) {
	for _, checkers := range []bool{false, true} {
		for i, name := range play.BoardLevels {
			b := play.NewBoardGame(checkers, 1)
			if checkers {
				b.Choose(42)
				b.Choose(35)
			} else {
				b.Choose(52)
				b.Choose(36)
			}
			m, err := Search(b.Position, len(b.History), i+1)
			if err != nil || !b.ApplyReply(m) {
				t.Fatalf("%s checkers %t: %v %v", name, checkers, m, err)
			}
		}
	}
}

func TestSpecialPositions(t *testing.T) {
	b := play.NewBoardGame(true, 1)
	b.Turn = -1
	b.Cells = [64]int8{21: -play.Pawn, 28: play.Pawn, 42: play.Pawn}
	for _, to := range []int{35, 49} {
		m, err := Search(b.Position, 0, 3)
		if err != nil || m.To != to || !b.ApplyReply(m) {
			t.Fatal("forced jump", m, err)
		}
	}
	if b.Turn != 1 {
		t.Fatal("continuation failed")
	}
	b = play.NewBoardGame(false, 1)
	b.Choose(52)
	b.Choose(36)
	if got := fen(b.Position, 0); got != "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1" {
		t.Fatal(got)
	}
	b.Castle = 0
	b.EP = -1
	b.Cells = [64]int8{4: -play.King, 48: -play.Pawn, 62: play.King}
	m, err := Search(b.Position, 0, 2)
	if err != nil || m.Promotion == 0 || !b.ApplyReply(m) {
		t.Fatal("promotion", m, err)
	}
}

func TestBlunderFindsMate(t *testing.T) {
	b := play.NewBoardGame(false, 2)
	for _, i := range []int{53, 45, 12, 28, 54, 38} {
		b.Choose(i)
	}
	b.Players = 1
	m, err := Search(b.Position, 0, 3)
	if err != nil || !b.ApplyReply(m) || b.Result(b.Moves()) != "Black wins" {
		t.Fatal("missed mate", m, err)
	}
}

func TestSelfPlay(t *testing.T) {
	for _, checkers := range []bool{false, true} {
		b := play.NewBoardGame(checkers, 0)
		for i := 0; i < 48; i++ {
			if b.Result(b.Moves()) != "" {
				break
			}
			if b.Choose(b.Moves()[0].From) {
				t.Fatal("human input during self-play")
			}
			m, err := Search(b.Position, len(b.History), 2)
			if err != nil || !b.ApplyReply(m) {
				t.Fatalf("checkers %v at step %d: %v %v", checkers, i, m, err)
			}
		}
	}
}
