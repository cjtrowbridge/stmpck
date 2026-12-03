package play

import (
	"ebe-boilerplate/salvagecorps"
	"testing"
)

func TestSalvageResumeAndOlderCatalog(t *testing.T) {
	c, err := Decode([]byte(`{"Version":1,"Ready":[false],"Plays":[7]}`))
	if err != nil || c.Ready[SalvageID] || c.Plays[MergeID] != 7 {
		t.Fatal("older collection", err)
	}
	c.New(SalvageID, 0, 739)
	y := &c.Salvage
	ship := salvagecorps.Site{X: -2, Y: 3, Slot: salvagecorps.Stealth}
	y.Enter(ship)
	y.Use(salvagecorps.Object{Kind: "bench"}, 0)
	y.Move(1, -1)
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := Decode(data)
	if err != nil || saved.Salvage.Home == nil || *saved.Salvage.Home != ship || saved.Salvage.Cabin != y.Cabin || saved.Plays[MergeID] != 7 {
		t.Fatal("boarded workshop lost", err)
	}
	y.Sorted = 3
	y.FeedTicks = 40
	data, _ = c.Encode()
	if _, err = Decode(data); err == nil {
		t.Fatal("invalid feeder accepted")
	}
}
