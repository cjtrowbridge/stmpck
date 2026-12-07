package arcology

import (
	"math"
	"testing"
	"time"
)

func TestSacramentoMoonAlmanac(t *testing.T) {
	// Fred Espenak, 2016 Sky Event Almanac. Published event times in UT.
	for _, tc := range []struct {
		utc    string
		lit    float64
		waxing bool
	}{
		{"2016-12-07T09:03:00Z", .5, true}, {"2016-12-14T00:06:00Z", 1, false},
		{"2016-12-21T01:56:00Z", .5, false}, {"2016-12-29T06:53:00Z", 0, false},
	} {
		at, _ := time.Parse(time.RFC3339, tc.utc)
		d := float64(at.Unix())/86400 - 10957.5
		sky := skyAt(d)
		if math.Abs(sky.Lit-tc.lit) > .012 {
			t.Errorf("%s fraction %.4f", tc.utc, sky.Lit)
		}
		if tc.lit == .5 && (skyAt(d+.5).Lit > sky.Lit) != tc.waxing {
			t.Error("quarter direction", tc.utc)
		}
	}
}

func TestSacramentoHorizonAndLimb(t *testing.T) {
	s := New(true)
	s.CalendarStart = "2016-12-03"
	if s.Sky().Sun.Height() >= 0 {
		t.Fatal("midnight sun")
	}
	s.DayTick = DayTicks / 2
	if alt := math.Asin(s.Sky().Sun.Height()) / radians; alt < 27 || alt > 31 {
		t.Fatal("winter noon", alt)
	}
	s.DayTick = 18 * DayTicks / 24
	sky := s.Sky()
	if sky.Moon.Height() <= 0 || sky.Sun.Height() >= 0 || sky.Lit < .10 || sky.Lit > .30 {
		t.Fatal("evening crescent", sky)
	}
	// Compare the analytic limb direction with a projected step along the great circle.
	m, u := sky.Moon, sky.Sun
	v := SkyDirection{m.X + .0001*u.X, m.Y + .0001*u.Y, m.Z + .0001*u.Z}
	norm := math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
	v = SkyDirection{v.X / norm, v.Y / norm, v.Z / norm}
	x, y := m.Horizon()
	tx, ty := v.Horizon()
	if math.Cos(sky.LimbAngle-math.Atan2(ty-y, tx-x)) < .9999 {
		t.Fatal("bright limb faces away")
	}
	if h := math.Asin(sky.Rotate(0, 0, 1).Height()) / radians; math.Abs(h-38.58) > .001 {
		t.Fatal("pole altitude", h)
	}
}

func TestSolarTrackAcrossSeasons(t *testing.T) {
	s := New(true)
	for _, date := range []string{"2016-12-21", "2017-06-21"} {
		s.CalendarStart = date
		s.DayTick = DayTicks * 8 / 24
		morningX, morningY := s.Sky().Sun.Horizon()
		s.DayTick = DayTicks / 2
		noonX, noonY := s.Sky().Sun.Horizon()
		s.DayTick = DayTicks * 16 / 24
		eveningX, eveningY := s.Sky().Sun.Horizon()
		if !(morningX < noonX && noonX < eveningX && noonY < morningY && noonY < eveningY) {
			t.Fatal("sunrise-to-sunset path", date)
		}
	}
}

func TestMountainSnowSeason(t *testing.T) {
	s := New(true)
	for date, want := range map[string]bool{"2016-08-31": false, "2016-09-01": true, "2017-02-28": true, "2017-03-01": false} {
		s.CalendarStart = date
		if s.Sky().SnowSeason != want {
			t.Fatal(date)
		}
	}
}

func TestSacramentoLunarTrack(t *testing.T) {
	// JPL Horizons, observer 38.58 N, 121.49 W, airless, 14 December 2016 UTC.
	for i, expected := range [][2]float64{{91.396396, 31.596459}, {165.357886, 69.251931}, {261.670895, 40.136594}} {
		d := float64(time.Date(2016, 12, 14, 4+4*i, 0, 0, 0, time.UTC).Unix())/86400 - 10957.5
		x, y := skyAt(d).Moon.Horizon()
		if math.Abs(180+90*x-expected[0]) > .7 || math.Abs(-90*y-expected[1]) > .4 {
			t.Fatalf("lunar horizon %v: az %.2f alt %.2f", i, 180+90*x, -90*y)
		}
	}
}
