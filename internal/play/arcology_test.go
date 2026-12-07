package play

import "testing"

func TestArcologyResumeBothCharters(t *testing.T) {
	for option := 0; option < 2; option++ {
		c := NewCollection()
		c.New(ArcologyID, option, 1)
		for i := 0; i < 4; i++ {
			c.Arcology.RivalDay()
			c.Rival.RivalDay()
		}
		data, err := c.Encode()
		if err != nil {
			t.Fatal(err)
		}
		saved, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		other, err := saved.Encode()
		if err != nil || string(data) != string(other) {
			t.Fatal("resume changed settlement")
		}
		if saved.Arcology.Coop == saved.Rival.Coop {
			t.Fatal("duplicate charters")
		}
	}
}
