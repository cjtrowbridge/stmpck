package robinson

// Inventory is automatically packed by item type. The embedded personal stock
// preserves the original JSON keys and is also the stock used by recipes.
type Inventory struct {
	Remains                                  int `json:",omitempty"`
	Seed, Fruit, Meat, Compost, Wood, Chests int
	LegacyBait                               int                       `json:"Bait,omitempty"` // Read older supplies during layout upgrade.
	LegacyMeals                              int                       `json:"Meals,omitempty"`
	Minerals                                 [Coal + 1 - IronOre]int   `json:",omitzero"`
	Stone                                    int                       `json:",omitempty"`
	Crafted                                  [StoneOre - FenceItem]int `json:",omitzero"`
}
type Item int

const (
	Seeds Item = iota
	Fruit
	CrabMeat
	Compost
	Timber
	WoodenChest
	FenceItem
	GateItem
	CrabTrapItem
	FoodStoreItem
	PileItem
	BedItem
	FedSapling
	TimberSapling
	StoneOre
	IronOre
	CopperOre
	TinOre
	GoldOre
	SilverOre
	Coal
	PirateRemains
	ItemCount
)

var Items = [...]struct {
	Name  string
	Limit int
}{
	{"Seed", 100}, {"Fruit", 50},
	{"Crab meat", 20}, {"Compost", 100}, {"Timber", 100}, {"Wooden chest", 10},
	{"Fence", 100}, {"Gate", 50}, {"Snare", 20}, {"Food store", 10}, {"Compost bin", 20}, {"Compost bed", 50}, {"Fed sapling", 50}, {"Timber sapling", 50}, {"Stone ore", 100},
	{"Iron ore", 100}, {"Copper ore", 100}, {"Tin ore", 100}, {"Gold ore", 100}, {"Silver ore", 100}, {"Coal", 100}, {"Pirate remains", 20},
}

const PackSlots = 64
const ShipSlots = 128
const FoodStoreSlots = 512

type Container int

const (
	PersonalPack Container = -1
	WreckChest   Container = -2
)

const (
	NoContainer Container = iota
	Ship
	FoodStore
)

func (k Container) Name() string {
	if k == WreckChest {
		return "Wooden chest"
	}
	if k == FoodStore {
		return "Food store"
	}
	if k > FoodStore {
		return "Wooden chest"
	}
	return "Shipwreck"
}
func (c *Camp) IsFoodStore(k Container) bool {
	return k == FoodStore || k > FoodStore && c.Sites[int(k-FoodStore-1)].Kind == "store"
}
func (c *Camp) ContainerSlots(k Container) int {
	if c.Beach() && c.IsFoodStore(k) {
		return FoodStoreSlots
	}
	if k == Ship {
		return ShipSlots
	}
	return PackSlots
}

func (v *Inventory) count(i Item) *int {
	if i >= FenceItem && i < StoneOre {
		return &v.Crafted[i-FenceItem]
	}
	if i >= IronOre && i <= Coal {
		return &v.Minerals[i-IronOre]
	}
	switch i {
	case PirateRemains:
		return &v.Remains
	case StoneOre:
		return &v.Stone
	case Seeds:
		return &v.Seed
	case Fruit:
		return &v.Fruit
	case CrabMeat:
		return &v.Meat
	case Compost:
		return &v.Compost
	case WoodenChest:
		return &v.Chests
	case Timber:
		return &v.Wood
	default:
		panic("unknown Robinson item")
	}
}

// Quantity returns the total of every stack of the given item.
func (v *Inventory) Quantity(i Item) int { return *v.count(i) }

func (v *Inventory) Used() int {
	n := 0
	for i := Item(0); i < ItemCount; i++ {
		p := v.count(i)
		n += (*p + Items[i].Limit - 1) / Items[i].Limit
	}
	return n
}
func (v *Inventory) room(i Item, slots int) int {
	used := v.Used()
	if used > slots {
		return 0
	}
	limit := Items[i].Limit
	count := *v.count(i)
	return (slots-used)*limit + (limit-count%limit)%limit
}
func (v *Inventory) Slot(slot int) (Item, int) {
	for i := Item(0); i < ItemCount; i++ {
		p := v.count(i)
		lim := Items[i].Limit
		n := (*p + lim - 1) / lim
		if slot < n {
			return Item(i), min(lim, *p-slot*lim)
		}
		slot -= n
	}
	return ItemCount, 0
}

