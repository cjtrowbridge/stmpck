package salvagecorps

import "strings"

// Each row is a separate naming tradition. Assemble the small dictionaries once;
// the yard seed and the permanent site select the same words on every visit.
var entityNames = func() map[string][]string {
	rows := []struct{ kind, first, last string }{
		{"shuttle", "Dawn Brisk Silver Copper Merry Amber Swift Penny Cinder Little", "Lark Wren Ferry Kite Tern Finch Comet Robin Gull Sparrow"},
		{"survey", "North South Far High Low Faint Amber Blue Copper Polar", "Compass Sextant Star Beacon Signal Lantern Needle Map Transit Bearing"},
		{"hauler", "Red Blue Black Iron Copper Grey Amber Long West East", "Freighter Barge Carrier Porter Wagon Dray Mule Train Road Convoy"},
		{"towship", "Old Iron Brass Rust Dock Copper West East North South", "Hook Tackle Drum Cable Hawser Knot Crab Ox Anchor Cleat"},
		{"corvette", "Iron Steel Brass Bronze Red Blue Gray Black White Amber", "Watch Guard Shield Patrol Ward Wing Spur Pike Lance Helm"},
		{"battleship", "First Last Iron Steel Silent Great Grand Old Grey Night", "Bastion Fortress Keep Citadel Bulwark Tower Wall Ward Castle Crown"},
		{"stealth", "Silent Distant Hollow Pale Veiled Still Hidden Quiet Last Faint", "Echo Signal Witness Moth Ghost Whisper Shadow Eclipse Watch Listener"},
		{"donor", "Evening Summer Northern Southern Winter Morning Eastern Western Autumn Spring", "Passage Belle Crown Star Empress Haven Meridian Queen Pearl Jubilee"},
		{"dog", "Soot Tin Coal Ash Rust Bolt Rag Dust Flint Mud", "ear tail paw nose foot jaw tooth patch sock coat"},
		{"scrap", "Boiler Spindle Copper Lantern Axle Galley Stoker Rivet Cable Piston", "Heap Stack Tip Lot Drift Row Bank Cache Bed Mound"},
		{"pond", "Brass Ochre Cobalt Sable Glass Chalk Iron Shale Jade Slate", "Basin Wash Mere Hollow Reach Pool Scar Sink Bowl Tarn"},
		{"ramp", "Crane Barge Bunker Mill Hoist Forge Ballast Foundry Derrick Gantry", "Rise Slip Grade Bridge Skid Incline Span Run Spur Approach"},
		{"hatch", "Bastion Lockwell Haven Anchor Beacon Quay Bastille Sentry Port Crown", "Gate Seal Iris Latch Door Ring Lock Guard Clasp Bolt"},
		{"bench", "Turner Joiner Planer Welder Caster Fitter Cooper Smith Mason Tinker", "Block Rest Vice Table Rack Plate Stand Frame Station Bed"},
		{"pump", "Reed Rush Cotton Aspen Willow Hazel Alder Cedar Holly Rowan", "Spring Filter Vessel Turbine Impeller Rotor Mill Loop Sieve Press"},
		{"hose", "Delta Vale Marsh Fen Rill River Creek Flood Tide Brook", "Branch Fork Union Valve Cross Tee Saddle Collar Elbow Coupler"},
		{"cassette", "Opal Coral Onyx Flint Mica Agate Pearl Ruby Jet Garnet", "Screen Mesh Veil Cloth Leaf Pleat Coil Disc Stack Weave"},
		{"player", "Old Red Blue Green Grey Black White Copper Gold Silver", "Jack Pip Kit Lou Nell Val Ren Syd Beck Rue"},
		{"tug", "Yard Dock Pier Wharf Moor Bay Sump Pit Rail Wharfside", "Ox Mule Pony Beetle Badger Ram Bull Crab Terrier Gnat"},
	}
	m := make(map[string][]string, len(rows))
	for _, r := range rows {
		for _, a := range strings.Fields(r.first) {
			for _, b := range strings.Fields(r.last) {
				sep := " "
				if r.kind == "dog" {
					sep = ""
				}
				m[r.kind] = append(m[r.kind], a+sep+b)
			}
		}
	}
	return m
}()

func (y *Yard) EntityName(o Object) string {
	site := o.Site
	if o.Kind == "player" || o.Kind == "tug" {
		site = Site{}
	}
	words := entityNames[o.Kind]
	if len(words) == 0 {
		words = entityNames["bench"]
		site.X += int(o.Point.X)
		site.Y += int(o.Point.Y)
	}
	index := noise(Ground(y.Seed, site.X, site.Y) ^ noise(uint64(site.Slot)+503))
	return words[index%uint64(len(words))]
}
