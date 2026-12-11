package robinson

// Coordinates are shared with the island relief in view/island.svg. Index zero is
// the landing in existing saves. Only connected landmarks can be visited.
type IslandPlace struct {
	Name string
	X, Y int
}

var IslandPlaces = [...]IslandPlace{
	{"Shipwreck Beach", 31, 9}, {"Cedar Woods", 17, 17}, {"River Ford", 31, 21}, {"East Bluff", 46, 16},
	{"Tide Pools", 8, 26}, {"Fern Hollow", 19, 32}, {"Twin Falls", 36, 31}, {"Cloud Peak", 47, 27},
	{"Heron Marsh", 14, 43}, {"Lake Isle", 30, 42}, {"Basalt Caves", 49, 41}, {"South Cape", 35, 54},
}
var IslandTrails = [...][2]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}, {1, 5}, {2, 5}, {2, 6}, {3, 7}, {5, 8}, {5, 9}, {6, 9}, {6, 7}, {6, 10}, {9, 11}}

func (c *Camp) TravelIsland(to int) bool {
	if !c.IslandMap {
		return false
	}
	for _, trail := range IslandTrails {
		if trail == [2]int{c.IslandAt, to} || trail == [2]int{to, c.IslandAt} {
			c.IslandAt = to
			return true
		}
	}
	return false
}

// IslandRoute returns successive stops after from, including to.
func IslandRoute(from, to int) []int {
	if from == to || from < 0 || to < 0 || from >= len(IslandPlaces) || to >= len(IslandPlaces) {
		return nil
	}
	var previous [len(IslandPlaces)]int
	for i := range previous {
		previous[i] = -1
	}
	previous[from] = from
	queue := []int{from}
	for head := 0; head < len(queue); head++ {
		for _, edge := range IslandTrails {
			next := -1
			switch queue[head] {
			case edge[0]:
				next = edge[1]
			case edge[1]:
				next = edge[0]
			}
			if next < 0 || previous[next] >= 0 {
				continue
			}
			previous[next] = queue[head]
			if next == to {
				var route []int
				for n := to; n != from; n = previous[n] {
					route = append(route, n)
				}
				for i, j := 0, len(route)-1; i < j; i, j = i+1, j-1 {
					route[i], route[j] = route[j], route[i]
				}
				return route
			}
			queue = append(queue, next)
		}
	}
	return nil
}
