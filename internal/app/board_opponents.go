package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/opponent"
	"ebe-boilerplate/internal/play"
	"image"
	"log"
)

func (g *Game) boardSetup() bool {
	return g.setup && !g.resumeMenu && g.games.Board(g.Selected) != nil
}

func (g *Game) boardOption(level bool, i int) image.Rectangle {
	n := 3
	h := min(66, max(30, (g.height-menu.Header-128)/2))
	y := menu.Header + 28
	if level {
		n = len(play.BoardLevels)
		y += h + 34
	}
	return image.Rect(i*g.width/n+3, y, (i+1)*g.width/n-3, y+h)
}

type boardAnswer struct {
	move play.BoardMove
	err  error
}

type boardSearch struct {
	done          chan boardAnswer
	stale, failed bool
}

// Let an interrupted bounded search finish, but never play its answer.
// The buffered channel permits exit even if this game is never opened again.
func (g *Game) cancelBoardSearch() {
	g.boardJob.stale = true
	g.boardJob.failed = false
	g.aiClock = 0
}

func (g *Game) tickBoard(b *play.BoardGame) bool {
	job := &g.boardJob
	if job.done != nil {
		select {
		case answer := <-job.done:
			job.done = nil
			if job.stale {
				return false
			}
			if answer.err != nil || !b.ApplyReply(answer.move) {
				log.Printf("Board opponent failed: move %v, error %v", answer.move, answer.err)
				job.failed = true
				return false
			}
			return true
		default:
			return false
		}
	}
	if job.failed || !b.ComputerTurn() {
		return false
	}
	g.aiClock++
	delay := 24
	if b.Players == 0 {
		delay = 48
	}
	if g.aiClock < delay {
		return false
	}
	g.aiClock = 0
	if b.Result(b.Moves()) != "" {
		return false
	}
	pos, half, level := b.Position, len(b.History), b.Difficulty
	done := make(chan boardAnswer, 1)
	*job = boardSearch{done: done}
	go func() {
		move, err := opponent.Search(pos, half, level)
		done <- boardAnswer{move, err}
	}()
	return false
}
