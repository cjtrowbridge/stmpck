package app

import (
	"ebe-boilerplate/robinson"
	"testing"
)

func TestShoreRecipeSlotsMatchInventory(t *testing.T) {
	for _, size := range [][2]int{{320, 480}, {390, 844}, {800, 360}, {800, 600}} {
		g := &Game{width: size[0], height: size[1]}
		g.games.Robinson = robinson.New()
		tile := g.inlinePack().slotRect(0)
		boundary := (g.width - g.craftSidebar()) / 2
		for tab := 0; tab <= 1; tab++ {
			g.shoreTool.tab = tab
			for _, card := range g.shoreCards() {
				if card.box.Size() != tile.Size() || card.box.Max.X > boundary || card.box.Min.X < 0 || card.box.Max.Y > g.recipeBottom() {
					t.Fatalf("%v: %s recipe at %v, inventory slot %v", size, robinson.Blueprints[card.index].Name, card.box, tile.Size())
				}
			}
		}
		if g.orderRecipeBox().Min.X < boundary {
			t.Fatal("order button overlaps grid")
		}
	}
}
