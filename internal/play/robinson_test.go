package play

import (
	"reflect"
	"testing"

	"ebe-boilerplate/robinson"
)

func TestRobinsonResumeAtTurnBoundaries(t *testing.T) {
	games := NewCollection()
	games.New(RobinsonID, 0, 1)
	for phase := 1; phase <= 13; phase++ {
		games.Robinson.Demonstrate(phase)
		data, err := games.Encode()
		if err != nil {
			t.Fatal(err)
		}
		restore, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		want := games.Robinson
		want.Apply(want.Player, "Wait")
		restore.Robinson.Apply(restore.Robinson.Player, "Wait")
		if !reflect.DeepEqual(restore.Robinson, want) {
			t.Fatalf("resume diverged at demo turn %d", phase)
		}
	}
	games.Robinson.Crab = robinson.BeachWidth * robinson.BeachRows
	data, _ := games.Encode()
	if _, err := Decode(data); err == nil {
		t.Fatal("out-of-board creature accepted")
	}
}

func TestFirstDraftCampMigration(t *testing.T) {
	data := []byte(`{"Version":1,"Ready":[false,false,false,false,false,false,false,false,false,false,false,false,false,false,false,false,false,false,true],"Robinson":{"Player":16,"Crab":17,"Rat":43,"Track":10,"Box":17,"Pile":-1,"Tree":-1,"RatBite":23,"Hearts":2,"Turn":27,"Fence":[false,false,false,false,false,false,false,false,false,true],"Wood":1,"Complete":true}}`)
	c, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	s := c.Robinson
	if s.Player != 20 || s.Crab != 21 || s.Track != 12 || s.Rat != 100 || s.Box != 21 || s.RatBite != 29 || !s.Fence[11] || !s.Complete || s.Wood != 1 || s.WaveDue != 28 {
		t.Fatalf("migration: %+v", s)
	}
	encoded, _ := c.Encode()
	again, err := Decode(encoded)
	if err != nil || !reflect.DeepEqual(again.Robinson, s) {
		t.Fatal("repeat load changed camp", err)
	}
}
