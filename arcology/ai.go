package arcology

const (
	AIFood = iota
	AIWater
	AIRecycling
	AIPower
	AIChemicals
	AIKinds
)

type AIOutput struct{ Bonus, Fee int }
type AIFraction struct{ Half, Tenths uint8 }

// Calculate the gross increase and the in-kind provider fee before goods enter
// local inventories. Each resource carries its own fractions across days.
func (s *Settlement) aiProduction(kind, base, roomForBonus int) int {
	f := &s.AICarry[kind]
	if s.StockBonus() != 50 {
		m := s.Manufacture
		hundredths := base*s.StockBonus() + m.Remainder[kind] + int(f.Half)*50
		f.Half = 0
		m.Remainder[kind] = hundredths % 100
		bonus := hundredths / 100
		if kind == AIWater {
			bonus = min(roomForBonus, bonus)
		}
		return s.allocateAI(kind, base, bonus, f)
	}
	halves := base + int(f.Half)
	bonus := min(roomForBonus, halves/2)
	f.Half = uint8(halves % 2)
	return s.allocateAI(kind, base, bonus, f)
}
func (s *Settlement) allocateAI(kind, base, bonus int, f *AIFraction) int {
	fee := 0
	if !s.Coop {
		tenths := bonus*9 + int(f.Tenths)
		fee = tenths / 10
		f.Tenths = uint8(tenths % 10)
	}
	output := &s.Last.AI[kind]
	output.Bonus += bonus
	output.Fee += fee
	return base + bonus - fee
}
