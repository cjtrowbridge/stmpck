# Arcology roadmap

Arcology has an opening settlement prototype. Its proposed scope is a region of player-built arcologies whose sites shape what they produce and what they exchange. See the [game concept and candidate sites](README.md) and the [collection roadmap entry](../ROADMAP.md#arcology).

## Canonical opening

The [founding charter](README.md#founding-charter) is the first decision in every game. The two opening configurations are fixed.

| Player organization | Competing organization |
| --- | --- |
| Investor-led public–private partnership | Resident-owned cooperative |
| Resident-owned cooperative | Investor-led public–private partnership |

The partnership starts with more capital and investment-weighted policy votes. The cooperative starts with less capital and one vote per resident member. These rules apply to both organizations. The construction-budget trial starts the partnership at $10 million and the co-op at $5 million. The first competitive encounter remains open.

## Act I design

The two life paths are solarpunk and cyberpunk. Either founding charter can pursue either path. Act I ends with the ability to establish and connect additional arcologies. The [Act I design](README.md#act-i) describes the ground-level passenger and cargo flows, narrow buildable footprint, residential views, underground uses and zoomable terrain cutaway. The exact site width and expansion threshold remain open.

The [Act I resource design](RESOURCES.md) sets the agricultural unlocks. Rain catchment and well drilling are available at founding where the site permits. The first rooftop harvest opens recycling centers. At a peak population of 200 both charters unlock mycoculture, chemical production, hydroponics, aquaculture and spirulina. With either water source built and the harvest complete, co-ops unlock biogas and corporations unlock sewage treatment. Aquaculture and spirulina consume stored Recycling and water. Humidity capture is a later shared upgrade. In the near-ideal Act I biome, use 150 meals per day as the 16-grower baseline before the charter adjustment. Later biomes have their own rooftop yields. Their exact values remain open. Per-bed yields, consumption rates, surplus handling and overflow consequences still need tuning.

## Founding economy and simulation

The founding rooms, resident budgets, duties, franchise ownership, cooperative services and voting constituencies are part of the intended opening. Housing, franchises and agriculture have shared and charter-specific unlocks. The [economy design](ECONOMY.md) describes these rules, the opponent’s decisions and a candidate grain-price scenario. SQLite, regression-based voting and few-shot headline generation remain development candidates. Both charters can [fudge published statistics at a cost to public trust](ECONOMY.md#fudging-the-numbers), with much greater latitude under corporate ownership. Vote weights, history retention and progression thresholds are open.

Falling below the [civil unrest threshold](ECONOMY.md#civil-unrest-and-the-governance-tech-tree) unlocks a charter-specific governance tech tree for either organization. Deeper distrust raises the odds of protests, strikes and sabotage. The corporate branch invests in coercive institutions. The cooperative branch gives incumbents informal, procedural and cultural power.

## First playable release

- [x] Playable founding economy. [arcology/plans/past/founding-economy.md](plans/past/founding-economy.md) covers the opening settlement, local saves and release verification.

- [x] Explain the founding choice. [arcology/plans/past/charter-screen.md](plans/past/charter-screen.md)

- [x] Construction budget trial. [arcology/plans/past/construction-budget.md](plans/past/construction-budget.md)

- [x] Settlement view and treasury. [arcology/plans/past/settlement-view.md](plans/past/settlement-view.md)

- [x] Real-time settlement and cell actions. [arcology/plans/past/real-time-cells.md](plans/past/real-time-cells.md)

- [x] Passenger-driven lift service and community center layout. [arcology/plans/past/lift-service.md](plans/past/lift-service.md)

- [x] Lobby stairs and apartment access. [arcology/plans/past/lobby-stairs.md](plans/past/lobby-stairs.md)

Each lobby serves the nearest three stories above and below by stairs. The playable founding shell has one street lobby.

- [x] Founding shell and utility room. [arcology/plans/past/founding-shell.md](plans/past/founding-shell.md)

- [x] Roof, partitions and stair height. [arcology/plans/past/roof-and-walls.md](plans/past/roof-and-walls.md)

- [x] Two-bay founding rooms. [arcology/plans/past/two-bay-rooms.md](plans/past/two-bay-rooms.md)

- [x] Stairwell modules and roof landings. [arcology/plans/past/stairwell-modules.md](plans/past/stairwell-modules.md)

- [x] Full-height rooftop stairwell enclosures. [arcology/plans/past/roof-stairwell-enclosures.md](plans/past/roof-stairwell-enclosures.md)

- [x] Square module grid and floor alignment. [arcology/plans/past/square-modules.md](plans/past/square-modules.md)

- [x] Wheel and pinch zoom. [arcology/plans/past/zoom.md](plans/past/zoom.md)

- [x] Plant gardens on the visible roof. [arcology/plans/past/roof-gardens.md](plans/past/roof-gardens.md)

- [x] Unlock elevators after 150 residents. [arcology/plans/past/lift-unlock.md](plans/past/lift-unlock.md)

- [x] Lobby and second-floor expansion. [arcology/plans/past/lobby-growth.md](plans/past/lobby-growth.md)

- [x] Module replacement and purchase prices. [arcology/plans/past/module-replacement.md](plans/past/module-replacement.md)

- [x] Employee harvest delivery. [arcology/plans/past/harvest-delivery.md](plans/past/harvest-delivery.md)

- [x] Settlement clock, speed and automatic pause. [arcology/plans/past/settlement-clock.md](plans/past/settlement-clock.md)

- [x] Charter entry and terraced construction. [arcology/plans/past/terraced-construction.md](plans/past/terraced-construction.md)

- [x] Module and resident inspection. [arcology/plans/past/module-inspection.md](plans/past/module-inspection.md)

- [x] Roof access floors. [arcology/plans/past/roof-access-floors.md](plans/past/roof-access-floors.md)

- [x] Furnished lobby. [arcology/plans/past/lobby-furnishings.md](plans/past/lobby-furnishings.md)

- [x] Monthly trade policy and budget. [arcology/plans/past/monthly-accounts.md](plans/past/monthly-accounts.md)

- [x] Sacramento founding economy. [arcology/plans/past/sacramento-economy.md](plans/past/sacramento-economy.md)

- [x] Resource indicators and financial statements. [arcology/plans/past/resource-reports.md](plans/past/resource-reports.md)

- [x] Rooftop renewable grid. [arcology/plans/past/garden-grid.md](plans/past/garden-grid.md)

- [x] Construction catalog and saved-game entry. [arcology/plans/past/build-catalog.md](plans/past/build-catalog.md)

- [x] Historical Sacramento price and wage models. [arcology/plans/past/sacramento-trends.md](plans/past/sacramento-trends.md)

- [x] Settlement indicators and founding trade defaults. [arcology/plans/past/settlement-indicators.md](plans/past/settlement-indicators.md)

- [x] Apartment and workplace capacity. [arcology/plans/past/module-capacity.md](plans/past/module-capacity.md)

- [x] Rooftop solar and turbine artwork. [arcology/plans/past/renewable-art.md](plans/past/renewable-art.md)

- [x] Sacramento constellation sky and lunar phases. [arcology/plans/past/sacramento-sky.md](plans/past/sacramento-sky.md)

- [x] Viewport-fixed sky and zoom-sensitive map labels. [arcology/plans/past/sky-zoom.md](plans/past/sky-zoom.md)

- [x] Drag the Arcology map. [arcology/plans/past/drag-pan.md](plans/past/drag-pan.md)

- [x] Local Sun and Moon tracks. [arcology/plans/past/ecliptic-track.md](plans/past/ecliptic-track.md)

- [x] Studio and bedroom apartment modules. [arcology/plans/past/housing-types.md](plans/past/housing-types.md)

- [x] Combined solarpunk rooftop garden. [arcology/plans/past/solarpunk-garden.md](plans/past/solarpunk-garden.md)

- [x] Illustrated buildable catalog. [arcology/plans/past/illustrated-catalog.md](plans/past/illustrated-catalog.md)

- [x] Elevator unlock at fifty residents. [arcology/plans/past/fifty-residents.md](plans/past/fifty-residents.md)

- [x] Night sky at accelerated speeds. [arcology/plans/past/fast-night-sky.md](plans/past/fast-night-sky.md)

- [x] Seasonal mountain parallax. [arcology/plans/past/mountain-parallax.md](plans/past/mountain-parallax.md)

- [x] Optional background play and toolbar. [arcology/plans/past/background-play.md](plans/past/background-play.md)

- [x] Sky coverage across viewport sizes. [arcology/plans/past/sky-coverage.md](plans/past/sky-coverage.md)

- [x] Infrastructure catalog flows. [arcology/plans/past/infrastructure-flows.md](plans/past/infrastructure-flows.md)

- [x] Apartment price and capacity curve. [arcology/plans/past/apartment-capacity.md](plans/past/apartment-capacity.md)

- [x] Thousand-fold simulation speed. [arcology/plans/past/thousand-speed.md](plans/past/thousand-speed.md)

- [x] Resident shifts, visits and sleep. [arcology/plans/past/resident-shifts.md](plans/past/resident-shifts.md)

- [x] Pub and cinema. [arcology/plans/past/leisure-venues.md](plans/past/leisure-venues.md)

- [x] Lunar horizon track. [arcology/plans/past/lunar-horizon.md](plans/past/lunar-horizon.md)

- [x] Well lifespan and module faults. [arcology/plans/past/well-operation.md](plans/past/well-operation.md)

- [x] Fifty-bay settlement footprint. [arcology/plans/past/fifty-bays.md](plans/past/fifty-bays.md)

- [x] Unified module controls. [arcology/plans/past/module-controls.md](plans/past/module-controls.md)

- [x] Procedural resident names. [arcology/plans/past/resident-names.md](plans/past/resident-names.md)

- [x] Restore budget defaults. [arcology/plans/past/rate-defaults.md](plans/past/rate-defaults.md)

- [x] Library and leisure rewards. [arcology/plans/past/library-leisure.md](plans/past/library-leisure.md)

- [x] Studios and offices. [arcology/plans/past/commercial-workplaces.md](plans/past/commercial-workplaces.md)

- [x] Player-placed vertical access. [arcology/plans/past/vertical-access.md](plans/past/vertical-access.md)

- [x] Passenger and freight shaft service. [arcology/plans/past/shaft-service.md](plans/past/shaft-service.md)

- [x] Garage frontage. [arcology/plans/past/garage-frontage.md](plans/past/garage-frontage.md)

- [x] Neighborhood café. [arcology/plans/past/neighborhood-cafe.md](plans/past/neighborhood-cafe.md)

- [x] Exclusive freight shafts. [arcology/plans/past/exclusive-shafts.md](plans/past/exclusive-shafts.md)

- [x] Elevator height milestone. [arcology/plans/past/height-milestone.md](plans/past/height-milestone.md)

- [x] Founding cash and agricultural productivity. [arcology/plans/past/charter-farm-economy.md](plans/past/charter-farm-economy.md)

- [x] Extend basements through normal module placement. [plans/past/basement-excavation.md](plans/past/basement-excavation.md)

- [x] Charge commercial tenants twice the three-bedroom rent. [plans/past/commercial-leases.md](plans/past/commercial-leases.md)

- [x] Display a readable Cafe label. [plans/past/cafe-label.md](plans/past/cafe-label.md)

- [x] Give recycling, biogas and catchment distinct module illustrations. [plans/past/resource-art.md](plans/past/resource-art.md)

- [x] Keep rooftop harvest deliveries moving when freight cars are busy. [plans/past/harvest-freight.md](plans/past/harvest-freight.md)

- [x] Carry eight riders per elevator car. [plans/past/elevator-capacity.md](plans/past/elevator-capacity.md)

- [x] Track lifetime patrons per food and leisure establishment. [plans/past/patron-counts.md](plans/past/patron-counts.md)

- [x] Open module details with actions on the same screen. [plans/past/direct-module-details.md](plans/past/direct-module-details.md)

- [x] Draw full-width cars on a shared shaft track. [plans/past/shared-car-track.md](plans/past/shared-car-track.md)

- [x] Keep annual accounting history. [plans/past/annual-accounts.md](plans/past/annual-accounts.md)

- [x] Extend transport at its upper end. [plans/past/shaft-heads.md](plans/past/shaft-heads.md)

- [x] Increase well yield and offer automatic redrilling. [plans/past/well-controls.md](plans/past/well-controls.md)

- [x] Explore module unlocks in an illustrated technology tree. [plans/past/technology-map.md](plans/past/technology-map.md)

- [x] Use the same stairs throughout the arcology. [plans/past/stairwell-parity.md](plans/past/stairwell-parity.md)

- [x] Unlock continuing vertical expansion. [plans/past/vertical-growth.md](plans/past/vertical-growth.md)

- [x] Animate the hoist drum from car travel. [plans/past/hoist-drum.md](plans/past/hoist-drum.md)

- [x] Branch the tech tree from the chosen charter. [plans/past/charter-tree.md](plans/past/charter-tree.md)

- [x] Build a two-story large biogas reactor. [plans/past/large-biogas.md](plans/past/large-biogas.md)

- [x] Build charter-specific AI facilities. [plans/past/ai-facilities.md](plans/past/ai-facilities.md)

- [x] Build the Hotel category and hostel. [plans/past/hotel-hostel.md](plans/past/hotel-hostel.md)

- [x] Include an office in both founding layouts. [plans/past/founding-office.md](plans/past/founding-office.md)

- [x] Increase default co-op basic rent. [plans/past/coop-basic-rent.md](plans/past/coop-basic-rent.md)

- [x] Build four intensive production modules at 200 residents. [plans/past/intensive-industry.md](plans/past/intensive-industry.md)

- [x] Grow, dry and deliver spirulina. [plans/past/spirulina.md](plans/past/spirulina.md)

- [x] Illustrate full production cycles. [plans/past/industry-cycles.md](plans/past/industry-cycles.md)

- [x] Add resource production and trade statements. [plans/past/resource-statements.md](plans/past/resource-statements.md)

- [x] Order meals between deliveries. [plans/past/outlet-orders.md](plans/past/outlet-orders.md)

- [x] Show each farm’s actual input stock. [plans/past/farm-inputs.md](plans/past/farm-inputs.md)

- [x] Show food and chemical totals in the HUD. [plans/past/hud-stock.md](plans/past/hud-stock.md)

- [x] Build water tanks on any buildable floor. [plans/past/water-tank-placement.md](plans/past/water-tank-placement.md)

- [x] Share queues across adjacent elevator shafts. [plans/past/adjacent-shaft-queues.md](plans/past/adjacent-shaft-queues.md)

- [x] Remove a complete elevator shaft. [plans/past/shaft-removal.md](plans/past/shaft-removal.md)

- [x] Extend elevators down from the lowest landing. [plans/past/lower-landings.md](plans/past/lower-landings.md)

- [x] Show the complete manufacturing catalog under permanent headings. [plans/past/factory-list.md](plans/past/factory-list.md)

- [x] Support ten cars per shaft and summarize the fleet in the landing inspection. [plans/past/ten-car-shafts.md](plans/past/ten-car-shafts.md)

- [x] Extend stairwells down from their lowest landing. [plans/past/basement-stairs.md](plans/past/basement-stairs.md)

- [x] Open the full build catalog from empty bays and remember the browsing position. [plans/past/build-catalog-position.md](plans/past/build-catalog-position.md)

- [x] Clear passenger rush-hour queues with faster trips and shared directional dispatch. [plans/past/passenger-rush.md](plans/past/passenger-rush.md)

- [x] Halve passenger elevator travel time for taller arcologies. [plans/past/tall-passenger-service.md](plans/past/tall-passenger-service.md)

## Manufacturing and semiconductors

- [x] Design the manufacturing catalog and semiconductor progression. [plans/past/manufacturing-design.md](plans/past/manufacturing-design.md)
- [x] Build one Factories tab with semiconductor fabricators, workshops, factories and mines. Show unavailable Sacramento mineral deposits on disabled mine cards. [plans/past/manufacturing-catalog.md](plans/past/manufacturing-catalog.md)
- [x] Implement regional materials, workshop orders, production and aluminum recovery. [plans/past/regional-production.md](plans/past/regional-production.md)
- [x] Implement the late-game precision fabs, tested chip trade and AI facility upgrades. [plans/past/precision-fabs.md](plans/past/precision-fabs.md)

- [x] Feed shared recycling into the aluminum foundry. [plans/past/foundry-recycling.md](plans/past/foundry-recycling.md)

- [x] Illustrate the wire mill, cable works and motor works production cycles. [plans/past/electrical-factory-art.md](plans/past/electrical-factory-art.md)

## Proposed scope

- [ ] Rotate artwork exhibited in the community center to reflect public sentiment as residents’ concerns and hopes change.

- [ ] Build an inhabited arcology in side view, with floor space for homes, production, storage and stations. Connect floors with passenger and freight lifts.
- [ ] Build a second arcology at a site with different resources. A river dam and a stone quarry are one candidate pairing.
- [ ] Link the arcologies with passenger transit, freight routes, water pipes and power cables. Show the volume each connection carries alongside its capacity so the player can follow a passenger, a shipment or a supply shortage to its destination.

Later sites and regional capacity units remain open design decisions.

## Catalog interaction and presentation refinements


- [ ] Arcology refinements. [arcology/plans/current/catalog-arcology.md](plans/current/catalog-arcology.md)
