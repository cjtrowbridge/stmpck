package lofiradio

import (
	"io"
	"testing"
)

func TestAlbumAndShuffle(t *testing.T) {
	if len(tracks) != 16 {
		t.Fatalf("got %d tracks", len(tracks))
	}
	var r Radio
	for round := 0; round < 3; round++ {
		seen := map[string]bool{}
		for range tracks {
			next := r.next()
			if seen[next] || next == r.current {
				t.Fatal("repeated track", next)
			}
			r.current = next
			seen[next] = true
		}
	}
	var bytes int64
	for _, name := range tracks {
		s, err := openTrack(name)
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(io.Discard, s)
		if err != nil || n < 24000*4*60 {
			t.Fatalf("%s: %d bytes, %v", name, n, err)
		}
		bytes += n
	}
	if secs := bytes / (sampleRate * 4); secs != 2663 {
		t.Fatalf("decoded album length %d s", secs)
	}
}
