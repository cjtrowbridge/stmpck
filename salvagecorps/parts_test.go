package salvagecorps

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestInstalledCatalog(t *testing.T) {
	data, err := os.ReadFile("EQUIPMENT.md")
	if err != nil {
		t.Fatal(err)
	}
	required := map[string]bool{}
	catalog := map[string][]string{}
	common := false
	machine := ""
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "## ") {
			common = strings.Contains(line, "on every ship")
			machine = ""
			continue
		}
		if strings.HasPrefix(line, "- **") {
			machine = strings.Split(line, "**")[1]
			if common {
				required[machine] = true
			}
		}
		if strings.HasPrefix(line, "  - **") && machine != "" {
			catalog[machine] = append(catalog[machine], strings.Split(line, "**")[1])
		}
	}
	if len(required) != 17 {
		t.Fatal("unexpected common inventory", required)
	}
	for machine, parts := range installedParts {
		var names []string
		for _, part := range parts {
			names = append(names, part.Name)
		}
		if !reflect.DeepEqual(names, catalog[machine]) {
			t.Errorf("%s component list differs from catalogue", machine)
		}
	}
	for slot, d := range decks {
		machines := map[string]bool{}
		for _, o := range d.fixtures {
			name := o.MachineName()
			machines[name] = true
			if y := New(242); y.EntityName(o) != name {
				t.Fatal("fixture alias", slot, name)
			}
			if len(catalog[name]) > 0 && len(o.Parts()) != len(catalog[name]) {
				t.Fatal("missing sheet", name)
			}
			for parent, parts := range catalog {
				for _, part := range parts {
					if part == name && len(catalog[name]) == 0 {
						t.Fatal("loose component", parent, name)
					}
				}
			}
		}
		for name := range required {
			if !machines[name] {
				t.Errorf("hull %d lacks %s", slot, name)
			}
		}
	}
}
func TestInstalledFilterCondition(t *testing.T) {
	y := New(42)
	site := Site{Slot: Stealth}
	y.Enter(site)
	y.Home = &site
	o := Object{Site: site, Kind: "pump"}
	for i, p := range o.Parts() {
		if p.Name == "Water filter" {
			if y.PartCondition(o, i) != "Torn" {
				t.Fatal("missing initial damage")
			}
			y.Repaired = true
			if y.PartCondition(o, i) != "Intact" {
				t.Fatal("filter repair not reflected")
			}
		}
	}
	donor := Site{Slot: Donor}
	o = Object{Site: donor, Kind: "Water recycler"}
	for i, p := range o.Parts() {
		if p.Name == "Water filter" {
			if y.PartCondition(o, i) != "Intact" {
				t.Fatal("donor filter damaged")
			}
			y.SalvagedAt = &donor
			if y.PartCondition(o, i) != "Removed" {
				t.Fatal("donor retained salvaged component")
			}
		}
	}
}
