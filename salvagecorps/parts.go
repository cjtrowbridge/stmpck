package salvagecorps

// Part is installed at a fixed location on the machine's 64-unit SVG illustration.
type Part struct {
	Name, Art string
	X, Y      float64
}

var installedParts = map[string][]Part{
	"Water recycler": {
		{"Water intake hose", "part-line", 13, 18},
		{"Debris filter", "part-filter", 24, 17},
		{"Water pump motor", "part-rotor", 40, 15},
		{"Water pump impeller", "part-rotor", 50, 27},
		{"Water filter", "part-filter", 33, 33},
		{"Clean-water tank", "part-vessel", 18, 40},
		{"Water distribution valve", "part-fitting", 49, 44},
		{"Inspection glass", "part-eye", 30, 48},
		{"Control panel", "part-board", 16, 28},
	},
	"Air recycler": {
		{"Ventilation fan", "part-rotor", 32, 29},
		{"Air filter", "part-filter", 15, 19},
		{"Oxygen tank", "part-vessel", 48, 18},
		{"Pressure regulator", "part-fitting", 48, 33},
		{"Air duct", "part-line", 17, 44},
		{"Shutoff flap", "part-bracket", 34, 48},
		{"Air-quality sensor", "part-eye", 49, 47},
	},
	"Electrical generator": {
		{"Generator winding", "part-rotor", 18, 23},
		{"Generator shaft coupling", "part-rotor", 45, 23},
		{"Voltage regulator board", "part-board", 32, 44},
	},
	"Battery bank": {
		{"Battery cell", "part-vessel", 20, 31},
		{"Battery rack", "part-vessel", 44, 31},
	},
	"Power distribution board": {
		{"Power bar", "part-bracket", 18, 20},
		{"Circuit breaker", "part-fitting", 44, 20},
		{"Power cable", "part-line", 18, 44},
		{"External power socket", "part-fitting", 44, 44},
	},
	"Cooling system": {
		{"Coolant pump", "part-rotor", 18, 20},
		{"Coolant pipe", "part-line", 44, 20},
		{"Heat radiator", "part-filter", 18, 44},
		{"Temperature sensor", "part-eye", 44, 44},
	},
	"Propulsion engine": {
		{"Engine mount", "part-bracket", 9, 39},
		{"Propellant tank", "part-vessel", 32, 13},
		{"Feed pump", "part-rotor", 17, 28},
		{"Drive core", "part-board", 32, 33},
		{"Steering motor", "part-rotor", 46, 46},
		{"Angle sensor", "part-eye", 50, 16},
	},
	"Airlock": {
		{"Hatch door", "part-fitting", 16, 16},
		{"Hatch frame", "part-board", 32, 16},
		{"Hatch hinge", "part-rotor", 49, 16},
		{"Door motor", "part-rotor", 20, 32},
		{"Release handle", "part-fitting", 44, 32},
		{"Door seal", "part-fitting", 20, 48},
		{"Latch sensor", "part-eye", 44, 48},
	},
	"Bridge navigation console": {
		{"Navigation antenna", "part-line", 11, 29},
		{"Navigation receiver", "part-board", 47, 27},
		{"Flight control panel", "part-board", 32, 15},
	},
	"Control network": {
		{"Control panel", "part-board", 18, 20},
		{"Network cable", "part-line", 44, 20},
		{"Network trunk", "part-line", 18, 44},
		{"Network switch", "part-board", 44, 44},
	},
	"Ship AI core": {
		{"CPU", "part-board", 18, 23},
		{"AI RAM", "part-board", 45, 23},
		{"AI cryogenic pump", "part-rotor", 32, 44},
	},
	"Service drone": {
		{"CPU", "part-board", 15, 18},
		{"Drone frame", "part-board", 32, 18},
		{"Drone drive motor", "part-rotor", 49, 18},
		{"Robot joint", "part-fitting", 15, 44},
		{"Drone multi-tool arm", "part-bracket", 32, 44},
		{"Drone battery", "part-vessel", 49, 44},
	},
	"Charging dock": {
		{"Drone docking cradle", "part-bracket", 32, 32},
	},
	"Autodoc": {
		{"Robot arm", "part-bracket", 18, 20},
		{"Diagnostic scanner", "part-board", 44, 20},
		{"Treatment tool", "part-fitting", 18, 44},
		{"Medical cartridge", "part-vessel", 44, 44},
	},
	"3D printer": {
		{"Material feeder", "part-fitting", 15, 18},
		{"Print head", "part-fitting", 32, 16},
		{"Print head heater", "part-fitting", 50, 20},
		{"Cooling fan", "part-rotor", 20, 45},
		{"Tool gantry", "part-bracket", 44, 44},
	},
	"Laser cutter": {
		{"Laser emitter", "part-eye", 18, 23},
		{"Focusing lens", "part-eye", 45, 23},
		{"Tool gantry", "part-bracket", 32, 44},
	},
	"CNC mill": {
		{"Spindle", "part-rotor", 18, 23},
		{"Milling bit", "part-fitting", 45, 23},
		{"Tool gantry", "part-bracket", 32, 44},
	},
	"Cloaking device": {
		{"Cloak generator", "part-fitting", 32, 17},
		{"Cloak emitter", "part-eye", 32, 34},
		{"Tug emitter socket", "part-eye", 32, 49},
	},
	"Recon scanner": {
		{"Sensor array", "part-eye", 20, 31},
		{"Signal processor", "part-board", 44, 31},
	},
	"Survey mast": {
		{"Survey sensor", "part-eye", 20, 31},
		{"Mast hinge", "part-rotor", 44, 31},
	},
	"Sampling station": {
		{"Sample pump", "part-rotor", 32, 32},
	},
	"Cargo ramp": {
		{"Ramp hinge", "part-rotor", 32, 32},
	},
	"Deck lift": {
		{"Lift rail", "part-bracket", 32, 32},
	},
	"Overhead crane": {
		{"Crane trolley", "part-fitting", 20, 31},
		{"Hoist motor", "part-rotor", 44, 31},
	},
	"Salvage winch": {
		{"Winch drum", "part-rotor", 18, 23},
		{"Tow cable", "part-line", 45, 23},
		{"Tow fitting", "part-fitting", 32, 44},
	},
	"Storage container": {
		{"Bin shell", "part-fitting", 18, 23},
		{"Bin divider", "part-fitting", 45, 23},
		{"Lid latch", "part-bracket", 32, 44},
	},
	"Perimeter defense station": {
		{"Lookout sensor", "part-eye", 18, 23},
		{"Control panel", "part-board", 45, 23},
		{"Powered mount", "part-bracket", 32, 44},
	},
}

