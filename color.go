package main

import (
	"image/color"
	"math"
)

type HSVA struct {
	H float64
	S float64
	V float64
	A float64
}

type ColorRange struct {
	Min HSVA
	Max HSVA
}

func rgba(r, g, b, a float64) color.NRGBA {
	return color.NRGBA{
		R: uint8(clamp(math.Floor(r), 0, 255)),
		G: uint8(clamp(math.Floor(g), 0, 255)),
		B: uint8(clamp(math.Floor(b), 0, 255)),
		A: uint8(clamp(a*255, 0, 255)),
	}
}

func hsv(c HSVA) color.NRGBA {
	h := math.Mod(c.H, 360)
	if h < 0 {
		h += 360
	}
	s := clamp(c.S, 0, 1)
	v := clamp(c.V, 0, 1)
	a := clamp(c.A, 0, 1)

	chroma := v * s
	x := chroma * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - chroma

	var rv, gv, bv float64
	switch int(math.Floor(h / 60)) {
	case 0:
		rv, gv, bv = chroma, x, 0
	case 1:
		rv, gv, bv = x, chroma, 0
	case 2:
		rv, gv, bv = 0, chroma, x
	case 3:
		rv, gv, bv = 0, x, chroma
	case 4:
		rv, gv, bv = x, 0, chroma
	default:
		rv, gv, bv = chroma, 0, x
	}
	return rgba((rv+m)*255, (gv+m)*255, (bv+m)*255, a)
}

func lerpColor(cr ColorRange, p float64) color.NRGBA {
	p = clamp(p, 0, 1)
	return hsv(HSVA{
		H: lerpHue(cr.Min.H, cr.Max.H, p),
		S: mapVal(p, 0, 1, cr.Min.S, cr.Max.S),
		V: mapVal(p, 0, 1, cr.Min.V, cr.Max.V),
		A: mapVal(p, 0, 1, cr.Min.A, cr.Max.A),
	})
}
