//go:build cgo && !js

package opponent

/*
#cgo CFLAGS: -DNNUE_NO_SIMD=1 -DPRINT_OUTPUT=0 -DUSE_ENDGAME_DB=0 -DTT_ENTRIES_LOG2=19
#cgo LDFLAGS: -lm
int checker_move(unsigned long long, unsigned long long, unsigned long long, unsigned long long, int, int, int, int);
*/
import "C"
import "sync"

// Marcher owns process-global history and tables. Never overlap calls.
var marcherLock sync.Mutex

func marcher(bits [4]uint64, player, chain, depth, ms int) int {
	marcherLock.Lock()
	defer marcherLock.Unlock()
	return int(C.checker_move(C.ulonglong(bits[0]), C.ulonglong(bits[1]), C.ulonglong(bits[2]), C.ulonglong(bits[3]), C.int(player), C.int(chain), C.int(depth), C.int(ms)))
}
