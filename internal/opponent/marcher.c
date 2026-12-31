//go:build cgo && !js

#include <stdlib.h>
#if defined(__ANDROID__) && __ANDROID_API__ < 28
// aligned_alloc isn't available on the Android API 23 baseline.
static void *android_aligned(size_t alignment, size_t size) {
    void *p = NULL;
    return posix_memalign(&p, alignment, size) ? NULL : p;
}
#define aligned_alloc android_aligned
#endif

#include "../../third_party/marcher/src/engine/board_search.c"

int checker_move(unsigned long long red, unsigned long long black,
                 unsigned long long red_kings, unsigned long long black_kings,
                 int player, int chain, int depth, int ms) {
    // Searches may be discarded or resumed after process death. A previous
    // request is not evidence of a played move. STMPCK tracks repetitions.
    GAME_HISTORY_LEN = 0;
    struct search_info *r = start_board_search(red, black, red_kings, black_kings,
                                               player, ms / 1000.0f, depth, chain);
    int move = r->best_move;
    end_board_search(r->evaler);
    free(r);
    // Keep the next search independent of the previous game and difficulty.
    free_hash_table(GLOBAL_HASH_TABLE);
    GLOBAL_HASH_TABLE = NULL;
    return move;
}
