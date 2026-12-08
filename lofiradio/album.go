// Package lofiradio plays HoliznaCC0's bundled Public Domain Lofi album.
package lofiradio

import (
	"bytes"
	"embed"
	"encoding/binary"
	"errors"
	"io/fs"
	"strings"

	"github.com/pion/opus"
	"github.com/pion/opus/pkg/oggreader"
)

const Artist = "HoliznaCC0"
const AlbumURL = "https://freemusicarchive.org/music/holiznacc0/public-domain-lofi"
const sampleRate = 24000

//go:embed tracks/*.opus NOTICE.txt
var album embed.FS

var tracks, _ = fs.Glob(album, "tracks/*.opus")

// Each embedded file holds one mono stream of 20 ms Opus packets.
type stream struct {
	reader            *oggreader.OggReader
	decoder           opus.Decoder
	samples           [480]int16
	stereo            [480 * 4]byte
	pending           []byte
	position, preSkip int64
}

func openTrack(name string) (*stream, error) {
	data, err := album.Open(name)
	if err != nil {
		return nil, err
	}
	r, head, err := oggreader.NewWith(data)
	if err != nil {
		return nil, err
	}
	tags, _, err := r.ParseNextPacket()
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(tags, []byte("OpusTags")) || head.Channels != 1 {
		return nil, errors.New("invalid radio track header")
	}
	d, err := opus.NewDecoderWithOutput(sampleRate, 1)
	if err != nil {
		return nil, err
	}
	return &stream{reader: r, decoder: d, preSkip: int64(head.PreSkip) / 2}, nil
}

func (s *stream) Read(out []byte) (int, error) {
	if len(out) == 0 {
		return 0, nil
	}
	for len(s.pending) == 0 {
		packet, page, err := s.reader.ParseNextPacket()
		if err != nil {
			return 0, err
		}
		n, err := s.decoder.DecodeToInt16(packet, s.samples[:])
		if err != nil {
			return 0, err
		}
		// Ogg granules use 48 kHz units, including encoder delay and end padding.
		end := min(int64(n), int64(page.GranulePosition/2)-s.position)
		start := max(int64(0), s.preSkip-s.position)
		count := 0
		for i := start; i < end; i++ {
			v := uint16(s.samples[i])
			binary.LittleEndian.PutUint32(s.stereo[count:], uint32(v)<<16|uint32(v))
			count += 4
		}
		s.position += int64(n)
		s.pending = s.stereo[:count]
	}
	n := copy(out, s.pending)
	s.pending = s.pending[n:]
	return n, nil
}

func title(path string) string {
	_, name, _ := strings.Cut(path, " ")
	return strings.TrimSuffix(name, ".opus")
}
