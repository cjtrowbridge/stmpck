package play

import (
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
		if restore.Robinson != want {
			t.Fatalf("resume diverged at demo turn %d", phase)
		}
	}
	games.Robinson.Crab = robinson.Cells
	data, _ := games.Encode()
	if _, err := Decode(data); err == nil {
		t.Fatal("out-of-board creature accepted")
	}
}
