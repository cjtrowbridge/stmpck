package play

import (
	"reflect"
	"testing"
)

func perft(p Position, depth int) int {
	if depth == 0 {
		return 1
	}
	n := 0
	for _, m := range p.Moves() {
		n += perft(p.after(m), depth-1)
	}
	return n
}
func TestBoardOpenings(t *testing.T) {
	for _, test := range []struct {
		checkers bool
		counts   []int
	}{{false, []int{20, 400, 8902, 197281}}, {true, []int{7, 49, 302, 1469}}} {
		b := NewBoardGame(test.checkers, 2)
		for i, n := range test.counts {
			if got := perft(b.Position, i+1); got != n {
				t.Fatalf("checkers %v depth %d got %d want %d", test.checkers, i+1, got, n)
			}
		}
	}
}
func playLine(t *testing.T, b *BoardGame, line ...int) {
	t.Helper()
	for _, i := range line {
		if !b.Choose(i) || !b.valid(b.Checkers) {
			t.Fatalf("square %d %+v", i, b)
		}
	}
}
func TestChessSpecialMoves(t *testing.T) {
	b := NewBoardGame(false, 2)
	playLine(t, &b, 52, 36, 8, 16, 36, 28, 11, 27, 28, 19)
	if b.Cells[27] != 0 || b.Cells[19] != Pawn {
		t.Fatal("en passant")
	}
	b = NewBoardGame(false, 2)
	playLine(t, &b, 52, 36, 12, 28, 62, 45, 1, 18, 61, 34, 6, 21, 60, 62)
	if b.Cells[61] != Rook || b.Cells[62] != King || b.Castle != 3 {
		t.Fatal("castle")
	}
	b = NewBoardGame(false, 2)
	b.Castle = 0
	b.Cells = [64]int8{4: -King, 8: Pawn, 60: King}
	playLine(t, &b, 8, 0)
	if b.Promote != 0 {
		t.Fatal("missing promotion choice")
	}
	b = resumeBoard(t, b)
	playLine(t, &b, 38)
	if b.Cells[0] != Knight || b.Result(b.Moves()) != "Draw" {
		t.Fatal("knight promotion")
	}
	b.Cells = [64]int8{0: -King, 10: Queen, 18: King}
	if b.Result(b.Moves()) != "Stalemate" {
		t.Fatal("stalemate")
	}
	b = NewBoardGame(false, 2)
	for range 2 {
		playLine(t, &b, 62, 45, 6, 21, 45, 62, 21, 6)
	}
	if b.Result(b.Moves()) != "Repetition draw" {
		t.Fatal("repetition")
	}
}
func resumeBoard(t *testing.T, b BoardGame) BoardGame {
	t.Helper()
	c := NewCollection()
	id := ChessID
	if b.Checkers {
		id = CheckersID
	}
	c.Ready[id] = true
	*c.Board(id) = b
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Decode(data)
	if err != nil || !reflect.DeepEqual(*restored.Board(id), b) {
		t.Fatal("resume", err)
	}
	return *restored.Board(id)
}
func TestForcedJumps(t *testing.T) {
	b := NewBoardGame(true, 2)
	b.Cells = [64]int8{42: Pawn, 46: Pawn, 35: -Pawn, 21: -Pawn}
	playLine(t, &b, 46)
	if b.Selected != -1 {
		t.Fatal("quiet move allowed")
	}
	playLine(t, &b, 42, 28)
	if b.Chain != 28 || b.Choose(46) {
		t.Fatal("must continue")
	}
	b = resumeBoard(t, b)
	playLine(t, &b, 14)
	if b.Cells[21] != 0 || b.Cells[35] != 0 || b.Result(b.Moves()) != "Red wins" {
		t.Fatal("jump result")
	}
	b = NewBoardGame(true, 2)
	b.Cells = [64]int8{17: Pawn, 10: -Pawn, 12: -Pawn}
	playLine(t, &b, 17, 3)
	if b.Cells[3] != King || b.Turn != -1 || b.Chain >= 0 {
		t.Fatal("crowning ends turn")
	}
}
func TestBoardComputerAndDemos(t *testing.T) {
	for _, checkers := range []bool{false, true} {
		b := NewBoardGame(checkers, 1)
		m := b.Moves()[0]
		playLine(t, &b, m.From, m.To)
		b = resumeBoard(t, b)
		if b.Choose(0) || b.ApplyReply(BoardMove{}) || !b.ApplyReply(b.Moves()[0]) || b.Turn != 1 || !b.valid(checkers) {
			t.Fatal("reply")
		}
		b.Cells[4] = 99
		if b.valid(checkers) {
			t.Fatal("invalid piece accepted")
		}
	}
	c := NewDemonstrations()
	for i := 1; i <= 595; i++ {
		c.Demonstrate(i)
	}
	if c.Chess.Result(c.Chess.Moves()) != "White wins" || c.Checkers.LastTo != 30 {
		t.Fatal("demo", c.Chess.LastTo, c.Checkers.LastTo)
	}
}

func TestBoardDifficultySave(t *testing.T) {
	c := NewCollection()
	c.New(ChessID, 0, 0)
	c.New(CheckersID, 1, 0)
	c.Chess.Difficulty = 1
	c.Checkers.Difficulty = 5
	restore := func() {
		data, err := c.Encode()
		if err != nil {
			t.Fatal(err)
		}
		c, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
	}
	restore()
	if c.Chess.Difficulty != 1 || c.Checkers.Difficulty != 5 {
		t.Fatal("levels not preserved independently")
	}
	if c.Chess.Players != 0 || c.Checkers.Players != 1 {
		t.Fatal("players")
	}
	c.Chess.Difficulty = 0
	c.Checkers.Difficulty = 0
	c.Checkers.LegacyLocal = true
	restore()
	if c.Chess.Players != 1 || c.Checkers.Players != 2 || c.Chess.Difficulty != Medium {
		t.Fatal("legacy level")
	}
	c.Checkers.Difficulty = 6
	if c.Validate() == nil {
		t.Fatal("invalid level")
	}
}
