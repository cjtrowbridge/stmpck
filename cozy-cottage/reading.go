package cottage

import "image"

const (
	shelfWalk  = 120
	takeBook   = shelfWalk + 40
	readBook   = takeBook + shelfWalk
	returnBook = readBook + 90*60
	shelveBook = returnBook + shelfWalk
	readingEnd = shelveBook + 40 + shelfWalk
)

func (s State) hasBook() bool { return s.Reading >= takeBook && s.Reading < shelveBook }

func (s State) ReadingStatus() string {
	switch {
	case s.Reading < takeBook:
		return "Choosing a book"
	case s.Reading < readBook:
		return "Carrying a book to the chair"
	case s.Reading < returnBook:
		return "Reading in the chair"
	default:
		return "Putting the book away"
	}
}

func (s State) readingPose() (image.Point, int, bool) {
	chair := s.Location(0).Add(image.Pt(0, -4))
	shelf := s.Location(ShelfItem).Add(image.Pt(2, 5))
	n := s.Reading
	from, to := chair, shelf
	switch {
	case n < takeBook:
	case n < readBook:
		from, to = shelf, chair
		n -= takeBook
	case n < returnBook:
		return chair, s.Facing, true
	case n < shelveBook+40:
		n -= returnBook
	default:
		from, to = shelf, chair
		n -= shelveBook + 40
	}
	n = min(n, shelfWalk)
	face := 0
	if to.X < from.X {
		face = 3
	}
	at := from.Add(to.Sub(from).Mul(n).Div(shelfWalk))
	return at, face, false
}

// During the long seated interval only the page-turn animation changes.
func (s *State) TrimReadingForPaint(still bool) {
	if s.Reading == 0 {
		return
	}
	if s.Reading >= readBook && s.Reading < returnBook {
		s.Reading = readBook
		return
	}
	step := 4
	if still {
		step = 40
	}
	s.Reading = max(1, s.Reading/step*step)
}

func (p painter) bookshelf(s State) {
	q := s.Location(ShelfItem)
	x, y := q.X, q.Y
	p.oval(x, y, 10, 3, umber)
	p.poly(0x684635, x-10, y-24, x+7, y-24, x+7, y, x-10, y)
	p.poly(0x885e45, x+7, y-24, x+11, y-26, x+11, y-2, x+7, y)
	p.poly(0xbf956d, x-10, y-24, x-6, y-26, x+11, y-26, x+7, y-24)
	colors := [...]int{0x718a83, 0xb86d5c, 0xd4af6a, 0x7f7e9b, 0x92a477}
	for row := 0; row < 3; row++ {
		base := y - 17 + 7*row
		for i := 0; i < 5; i++ {
			if row == 1 && i == 1 && s.hasBook() {
				continue
			}
			bx := x - 8 + i*3
			h := 4 + (row+i)%3
			p.box(bx, base-h, 2, h, colors[(i+row)%len(colors)])
			p.box(bx, base-2, 2, 1, cream)
		}
		p.box(x-10, base, 18, 2, wood)
	}
	p.box(x-10, y-24, 2, 24, 0xa67c57)
}

func (p painter) heldBook(at image.Point, face int, open bool, t int) {
	x, y := at.X, at.Y-8
	if !open {
		if face >= 2 {
			x -= 6
		} else {
			x += 2
		}
		p.box(x, y, 5, 6, 0xc49b58)
		p.box(x+1, y+1, 4, 1, cream)
		return
	}
	p.poly(0xbc9258, x-7, y-2, x, y, x+6, y-2, x+6, y+3, x, y+5, x-7, y+2)
	p.poly(0xf5e4bf, x-6, y-3, x, y-1, x, y+3, x-6, y+1)
	p.poly(0xe3cfa4, x, y-1, x+5, y-3, x+5, y+1, x, y+3)
	if t%48 >= 45 {
		p.line(x, y+1, x+2, y-4, cream)
	}
}
