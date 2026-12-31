package play

// Squares run from a8 to h1. Positive pieces move first, toward row zero.
const (
	Pawn = iota + 1
	Knight
	Bishop
	Rook
	Queen
	King
)

type Position struct {
	Cells     [64]int8
	Turn      int
	Checkers  bool
	Castle    uint8 // a8, h8, a1, h1
	EP, Chain int
}

type BoardGame struct {
	Position
	Local             bool
	Selected, Promote int
	LastFrom, LastTo  int
	History           []Position
}

func NewBoardGame(checkers, local bool) BoardGame {
	b := BoardGame{Position: Position{Turn: 1, Checkers: checkers, EP: -1, Chain: -1}, Local: local, Selected: -1, Promote: -1, LastFrom: -1, LastTo: -1}
	if checkers {
		for i := 0; i < 24; i++ {
			if (i/8+i%8)%2 == 1 {
				b.Cells[i] = -Pawn
				b.Cells[63-i] = Pawn
			}
		}
	} else {
		b.Castle = 15
		for i, p := range []int8{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook} {
			b.Cells[i], b.Cells[8+i], b.Cells[48+i], b.Cells[56+i] = -p, -Pawn, Pawn, p
		}
	}
	return b
}

type BoardMove struct{ From, To, Promotion int }

func square(i, dx, dy int) int {
	x, y := i%8+dx, i/8+dy
	if x < 0 || x >= 8 || y < 0 || y >= 8 {
		return -1
	}
	return y*8 + x
}

var directions = [8][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}}
var leaps = [8][2]int{{1, 2}, {1, -2}, {-1, 2}, {-1, -2}, {2, 1}, {2, -1}, {-2, 1}, {-2, -1}}

func (p *Position) attacked(i, side int) bool {
	for _, d := range leaps {
		if j := square(i, d[0], d[1]); j >= 0 && int(p.Cells[j])*side == -Knight {
			return true
		}
	}
	for k, d := range directions {
		for n := 1; ; n++ {
			j := square(i, n*d[0], n*d[1])
			if j < 0 {
				break
			}
			v := -int(p.Cells[j]) * side
			if v == 0 {
				continue
			}
			if v == Queen || k < 4 && v == Bishop || k >= 4 && v == Rook || n == 1 && (v == King || v == Pawn && k < 4 && d[1] == -side) {
				return true
			}
			break
		}
	}
	return false
}
func (p *Position) InCheck(side int) bool {
	if !p.Checkers {
		for i, v := range p.Cells {
			if int(v) == side*King {
				return p.attacked(i, side)
			}
		}
	}
	return false
}

func (p *Position) Moves() []BoardMove {
	if p.Checkers {
		return p.draughts()
	}
	var moves []BoardMove
	for i, v := range p.Cells {
		a := int(v) * p.Turn
		if a <= 0 {
			continue
		}
		add := func(j int) {
			if j < 0 || int(p.Cells[j])*p.Turn > 0 {
				return
			}
			m := BoardMove{i, j, 0}
			next := p.after(m)
			if next.InCheck(p.Turn) {
				return
			}
			if a == Pawn && (j < 8 || j >= 56) {
				for piece := Queen; piece >= Knight; piece-- {
					m.Promotion = piece
					moves = append(moves, m)
				}
			} else {
				moves = append(moves, m)
			}
		}
		switch a {
		case Pawn:
			dy := -p.Turn
			if j := square(i, 0, dy); j >= 0 && p.Cells[j] == 0 {
				add(j)
				if i/8 == 6 && dy < 0 || i/8 == 1 && dy > 0 {
					if p.Cells[j+8*dy] == 0 {
						add(j + 8*dy)
					}
				}
			}
			for _, dx := range []int{-1, 1} {
				if j := square(i, dx, dy); j >= 0 && (p.Cells[j] != 0 || j == p.EP) {
					add(j)
				}
			}
		case Knight:
			for _, d := range leaps {
				add(square(i, d[0], d[1]))
			}
		case King:
			for _, d := range directions {
				add(square(i, d[0], d[1]))
			}
			if p.Castle != 0 && (i == 4 || i == 60) && !p.attacked(i, p.Turn) {
				for _, s := range []int{-1, 1} {
					r := i + 3
					if s < 0 {
						r = i - 4
					}
					if p.Castle&corner(r) != 0 && p.Cells[i+s] == 0 && p.Cells[i+2*s] == 0 && (s > 0 || p.Cells[i-3] == 0) && !p.attacked(i+s, p.Turn) {
						add(i + 2*s)
					}
				}
			}
		default:
			for k, d := range directions {
				if a == Rook && k < 4 || a == Bishop && k >= 4 {
					continue
				}
				for j := square(i, d[0], d[1]); j >= 0; j = square(j, d[0], d[1]) {
					add(j)
					if p.Cells[j] != 0 {
						break
					}
				}
			}
		}
	}
	return moves
}

