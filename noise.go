package main

import "math"

type Noise struct {
	rng            *PRNG
	perlin         []float64
	octaves        int
	ampFalloff     float64
	explicitSeeded bool
}

func NewNoise(rng *PRNG) *Noise {
	return &Noise{rng: rng, octaves: 4, ampFalloff: 0.5}
}

func (n *Noise) Noise(x float64, yz ...float64) float64 {
	y, z := 0.0, 0.0
	if len(yz) > 0 {
		y = yz[0]
	}
	if len(yz) > 1 {
		z = yz[1]
	}
	if n.perlin == nil {
		n.perlin = make([]float64, perlinSize+1)
		for i := range n.perlin {
			n.perlin[i] = n.rng.Float64()
		}
	}
	if x < 0 {
		x = -x
	}
	if y < 0 {
		y = -y
	}
	if z < 0 {
		z = -z
	}

	xi, yi, zi := int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))
	xf, yf, zf := x-float64(xi), y-float64(yi), z-float64(zi)
	r := 0.0
	ampl := 0.5

	for o := 0; o < n.octaves; o++ {
		of := xi + (yi << perlinYWrapB) + (zi << perlinZWrapB)
		rxf, ryf := scaledCosine(xf), scaledCosine(yf)

		n1 := n.perlin[of&perlinSize]
		n1 += rxf * (n.perlin[(of+1)&perlinSize] - n1)
		n2 := n.perlin[(of+perlinYWrap)&perlinSize]
		n2 += rxf * (n.perlin[(of+perlinYWrap+1)&perlinSize] - n2)
		n1 += ryf * (n2 - n1)

		of += perlinZWrap
		n2 = n.perlin[of&perlinSize]
		n2 += rxf * (n.perlin[(of+1)&perlinSize] - n2)
		n3 := n.perlin[(of+perlinYWrap)&perlinSize]
		n3 += rxf * (n.perlin[(of+perlinYWrap+1)&perlinSize] - n3)
		n2 += ryf * (n3 - n2)
		n1 += scaledCosine(zf) * (n2 - n1)

		r += n1 * ampl
		ampl *= n.ampFalloff
		xi <<= 1
		yi <<= 1
		zi <<= 1
		xf *= 2
		yf *= 2
		zf *= 2
		if xf >= 1 {
			xi++
			xf--
		}
		if yf >= 1 {
			yi++
			yf--
		}
		if zf >= 1 {
			zi++
			zf--
		}
	}
	return r
}

const (
	perlinYWrapB = 4
	perlinYWrap  = 1 << perlinYWrapB
	perlinZWrapB = 8
	perlinZWrap  = 1 << perlinZWrapB
	perlinSize   = 4095
)

func scaledCosine(i float64) float64 {
	return 0.5 * (1 - math.Cos(i*math.Pi))
}
