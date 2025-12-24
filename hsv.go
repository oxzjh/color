package color

import "math"

func Hsv2rgb(h, s, v float64) (float64, float64, float64) {
	if s == 0 {
		return v, v, v
	}
	i, f := math.Modf(h * 6)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	switch i {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	}
	return v, p, q
}

func Rgb2hsv(r, g, b float64) (float64, float64, float64) {
	max := math.Max(math.Max(r, g), b)
	min := math.Min(math.Min(r, g), b)

	if max == min || max == 0 {
		return 0, 0, r
	}

	d := max - min
	var h float64

	switch max {
	case g:
		h = (b-r)/(d*6) + 1.0/3.0
	case b:
		h = (r-g)/(d*6) + 2.0/3.0
	default:
		h = (g - b) / (d * 6)
		if h < 0 {
			h += 1
		}
	}
	return h, d / max, max
}
