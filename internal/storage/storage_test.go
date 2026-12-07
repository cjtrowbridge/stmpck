package storage

import (
	"os"
	"path/filepath"
	"testing"

	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/play"
	"time"
)

func TestAtomicSaveAndCorruptRecovery(t *testing.T) {
	s := Store{Root: t.TempDir()}
	c := play.NewCollection()
	c.New(0, 0, 1)
	first, _ := c.Encode()
	if err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	c.Merge.Move(0)
	second, _ := c.Encode()
	if err := s.Save(second); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || got.Merge.Cells != c.Merge.Cells {
		t.Fatal("roundtrip", err)
	}
	if err = os.WriteFile(filepath.Join(s.Root, "games.json"), []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err = s.Load()
	want, _ := play.Decode(first)
	if err != nil || got.Merge.Cells != want.Merge.Cells {
		t.Fatal("backup recovery", err)
	}
	if err = s.Save([]byte("invalid")); err == nil {
		t.Fatal("invalid data overwrote saves")
	}
	if err = s.Save(second); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Load(); err != nil {
		t.Fatal(err)
	}
}

func TestGrowingSettlementSave(t *testing.T) {
	store := Store{Root: t.TempDir()}
	collection := play.NewCollection()
	collection.New(play.ArcologyID, 0, 1)
	start := time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC)
	for month := 0; month < 5000; month++ {
		date := start.AddDate(0, month, 0)
		collection.Arcology.Months = append(collection.Arcology.Months, arcology.MonthAccounts{Month: date.Format("2006-01"), Since: date.Format(time.DateOnly), Rent: int64(month)})
	}
	data, err := collection.Encode()
	if err != nil || len(data) <= 1<<20 {
		t.Fatalf("expected large history: bytes=%d err=%v", len(data), err)
	}
	if err := store.Save(data); err != nil {
		t.Fatal(err)
	}
	restored, err := store.Load()
	if err != nil || len(restored.Arcology.Months) != len(collection.Arcology.Months) || restored.Arcology.Months[len(restored.Arcology.Months)-1].Rent != 4999 {
		t.Fatal("history did not round trip", err)
	}
}
