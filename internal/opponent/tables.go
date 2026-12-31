package opponent

import (
	"blunder/engine"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
)

// Blunder's InitTables searches for slider multipliers on each cold start.
// Load exactly its deterministic outputs once, before the first chess search.
// Regenerate and compare with TestBlunderTables when changing engine versions.
//
//go:embed blunder-tables.gz
var compressedTables []byte

func chessTables() []any {
	return []any{
		&engine.ClearRank, &engine.ClearFile, &engine.MaskRank, &engine.MaskFile,
		&engine.KingMoves, &engine.KnightMoves, &engine.PawnAttacks, &engine.PawnPushes,
		&engine.RookMagics, &engine.BishopMagics, &engine.RookMoves, &engine.BishopMoves,
	}
}
func loadTables() {
	r, err := gzip.NewReader(bytes.NewReader(compressedTables))
	if err != nil {
		panic(err)
	}
	defer r.Close()
	for _, table := range chessTables() {
		if err := binary.Read(r, binary.LittleEndian, table); err != nil {
			panic(err)
		}
	}
}
