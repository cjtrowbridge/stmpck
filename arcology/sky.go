package arcology

import "math"

const radians = math.Pi / 180
const latitude = 38.58 * radians
const longitude = -121.49

// SkyDirection uses the equatorial axes at Sacramento's local meridian.
// X is on the upper meridian, Y is westward, Z points to the north pole.
type SkyDirection struct{ X, Y, Z float64 }

func (v SkyDirection) Height() float64 { return v.X*math.Cos(latitude) + v.Z*math.Sin(latitude) }

// Local south-facing elevation view, west to the right and altitude increasing upward.
func (v SkyDirection) Horizon() (float64, float64) {
	south := v.X*math.Sin(latitude) - v.Z*math.Cos(latitude)
	return math.Atan2(v.Y, south) / (math.Pi / 2), -math.Asin(max(-1., min(1., v.Height()))) / (math.Pi / 2)
}

// Polar stereographic projection. The pole stays fixed as sidereal time advances.
func (v SkyDirection) Chart() (float64, float64) { return v.Y / (1 + v.Z), v.X / (1 + v.Z) }

type NightSky struct {
	SinTime, CosTime float64
	Sun, Moon        SkyDirection
	SnowSeason       bool
	Lit              float64
	LimbAngle        float64 // Screen angle towards the Sun at the Moon on the chart.
}

func (v NightSky) Rotate(x, y, z float64) SkyDirection {
	return SkyDirection{v.CosTime*x + v.SinTime*y, v.SinTime*x - v.CosTime*y, z}
}

func sind(deg float64) float64 { return math.Sin(deg * radians) }

func (v NightSky) ecliptic(lon, lat float64) SkyDirection {
	sl, cl := math.Sincos(lon * radians)
	sb, cb := math.Sincos(lat * radians)
	const tilt = 23.4393 * radians
	return v.Rotate(cb*cl, cb*sl*math.Cos(tilt)-sb*math.Sin(tilt), cb*sl*math.Sin(tilt)+sb*math.Cos(tilt))
}

// Days since J2000. The settlement clock uses 24-hour Pacific standard days.
func (s *Settlement) Sky() NightSky {
	date := s.civilDate()
	d := float64(date.Unix())/86400 - 10957.5 + 8.0/24 + float64(s.DayTick)/DayTicks
	sky := skyAt(d)
	sky.SnowSeason = date.Month() >= 9 || date.Month() <= 2
	return sky
}

func skyAt(d float64) NightSky {
	sn, cs := math.Sincos((280.460618 + 360.985647366*d + longitude) * radians)
	sky := NightSky{SinTime: sn, CosTime: cs}
	anomaly := 357.5291 + .98560028*d
	solarMean := 280.46646 + .98564736*d
	sky.Sun = sky.ecliptic(solarMean+1.9146*sind(anomaly)+.0200*sind(2*anomaly), 0)

	// Leading periodic terms in lunar longitude and latitude (degrees).
	mean := 218.31645 + 13.17639648*d
	m := 134.9634 + 13.06499295*d
	elong := 297.8502 + 12.19074912*d
	f := 93.2721 + 13.22935024*d
	lon := mean + 6.289*sind(m) + 1.274*sind(2*elong-m) + .658*sind(2*elong) + .214*sind(2*m) - .186*sind(anomaly) - .114*sind(2*f)
	lat := 5.128*sind(f) + .280*sind(m+f) + .277*sind(m-f) + .173*sind(2*elong-f)
	moon := sky.ecliptic(lon, lat)
	sun := sky.Sun
	cosElong := moon.X*sun.X + moon.Y*sun.Y + moon.Z*sun.Z
	sky.Lit = (1 - min(1., max(-1., cosElong))) / 2

	// Subtract the observer's geocentric displacement in lunar distance units.
	distance := 385001. - 20905*math.Cos(m*radians)
	moon.X -= 6371. / distance * math.Cos(latitude)
	moon.Z -= 6371. / distance * math.Sin(latitude)
	norm := math.Sqrt(moon.X*moon.X + moon.Y*moon.Y + moon.Z*moon.Z)
	moon = SkyDirection{moon.X / norm, moon.Y / norm, moon.Z / norm}
	sky.Moon = moon
	// Differentiate the projection along the tangent toward the Sun.
	dot := moon.X*sun.X + moon.Y*sun.Y + moon.Z*sun.Z
	tangent := SkyDirection{sun.X - dot*moon.X, sun.Y - dot*moon.Y, sun.Z - dot*moon.Z}
	south := moon.X*math.Sin(latitude) - moon.Z*math.Cos(latitude)
	ds := tangent.X*math.Sin(latitude) - tangent.Z*math.Cos(latitude)
	horizontal := math.Hypot(south, moon.Y)
	dx, dy := south*tangent.Y-moon.Y*ds, -horizontal*tangent.Height()
	sky.LimbAngle = math.Atan2(dy, dx)
	return sky
}
