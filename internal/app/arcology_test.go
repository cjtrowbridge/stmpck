package app

import (
	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"testing"
)

func TestArcologyFoundingInput(t *testing.T) {
	for charter := 0; charter < 2; charter++ {
		g := &Game{width: 393, height: 812, store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
		g.Selected = play.ArcologyID
		g.prepareNewGame()
		if g.optionCount() != 2 {
			t.Fatal("missing charter")
		}
		g.option = charter
		g.confirmGame()
		x, y, w, h := g.gameRect()
		tap := func(i int) {
			g.playTap(x+w*(arcLeft+(float64(i%4)+.5)*arcWidth/4), y+h*(arcTop+(float64(i/4)+.5)*arcHeight/5))
		}
		g.gameAction(2)
		tap(9)
		g.gameAction(2)
		if charter == 0 {
			tap(15)
			tap(15)
			g.gameAction(2)
		}
		g.gameAction(3)
		if g.games.Arcology.Last.Imported != 1 || g.games.Arcology.Last.Served != 1 {
			t.Fatal("first shipment", g.games.Arcology)
		}
		tap(0)
		g.gameAction(2)
		tap(13)
		g.gameAction(2)
		g.gameAction(3)
		if !g.games.Arcology.Harvested || g.games.Arcology.Last.Exported <= 0 || g.games.Rival.Day != 2 {
			t.Fatal("harvest or rival")
		}
		tap(9)
		if g.games.Arcology.Rooms[g.cursor] != arcology.Apartment {
			t.Fatal("resident inspection")
		}
		g.pauseGame()
		g.gameAction(3)
		if g.games.Arcology.Day != 2 {
			t.Fatal("day advanced while paused")
		}
		loaded, err := g.store.Load()
		if err != nil || loaded.Arcology.Day != 2 || !loaded.Arcology.Export {
			t.Fatal("resume from storage", err)
		}
	}
}
