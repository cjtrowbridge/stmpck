package app

import (
	"ebe-boilerplate/robinson"
	"testing"
)

func TestShorePickupFeedback(t *testing.T) {
	var f shoreFeedback
	pack := robinson.Inventory{Compost: 2}
	f.trackPickups(pack)
	if f.pickups[robinson.Compost].frames != 0 {
		t.Fatal("pickup on resume")
	}
	pack.Compost++
	pack.Wood = 4
	f.trackPickups(pack)
	if f.pickups[robinson.Compost].text != "+1 (3)" || f.pickups[robinson.Timber].text != "+4 (4)" {
		t.Fatal("missing simultaneous pickup")
	}
	for range 105 {
		f.trackPickups(pack)
	}
	if f.pickups[robinson.Compost].frames != 0 {
		t.Fatal("pickup persisted")
	}
}
