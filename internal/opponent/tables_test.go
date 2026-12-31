package opponent

import (
	"blunder/engine"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"flag"
	"os"
	"testing"
)

var writeTables = flag.Bool("write-tables", false, "regenerate the bundled Blunder tables")

func TestBlunderTables(t *testing.T) {
	engine.InitBitboards()
	engine.InitTables()
	encode := func() []byte {
		var buf bytes.Buffer
		for _, table := range chessTables() {
			if err := binary.Write(&buf, binary.LittleEndian, table); err != nil {
				t.Fatal(err)
			}
		}
		return buf.Bytes()
	}
	want := encode()
	if *writeTables {
		var out bytes.Buffer
		w, _ := gzip.NewWriterLevel(&out, gzip.BestCompression)
		if _, err := w.Write(want); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("blunder-tables.gz", out.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	loadTables()
	if !bytes.Equal(want, encode()) {
		t.Fatal("Blunder move tables need regeneration")
	}
}
