# Manufacturing and semiconductor progression

This design covers the [Arcology roadmap](../../ROADMAP.md#manufacturing-and-semiconductors) entry “Design the manufacturing catalog and semiconductor progression.” It defines the catalog, Sacramento’s deposit rule, the late-game semiconductor branch and the aluminum cost comparison. The exact module names, unlock counts, prices, yields and AI percentages below are proposed tuning for a future playable release.

## One Factories tab

| Section, top to bottom | Catalog |
|---|---|
| Semiconductor fabricators | Wafer workshop, photomask workshop, packaging and test workshop, then fabs labeled by feature size |
| Workshops | 3D printing, laser cutting, metal fabrication, wood shop, pottery |
| Factories | Chemical factory, bronze forge, metalworks, wire mill, glassworks, cable works, aluminum smelter, aluminum foundry, pump works, appliance factory, motor works, transit equipment works |
| Mines | Copper, tin, iron, bauxite (aluminum ore), silica, clay |

Every Sacramento arcology displays all six mine cards disabled, with **“These minerals are not present here.”** Show the same explanation to keyboard and touch users. Deeper excavation and later unlocks cannot change Sacramento’s geology. On a future site, enable a mine only where the site has its deposit and a valid underground bay. The visible, disabled cards explain the value of other sites before expansion. A Sacramento factory may buy missing inputs from the market or receive them through regional freight. The existing chemical factory moves into this catalog with its unlock and placed modules preserved.

## Precursor workshops and production

| Workshop or process | Inputs | Output and illustration |
|---|---|---|
| Wafer workshop | Selected silica, interchangeable chemicals, water, power | Silicon wafers. Show a crystal ingot sliced into discs, polished, rinsed and racked. This workshop includes the intermediate purification steps. |
| Photomask workshop | Optical blanks from the glassworks, chemicals, power | Mask sets for the target feature size. Show a patterned glass square inspected on a light table. A set equips a line and is reusable. |
| Packaging and test workshop | Fabricated dies, refined copper from the wire mill, ceramic carriers from the pottery shop, power | Tested chip lots, graded by feature size. Show a die bonded into a carrier, a test socket lighting up and finished chips going into a shipping tray. |

Give the glassworks an optical-blank order using silica and the wire mill a refined-copper order using copper and chemicals. Add ceramic carriers as a pottery order using clay and kiln power. These products can serve any connected arcology. Use aluminum frames from metal fabrication, pumps from pump works and insulated cable from cable works when installing a fab. Running it consumes wafers, chemicals, refined copper, water and electricity and produces die lots for packaging. This distinction lets players buy a pump once and see recurring shortages on the daily statement. The progression can operate without building an appliance or transit vehicle factory.

## Precision, income and AI

Suggested opening gate: after Act I, complete the first regional freight delivery to open the semiconductor workshops. Supplying a wafer lot, a 1,000 nm mask set and the installation equipment opens the first fab blueprint. Each finer fab requires a mask set at its own precision and eight tested lots from the immediately preceding fab. Later cards remain visible with the outstanding requirements. Qualification follows the player across connected arcologies. Progress counts actual packaged output even if it is retained for local use.

| Feature size | Construction | Gross export value per tested lot | Total AI production bonus after installation |
|---|---:|---:|---:|
| 1,000 nm | $25 million | $100,000 | +60% |
| 350 nm | $100 million | $500,000 | +75% |
| 90 nm | $400 million | $2.5 million | +100% |
| 28 nm | $1.6 billion | $12.5 million | +130% |
| 7 nm | $6.4 billion | $62.5 million | +170% |

These are game tiers. The price model multiplies construction by four and the sale value of an equal-size tested lot by five per tier. Gross receipts, operating cost, net income and payback should be visible separately. Balance against completed lots per month and market demand so finer nodes deliver greater net income under steady supply. For visual progression, use wafer carriers moving between enclosed tools and an inspection display that magnifies progressively finer patterns.

Each tested chip lot has one destination: sell it, ship it, or install it in a community AI lab or datacenter. A facility uses the highest installed tier. Its total bonus replaces its previous percentage, starting from the existing +50%. The co-op retains all incremental output. The corporate operator still collects 90% of that increase. Apply the upgraded rate to the same resources the existing AI facility boosts. Other arcologies can use a chip upgrade after receiving and installing a lot themselves.

## Aluminum economics

Use one ton of finished aluminum stock as the common unit. At reference utility and operating prices, target $10,000 of conversion cost for bauxite preparation, refining and primary smelting versus $100 for sorting, remelting and casting clean aluminum scrap. Both routes produce interchangeable stock. The approximately 100:1 ratio is a game balance target for conversion under equal conditions. Show feedstock purchases, freight and capital costs separately when calculating actual margin. In particular, imported scrap has a purchase price even though remelting is inexpensive.

Keep a mass ledger for sorted aluminum. Fabrication generates only the offcuts from metal actually supplied. Installed frames retain their metal until recovered during replacement. Exported frames remove that metal from the region. As an initial recovery trial, a foundry receiving 100 kg of clean scrap could return 98 kg of stock. Recovered metal can circulate repeatedly; growth, losses and exports still create demand for primary metal. Track the share of foundry output from local scrap, imported scrap and purchased metal separately.