func corner(i int) uint8 {
	switch i {
	case 0:
		return 1
	case 7:
		return 2
	case 56:
		return 4
	case 63:
		return 8
	}
	return 0
}

func (p *Position) draughts() []BoardMove {
	var quiet, jumps []BoardMove
	for i, v := range p.Cells {
		if int(v)*p.Turn <= 0 || p.Chain >= 0 && i != p.Chain {
			continue
		}
		for _, d := range directions[:4] {
			if int(v)*p.Turn == Pawn && d[1] == p.Turn {
				continue
			}
			j := square(i, d[0], d[1])
			if j < 0 {
				continue
			}
			if p.Cells[j] == 0 && p.Chain < 0 {
				quiet = append(quiet, BoardMove{i, j, 0})
			}
			if int(p.Cells[j])*p.Turn < 0 {
				if t := square(j, d[0], d[1]); t >= 0 && p.Cells[t] == 0 {
					jumps = append(jumps, BoardMove{i, t, 0})
				}
			}
		}
	}
	if len(jumps) > 0 {
		return jumps
	}
	return quiet
}

func (p Position) after(m BoardMove) Position {
	i, j := m.From, m.To
	piece := int(p.Cells[i]) * p.Turn
	p.Cells[i], p.Cells[j] = 0, p.Cells[i]
	if p.Checkers {
		p.Chain = -1
		jump := abs(i/8-j/8) == 2
		if jump {
			p.Cells[(i+j)/2] = 0
		}
		if piece == Pawn && (j < 8 || j >= 56) {
			p.Cells[j] = int8(King * p.Turn)
		} else if jump {
			p.Chain = j
			if len(p.draughts()) > 0 {
				return p
			}
			p.Chain = -1
		}
	} else {
		p.Castle &^= corner(i) | corner(j)
		if piece == King {
			p.Castle &^= corner(i-4) | corner(i+3)
			if abs(i-j) == 2 {
				r := i + 3
				if j < i {
					r = i - 4
				}
				p.Cells[(i+j)/2], p.Cells[r] = p.Cells[r], 0
			}
		}
		ep := p.EP
		p.EP = -1
		if piece == Pawn {
			if j == ep {
				p.Cells[j+8*p.Turn] = 0
			}
			if abs(i-j) == 16 {
				p.EP = (i + j) / 2
			}
			if m.Promotion != 0 {
				p.Cells[j] = int8(m.Promotion * p.Turn)
			}
		}
	}
	p.Turn = -p.Turn
	return p
}

// Repetition ignores an en passant target when no legal capture exists.
func (p Position) repetitionKey(moves []BoardMove) Position {
	if p.EP >= 0 {
		for _, m := range moves {
			if m.To == p.EP && int(p.Cells[m.From])*p.Turn == Pawn {
				return p
			}
		}
		p.EP = -1
	}
	return p
}
func (b *BoardGame) Result(moves []BoardMove) string {
	if len(moves) == 0 {
		if !b.Checkers && !b.InCheck(b.Turn) {
			return "Stalemate"
		}
		if b.Turn == 1 {
			return "Black wins"
		}
		if b.Checkers {
			return "Red wins"
		}
		return "White wins"
	}
	if b.Chain >= 0 {
		return ""
	}
	if len(b.History) >= 100 || b.Checkers && len(b.History) >= 80 {
		return "Draw"
	}
	if len(b.History) >= 4 {
		key := b.repetitionKey(moves)
		seen := 0
		for _, p := range b.History {
			if p == key {
				seen++
				if seen == 2 {
					return "Repetition draw"
				}
			}
		}
	}
	if !b.Checkers {
		minors, colors := 0, 0
		for i, v := range b.Cells {
			switch abs(int(v)) {
			case Pawn, Queen, Rook:
				return ""
			case Bishop:
				minors++
				colors |= 1 << ((i/8 + i%8) % 2)
			case Knight:
				minors++
				colors = 3
			}
		}
		if minors <= 1 || colors != 3 {
			return "Draw"
		}
	}
	return ""
}

