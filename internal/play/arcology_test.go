package play

import (
	"ebe-boilerplate/arcology"
	"encoding/json"
	"testing"
)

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

func TestResumePreBudgetSettlement(t *testing.T) {
	c := NewCollection()
	c.New(ArcologyID, 1, 1)
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]json.RawMessage
	if err = json.Unmarshal(data, &obj); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"Arcology", "Rival"} {
		var town map[string]json.RawMessage
		if err = json.Unmarshal(obj[key], &town); err != nil {
			t.Fatal(err)
		}
		delete(town, "BudgetVersion")
		delete(town, "Capital")
		town["Cash"] = json.RawMessage("89")
		obj[key], _ = json.Marshal(town)
	}
	data, _ = json.Marshal(obj)
	saved, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*arcology.Settlement{&saved.Arcology, &saved.Rival} {
		if !s.Build(arcology.Founding-1, arcology.Apartment) || s.Cash != 77 {
			t.Fatal("legacy funding", s)
		}
	}
}

func TestResumeSplitTreasury(t *testing.T) {
	c := NewCollection()
	c.New(ArcologyID, 1, 1)
	data, _ := c.Encode()
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"Arcology", "Rival"} {
		var town map[string]json.RawMessage
		if err := json.Unmarshal(obj[k], &town); err != nil {
			t.Fatal(err)
		}
		town["Cash"] = json.RawMessage("150000")
		town["Capital"] = json.RawMessage("3000000")
		obj[k], _ = json.Marshal(town)
	}
	data, _ = json.Marshal(obj)
	for i := 0; i < 2; i++ {
		loaded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Arcology.Cash != 3150000 || loaded.Rival.Cash != 3150000 {
			t.Fatal("combined cash", loaded.Arcology.Cash, loaded.Rival.Cash)
		}
		data, _ = loaded.Encode()
	}
}