func (o Object) MachineName() string {
	switch o.Kind {
	case "bench":
		return "Workbench"
	case "hatch":
		return "Airlock"
	case "pump":
		return "Water recycler"
	case "tug":
		return "Cargo tug"
	case "ramp":
		return "Collapsed ramp"
	}
	return o.Kind
}
func (o Object) Parts() []Part { return installedParts[o.MachineName()] }

// The inspection and both views of a machine read the same component condition.
func (y *Yard) PartCondition(o Object, i int) string {
	parts := o.Parts()
	switch o.MachineName() {
	case "Propulsion engine":
		pos := tile(o.Point)
		h := noise(Ground(y.Seed, o.Site.X, o.Site.Y) ^ Ground(uint64(o.Slot), pos.X, pos.Y))
		if int(h%uint64(len(parts))) == i {
			return "Broken"
		}
	case "Water recycler":
		if parts[i].Name == "Water filter" {
			if o.Kind == "Water recycler" && o.Slot == Donor {
				if same(y.SalvagedAt, o.Site) {
					return "Removed"
				}
			} else if !same(y.Home, o.Site) || !y.Repaired {
				return "Torn"
			}
		}
		if parts[i].Name == "Water pump motor" && o.Slot == Stealth && !(same(y.Home, o.Site) && y.Pump) {
			return "Seized"
		}
	case "Cloaking device":
		if parts[i].Name == "Cloak emitter" {
			if same(y.Home, o.Site) && y.Rig == "cloak" {
				return "On tug"
			}
			return "Partial"
		}
	}
	return "Intact"
}
