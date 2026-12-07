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
	halves := base + int(f.Half)
	bonus := min(roomForBonus, halves/2)
	f.Half = uint8(halves % 2)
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