// Earlier camps could carry unlimited supplies. Reserve a visible stack for each
// kind until the player has unloaded the excess, without deleting any old stock.
func (v *Inventory) PersonalSlot(slot int) (Item, int) {
	if v.Used() <= PackSlots {
		return v.Slot(slot)
	}
	rest := *v
	for i := Item(0); i < ItemCount; i++ {
		p := rest.count(i)
		if *p == 0 {
			continue
		}
		n := min(*p, Items[i].Limit)
		if slot == 0 {
			return Item(i), n
		}
		slot--
		*p -= n
	}
	return rest.Slot(slot)
}
func (v *Inventory) valid(slots int) bool {
	for i := Item(0); i < ItemCount; i++ {
		p := v.count(i)
		if *p < 0 || *p > slots*100 {
			return false
		}
	}
	return v.Used() <= slots
}
func (c *Camp) ContainerAt(i int) Container {
	if i < 0 || i >= c.cellCount() {
		return NoContainer
	}
	if c.Beach() && c.Wrack.BrokeAt > 0 && i == c.site(Wreck) {
		return WreckChest
	}
	if c.hull(i) || i == c.site(Wreck) || !c.Beach() && !c.Coastal && i == Width+1 {
		return Ship
	}
	if c.Sites[i].Kind == "store" || c.Sites[i].Kind == "chest" {
		return Container(int(FoodStore) + 1 + i)
	}
	if i == c.site(Store) {
		return FoodStore
	}
	return NoContainer
}
func (i Item) Edible() bool { return i == Fruit || i == CrabMeat }

// Eat a serving from the displayed inventory without transferring it first.
func (c *Camp) Eat(stock *Inventory, item Item) bool {
	if !item.Edible() || c.Hearts <= 0 || c.HealthUnits() >= 2*c.MaxHearts() || stock.Quantity(item) <= 0 {
		return false
	}
	*stock.count(item)--
	hearts := 1
	if item == CrabMeat {
		hearts = 2
	}
	c.heal(hearts)
	return true
}
func (c *Camp) Accessible(i int) bool { return c.withinReach(i) || c.hull(i) && c.besideHull() }
func (c *Camp) Stock(k Container) *Inventory {
	if k > FoodStore {
		return c.Sites[int(k-FoodStore-1)].Stock
	}
	if k == FoodStore {
		return &c.Stored
	}
	if !c.ShipOpened {
		c.Cargo = Inventory{Seed: 24, Wood: 12}
		c.ShipOpened = true
	}
	return &c.Cargo
}

// Move transfers up to n units, filling partial stacks before using another slot.
func (c *Camp) Move(k Container, take bool, i Item, n int) int {
	if k == NoContainer || k == PersonalPack || i < 0 || i >= ItemCount || n <= 0 {
		return 0
	}
	src, dst, slots := c.Stock(k), &c.Inventory, PackSlots
	if !take {
		if c.IsFoodStore(k) && !i.Edible() {
			return 0
		}
		src, dst, slots = dst, src, c.ContainerSlots(k)
	}
	a := src.count(i)
	b := dst.count(i)
	available := *a
	space := dst.room(i, slots)
	n = min(n, available, space)
	*a -= n
	*b += n
	if n > 0 && !take && (i == Fruit || i == CrabMeat) {
		c.checkStores()
	}
	return n
}
func (c *Camp) TakeAll(k Container) int {
	return c.MoveAll(k, true)
}
func (c *Camp) MoveAll(k Container, take bool) int {
	n := 0
	for i := Item(0); i < ItemCount; i++ {
		n += c.Move(k, take, i, 1<<30)
	}
	return n
}

// Preserve the value of removed supplies wherever the player left them.
// Both replacements occupy the same number of slots or fewer.
func (c *Camp) upgradeFood() bool {
	convert := func(v *Inventory) bool {
		if v.LegacyBait < 0 || v.LegacyMeals < 0 || v.LegacyBait > 1<<30 || v.LegacyMeals > 1<<30 || v.Wood > 1<<30-v.LegacyBait || v.Meat > 1<<30-v.LegacyMeals {
			return false
		}
		v.Compost += v.Quantity(BedItem)
		*v.count(BedItem) = 0
		v.Wood += v.LegacyBait
		v.Meat += v.LegacyMeals
		v.LegacyBait, v.LegacyMeals = 0, 0
		return true
	}
	if !convert(&c.Inventory) || !convert(&c.Cargo) || !convert(&c.Stored) {
		return false
	}
	for _, s := range c.Sites {
		if s.Stock != nil && !convert(s.Stock) {
			return false
		}
	}
	for tile, v := range c.Graves {
		if !convert(&v) {
			return false
		}
		c.Graves[tile] = v
	}
	return true
}
