// Package opponent translates immutable STMPCK positions into engine requests.
// The game remains the authority on legal moves and adjudication.
package opponent

import (
	"blunder/engine"
	"ebe-boilerplate/internal/play"
	_ "embed"
	"fmt"
	"runtime"
	"strings"
	"sync"
)

//go:embed licenses.txt
var notices string

// Retain both MIT notices in standalone binaries even without a file system.
func init() { runtime.KeepAlive(notices) }

// Both engines deepen iteratively. Each setting caps depth and think time.
// The first complete iteration may outlast the timer on slower devices.
var limits = [...]struct{ chess, checkers, ms int }{
	{1, 1, 40}, {2, 3, 80}, {4, 6, 160}, {7, 10, 350}, {14, 20, 850},
}

var initChess = sync.OnceFunc(func() {
	engine.InitBitboards()
	loadTables()
	engine.InitZobrist()
	engine.InitEvalBitboards()
	engine.InitSearchTables()
})

// Search is called only on a nonterminal computer turn. A failed engine
// leaves the board intact so the player can retry or return to the gallery.
func Search(p play.Position, halfMoves, level int) (move play.BoardMove, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("opponent search: %v", v)
		}
	}()
	l := limits[level-1]
	if p.Checkers {
		var pieces [4]uint64
		for i, v := range p.Cells {
			if v == 0 {
				continue
			}
			k := 0
			if v < 0 {
				k++
				v = -v
			}
			if v == play.King {
				k += 2
			}
			pieces[k] |= 1 << i
		}
		player := 1
		if p.Turn < 0 {
			player = 2
		}
		packed := marcher(pieces, player, p.Chain, l.checkers, l.ms)
		return play.BoardMove{From: packed >> 8, To: packed & 255}, nil
	}
	initChess()
	// Go in the browser shares the event loop with drawing.
	if runtime.GOOS == "js" {
		l.ms = min(l.ms, 100)
	}
	var s engine.Search
	s.TT.Resize(4, engine.SearchEntrySize)
	s.Setup(fen(p, halfMoves))
	s.Timer.Setup(0, 0, int64(l.ms), 0, uint8(l.chess), ^uint64(0))
	m := s.Search()
	move.From, move.To = int(m.FromSq())^56, int(m.ToSq())^56
	if m.MoveType() == engine.Promotion {
		move.Promotion = play.Knight + int(m.Flag())
	}
	return move, nil
}

func fen(p play.Position, halfMoves int) string {
	var out strings.Builder
	for y := 0; y < 8; y++ {
		if y > 0 {
			out.WriteByte('/')
		}
		empty := 0
		for _, v := range p.Cells[8*y : 8*y+8] {
			if v == 0 {
				empty++
				continue
			}
			if empty > 0 {
				out.WriteByte('0' + byte(empty))
				empty = 0
			}
			out.WriteByte("kqrbnp PNBRQK"[6+v])
		}
		if empty > 0 {
			out.WriteByte('0' + byte(empty))
		}
	}
	if p.Turn > 0 {
		out.WriteString(" w ")
	} else {
		out.WriteString(" b ")
	}
	for i, flag := range []byte("KQkq") {
		if p.Castle&(8>>i) != 0 {
			out.WriteByte(flag)
		}
	}
	if p.Castle == 0 {
		out.WriteByte('-')
	}
	out.WriteByte(' ')
	if p.EP < 0 {
		out.WriteByte('-')
	} else {
		out.WriteByte('a' + byte(p.EP%8))
		out.WriteByte('8' - byte(p.EP/8))
	}
	fmt.Fprintf(&out, " %d 1", halfMoves)
	return out.String()
}