func (b *BoardGame) move(m BoardMove, moves []BoardMove) {
	if abs(int(b.Cells[m.From])) == Pawn || b.Cells[m.To] != 0 || b.Checkers && abs(m.From/8-m.To/8) == 2 {
		b.History = nil
	} else {
		b.History = append(b.History, b.repetitionKey(moves))
	}
	b.Position = b.after(m)
	b.LastFrom, b.LastTo = m.From, m.To
	b.Selected, b.Promote = b.Chain, -1
}
func (b *BoardGame) Choose(i int) bool {
	if i < 0 || i >= 64 || !b.Local && b.Turn < 0 {
		return false
	}
	moves := b.Moves()
	if b.Result(moves) != "" {
		return false
	}
	for _, m := range moves {
		if m.From != b.Selected {
			continue
		}
		if b.Promote >= 0 {
			if m.To != b.Promote || m.Promotion != Queen-i%8/2 {
				continue
			}
		} else if m.To != i {
			continue
		} else if m.Promotion != 0 {
			b.Promote = i
			return true
		}
		b.move(m, moves)
		return true
	}
	if b.Chain >= 0 {
		return false
	}
	if i != b.Selected {
		for _, m := range moves {
			if m.From == i {
				b.Selected = i
				return true
			}
		}
	}
	b.Selected = -1
	return true
}

// Evaluate material and central control after the opponent's best immediate reply.
func (p Position) value() int {
	score := 0
	for i, v := range p.Cells {
		if v == 0 {
			continue
		}
		side := 1
		if v < 0 {
			side = -1
		}
		piece := abs(int(v))
		value := [7]int{0, 100, 320, 330, 500, 900, 0}[piece]
		if p.Checkers && piece == King {
			value = 185
		}
		if piece != King {
			value += 14 - abs(2*(i%8)-7) - abs(2*(i/8)-7)
		}
		if piece == Pawn {
			value += side * (7 - 2*(i/8))
		}
		score += side * value
	}
	return score
}

func (b *BoardGame) Computer() bool {
	if b.Local || b.Turn > 0 {
		return false
	}
	moves := b.Moves()
	if b.Result(moves) != "" {
		return false
	}
	best, low := moves[0], 1000000
	for _, m := range moves {
		next := b.after(m)
		replies := next.Moves()
		score := -100000
		if len(replies) == 0 && !next.Checkers && !next.InCheck(next.Turn) {
			score = 0
		}
		for _, r := range replies {
			val := next.after(r).value()
			if next.Turn < 0 {
				score = val
				break
			}
			score = max(score, val)
			if score >= low {
				break
			}
		}
		if score < low {
			low, best = score, m
		}
	}
	b.move(best, moves)
	return true
}

func (b *BoardGame) valid(checkers bool) bool {
	if b.Checkers != checkers || (b.Turn != 1 && b.Turn != -1) || b.EP < -1 || b.EP >= 64 || b.Castle > 15 || b.Chain < -1 || b.Chain >= 64 || len(b.History) > 100 {
		return false
	}
	for _, i := range []int{b.LastFrom, b.LastTo, b.Selected, b.Promote} {
		if i < -1 || i >= 64 {
			return false
		}
	}
	var white, black int
	for i, v := range b.Cells {
		if v == 0 {
			continue
		}
		piece := abs(int(v))
		if piece > King {
			return false
		}
		if checkers {
			if (i/8+i%8)%2 != 1 || piece != King && piece != Pawn || v == Pawn && i < 8 || v == -Pawn && i >= 56 {
				return false
			}
		} else if piece == Pawn && (i < 8 || i >= 56) {
			return false
		}
		if v == King {
			white++
		} else if v == -King {
			black++
		}
	}
	if checkers {
		if b.Castle != 0 || b.EP != -1 || b.Promote != -1 || b.Chain >= 0 && (b.Selected != b.Chain || len(b.Moves()) == 0) {
			return false
		}
	} else {
		if white != 1 || black != 1 || b.Chain != -1 || b.InCheck(-b.Turn) {
			return false
		}
		if b.EP >= 0 && (b.EP/8 != (7-3*b.Turn)/2 || b.Cells[b.EP] != 0 || int(b.Cells[b.EP+8*b.Turn]) != -b.Turn) {
			return false
		}
		for _, r := range []int{0, 7, 56, 63} {
			side := -1
			if r >= 56 {
				side = 1
			}
			if b.Castle&corner(r) != 0 && (int(b.Cells[r]) != side*Rook || int(b.Cells[r/8*8+4]) != side*King) {
				return false
			}
		}
	}
	if b.Selected < 0 {
		return b.Promote < 0
	}
	for _, m := range b.Moves() {
		if m.From == b.Selected && (b.Promote < 0 || m.To == b.Promote && m.Promotion != 0) {
			return true
		}
	}
	return false
}
