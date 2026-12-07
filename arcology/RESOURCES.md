# Act I food, water and waste

Both founding charters can grow food on the exposed roof. A resident can start work with almost no capital outlay and little purchased input. The worker earns a wage. The franchise can buy the harvest to sell meals, and the community cafeteria can serve it free to members. Either organization saves on imports and can earn money exporting an early surplus. See the [founding economies](ECONOMY.md#the-first-meal-and-the-first-paycheck).

The narrow footprint sets a physical limit on exposed growing area. Adding another occupied floor can add mouths to feed without adding roof area. The opening should let the player see the transition in ordinary play. A harvest first replaces a delivery, then fills an outbound shipment. Later, the same planted area and crew can work at full yield and still need an inbound food shipment.

Act I starts in a biome with near-ideal conditions for exposed crops. When the player establishes another arcology, its biome determines how much the same planted area and crew can grow. For example, a dry mineral basin could produce a smaller harvest and buy food from the founding arcology. Exact yields outside the opening biome remain open.

## Water sources

Both charters start with two water options. A rain catchment tank fits on any buildable floor, including underground. A well draws from the water table. Neither technology has prerequisites. Rain feeds the shared water inventory wherever the tank is installed. A rooftop tank uses space that could otherwise grow food. A well extends down to the local water table. Some biomes have no water table and cannot supply a well.

Pumping gradually lowers the local water table. When it falls below the bottom of the well, pumping stops until the player drills deeper. Show the well depth, current water-table depth and quoted cost before the player orders more drilling. The deeper the target, the higher the price. In Sacramento a well pumps up to 24 cubic meters per day. Full storage stops pumping. The optional Auto-redrill setting starts off. When enabled, the well commissions deeper drilling at the quoted cost as soon as the table is out of reach and the treasury can pay.

## Agricultural unlocks

| Build option | What opens it | What it does |
| --- | --- | --- |
| Rooftop growing beds | Available at founding | Employ growers and produce Food on exposed roof area. |
| Mycoculture module | 200 residents | Grow fungi using water and recycled substrate. |
| Chemical factory | 200 residents | Manufacture interchangeable Chemicals from process water. |
| Hydroponic farm | 200 residents | Grow food with water and Chemicals. Buy shortfalls for $12 per unit. Underground grow lights add four units of electricity per batch. |
| Recycling center | First rooftop harvest, either charter | Process garbage and compost into Recycling. Capacity is measured in tons per period. |
| Biogas reactor | Co-op, first rooftop harvest and either a catchment tank or a well | Use water to process sewage into Recycling and electricity. |
| Sewage treatment plant | Corporate charter, first rooftop harvest and either a catchment tank or a well | Use water to treat sewage. Treatment yields remain open. |
| Aquaculture | 200 residents | Raise fish using water and Recycling. |
| Spirulina bioreactor | 200 residents | Circulate algae in a green vat, fill trays, dry them on racks and dispatch dried meals. |
| Aquaponic farm | Part of the aquaculture branch | Combine aquatic production with planted beds. Include water demand and water lost through the plants. The exact step from fish tanks to combined beds remains open. |
| Humidity capture | Later upgrade for hydroponic and aquaponic farms | Recover water released by plants into the air and return it to the farm. Either branch can reach the upgrade independently. Show how much fresh intake it displaces. |

Either life path can pursue aquaculture under its charter. The harvest and water-source milestones may be reached in either order. Unlocking a module makes construction possible. Its output still depends on staffing, inputs and operating costs. An aquaculture facility with ample Recycling in storage can run through a brief interruption, then slow or stop when its stock runs out.

### Intensive production balance

Peak population unlocks all five blueprints for both charters. Place the blueprint by its bottom-left bay. Each facility employs one paid day-shift operator and can run one batch per day with the following initial values. Stored materials carry over between days. Food follows the charter yield and installed AI productivity rules. Operators take harvests to a cafeteria or franchise by the available delivery route. At midday, operators can collect packed food and dried spirulina. Chemical drums enter stock at midday. Hydroponics draws on finished stock and buys any shortfall at $12 per unit. The chemical report can enable surplus sales at $10 per unit while reserving one day of hydroponic demand.

| Facility | Width × height | Fit-out | Water (m³) | Other input | Base output | Electricity |
|---|---|---:|---:|---|---|---:|
| Mycoculture | 4 × 2 | $850,000 | 1 | 1 Recycling | 48 meals | 2 |
| Chemical factory | 4 × 2 | $1,200,000 | 2 | — | 8 Chemicals | 6 |
| Hydroponic farm | 4 × 2 | $1,000,000 | 3 | 2 Chemicals | 64 meals | 6 above ground, 10 below |
| Aquaculture | 4 × 2 | $1,100,000 | 4 | 3 Recycling | 80 meals | 4 |
| Spirulina bioreactor | 2 × 3 | $900,000 | 2 | 2 Recycling | 56 meals | 3 |

## What the player can inspect

The food, water and electricity HUD rows open daily statements. Chemical accounting appears when hydroponics first needs chemicals. Each statement reports local sources, demand or consumption, physical trade and the cash value of that resource’s net trade. Food distinguishes meals still in production, waiting for pickup, being carried and already in the pantry. Water currently comes from wells and rain catchment, so water trade is zero.

Show each facility’s input and output alongside the arcology total for the same period. Suggested display units are below. Storage and throughput answer different questions. Ten tons in a bin can cover a shortfall today even while daily demand exceeds daily processing capacity.

| Flow | Figures to show |
| --- | --- |
| Food | Meals harvested, imported, eaten and exported per day, meals in storage, and residents actually fed. Show rooftop area planted and expected output at full staffing in the local biome. |
| Chemicals | Units produced, imported, consumed and exported per day, and stock available to hydroponics. |
| Water | Rain collected, well water pumped, imports, farm and sewage-facility demand, and recovered humidity in cubic meters per day. Show stored water separately and count recirculated water only once when calculating fresh intake. |
| Sewage | Volume generated per resident per day, total inflow, sewage processing throughput, free holding capacity and overflow volume. |
| Garbage, compost and Recycling | Tons of each feedstock received and processed per day, processing capacity in tons per day, tons of Recycling produced by each source, and tons drawn by aquaculture. |
| Electricity and money | Reactor power output and facility demand in kW, energy supplied or consumed in kWh over the period, one-time construction cost, recurring wages and operating purchases, import savings and export receipts. |

## Balance questions for the first playable economy

- **How much does a full Act I roof produce?** At the 16-grower reference staffing, the neutral yield is 150 meals per day. The co-op produces 125% of base agricultural output through stakeholder buy-in. The partnership produces 75% because of waste, fraud and abuse. This applies to all agricultural food production, including intensive farms. At the reference yield this averages 187.5 and 112.5 meals per day respectively. Fractional yields carry into later harvests.
- **Where does a surplus go?** A candidate rule sends uncommitted food to available storage or an outbound shipment with a buyer and freight capacity. Decide how full stores, spoilage and export commitments affect the next harvest. Record exported, spoiled and stored amounts separately.
- **When does sewage overflow?** A candidate rule treats up to the staffed sewage facility’s daily capacity given its available water and holds the remainder until storage fills. Record the excess as overflow. Tune per-resident generation, tank size, reactor yield and the consequences of a spill. Try adding an apartment floor while sewage processing is already at capacity.
- **How much Recycling sustains a farm?** Set separate yields for sewage, garbage and compost, then compare actual daily Recycling output with the farm’s daily tonnage requirement. Test a large center short of feedstock as well as a fully supplied center too small for demand. Compare these operating ratios against demand at the 200-resident milestone.
- **What is recovered water worth?** Compare fresh intake and operating cost for equal food output with and without humidity capture. Set the recoverable share of plant water loss, equipment cost and power draw before fixing the payback period.

The ratios, storage limits, overflow consequences and prices are open design decisions. The underlying quantities supply the physical ledger even when an organization chooses to [publish a different figure](ECONOMY.md#fudging-the-numbers).

Cafeterias, franchises, cafes and pubs pool their meal orders. The regular wholesale delivery runs every two days. Counters order one meal per resident per day until the following delivery, deduct the shared pantry stock and buy within their available budget. Between deliveries, they can top up a shortfall for the current service. Local workers carry finished food to the counters and can load an outstanding order from accumulated harvest. Surplus exports leave two days of meal demand in the pantry. Wholesale meals left overnight remain prepaid when served later.
