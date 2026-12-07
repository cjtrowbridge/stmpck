package arcology

// Wholesale deliveries arrive on alternate days. Local workers can deliver
// between them, and residents who would otherwise miss a meal can be restocked today.
const FoodDeliveryDays = 2

func (r Room) FoodOutlet() bool {
	return r == Kitchen || r == Franchise || r == Cafe || r == Pub
}

func (s *Settlement) foodOutlets() []int {
	var outlets []int
	for i, room := range s.Rooms {
		if room.FoodOutlet() {
			outlets = append(outlets, i)
		}
	}
	return outlets
}

// Split forecast covers among the counters that share the settlement pantry.
// Rotate the remainder so small populations also patronize different outlets.
func (s *Settlement) OutletMealOrder(i int) int {
	outlets := s.foodOutlets()
	for n, bay := range outlets {
		if bay == i {
			people := len(s.People)
			q := FoodDeliveryDays * (people / len(outlets))
			for day := 0; day < FoodDeliveryDays; day++ {
				first := (s.Day + day) % len(outlets)
				if (n+len(outlets)-first)%len(outlets) < people%len(outlets) {
					q++
				}
			}
			return q
		}
	}
	return 0
}
