package main

import "math"

type Curve func(x float64) float64
type OpenCurve func(x, openness float64) float64
type BendFunc func(x float64) Vec3
type WidthFunc func(x float64) float64

type LeafType struct {
	Kind int
	A    int
	B    int
}

type Params struct {
	FlowerChance float64
	LeafChance   float64
	LeafType     LeafType

	FlowerShape      Curve
	LeafShape        Curve
	FlowerOpenCurve  OpenCurve
	FlowerColorCurve Curve

	FlowerColor ColorRange
	LeafColor   ColorRange
	InnerColor  ColorRange
	BranchColor ColorRange

	LeafLength    float64
	FlowerLength  float64
	PedicelLength float64
	LeafWidth     float64
	FlowerWidth   float64
	StemWidth     float64
	StemBend      float64
	StemLength    float64
	StemCount     int

	SheathLength float64
	SheathWidth  float64
	ShootCount   float64
	ShootLength  float64
	LeafPosition int

	FlowerPetal int
	InnerLength float64
	InnerWidth  float64
	InnerShape  Curve

	BranchWidth float64
	BranchTwist int
	BranchDepth int
	BranchFork  int

	FlowerWhorls       int
	FlowerPetalJitter  float64
	FlowerEdgeWave     float64
	FlowerCenterRadius float64
	FlowerBend         float64
}

type Generator struct {
	rng   *PRNG
	noise *Noise
}

func NewGenerator(seed string) *Generator {
	rng := NewPRNG(seed)
	return &Generator{rng: rng, noise: NewNoise(rng)}
}

func (g *Generator) genParams() Params {
	leafShapeMask := func(x float64) float64 { return math.Pow(math.Sin(pi*x), 0.5) }

	flowerChance := choose(g.rng,
		g.rng.Range(0.015, 0.08),
		g.rng.Range(0.025, 0.11),
		g.rng.Range(0, 0.04),
	)
	leafChance := choose(g.rng, 0, g.rng.Range(0, 0.1), g.rng.Range(0, 0.1))
	leafTypes := []LeafType{
		{Kind: 1, A: g.rng.Int(2, 5)},
		{Kind: 2, A: g.rng.Int(3, 7), B: g.rng.Int(3, 8)},
		{Kind: 2, A: g.rng.Int(3, 7), B: g.rng.Int(3, 8)},
	}
	leafType := leafTypes[g.rng.Int(0, len(leafTypes))]

	flowerShapeKind := g.rng.Int(0, 4)
	flowerRoundness := g.rng.Range(0.45, 1.15)
	flowerClaw := g.rng.Range(0.08, 0.24)
	flowerShoulder := g.rng.Range(0.25, 0.62)
	flowerShape := func(x float64) float64 {
		x = clamp(x, 0, 1)
		base := math.Pow(math.Sin(pi*x), flowerRoundness)
		claw := smoothstep(flowerClaw*0.3, flowerClaw, x)
		shoulder := smoothstep(flowerShoulder, 0.92, x)
		switch flowerShapeKind {
		case 0:
			return base * claw * (0.78 + 0.22*shoulder)
		case 1:
			return base * claw * (0.48 + 0.7*shoulder)
		case 2:
			return math.Pow(math.Sin(pi*x), flowerRoundness+0.35) * claw * (0.62 + 0.38*x)
		default:
			return base * claw * (0.72 + 0.18*math.Sin(pi*x))
		}
	}

	leafJaggedness := g.rng.Range(0.1, 40)
	leafPointyness := g.rng.Range(0.5, 1.5)
	var leafShape Curve
	if g.rng.Float64() < 0.5 {
		leafShape = func(x float64) float64 {
			return g.noise.Noise(x*leafJaggedness, flowerClaw*pi) * leafShapeMask(x)
		}
	} else {
		leafShape = func(x float64) float64 {
			return math.Pow(math.Sin(pi*x), leafPointyness)
		}
	}

	flowerColor, innerColor := g.naturalFlowerPalette()

	curveCoeff2 := [2]float64{g.rng.Float64() * pi, g.rng.Range(5, 15)}
	curveCoeff4 := [2]float64{g.rng.Float64() * 0.5, g.rng.Range(0.8, 1.2)}

	var flowerOpen OpenCurve
	if g.rng.Float64() < 0.5 {
		flowerOpen = func(x, op float64) float64 {
			if x < 0.1 {
				return 2 + op*curveCoeff2[1]
			}
			return g.noise.Noise(x*10, curveCoeff2[0])
		}
	} else {
		flowerOpen = func(x, op float64) float64 {
			if x < curveCoeff4[0] {
				return 0
			}
			return 10 - x*mapVal(op, 0, 1, 16, 20)*curveCoeff4[1]
		}
	}

	branchHue := g.rng.Range(30, 60)
	branchSaturation := g.rng.Range(0.18, 0.42)
	branchValue := g.rng.Range(0.38, 0.68)
	flowerLength := g.rng.Range(26, 62)
	flowerWidth := flowerLength * g.rng.Range(0.18, 0.42)
	petalChoices := []float64{5, 5, 6, 7, 8, 10, 12, 13}
	if g.rng.Float64() < 0.22 {
		petalChoices = []float64{12, 14, 16, 18, 21}
		flowerWidth *= 0.72
	}
	petalCount := int(choose(g.rng, petalChoices...))
	colorPow := g.rng.Range(0.65, 1.35)

	return Params{
		FlowerChance: flowerChance,
		LeafChance:   leafChance,
		LeafType:     leafType,

		FlowerShape:      flowerShape,
		LeafShape:        leafShape,
		FlowerOpenCurve:  flowerOpen,
		FlowerColorCurve: func(x float64) float64 { return math.Pow(clamp(x, 0, 1), colorPow) },

		FlowerColor: flowerColor,
		LeafColor: ColorRange{
			Min: HSVA{g.rng.Range(82, 132), g.rng.Range(0.28, 0.58), g.rng.Range(0.25, 0.46), g.rng.Range(0.82, 1)},
			Max: HSVA{g.rng.Range(92, 146), g.rng.Range(0.22, 0.52), g.rng.Range(0.38, 0.64), g.rng.Range(0.82, 1)},
		},

		LeafLength:    g.rng.Range(30, 100),
		FlowerLength:  flowerLength,
		PedicelLength: g.rng.Range(5, 30),
		LeafWidth:     g.rng.Range(5, 30),
		FlowerWidth:   flowerWidth,
		StemWidth:     g.rng.Range(2, 11),
		StemBend:      g.rng.Range(2, 16),
		StemLength:    g.rng.Range(300, 400),
		StemCount:     int(choose(g.rng, 2, 3, 4, 5)),

		SheathLength: choose(g.rng, 0, g.rng.Range(50, 100)),
		SheathWidth:  g.rng.Range(5, 15),
		ShootCount:   g.rng.Range(1, 7),
		ShootLength:  g.rng.Range(50, 180),
		LeafPosition: int(choose(g.rng, 1, 2)),

		FlowerPetal: petalCount,
		InnerLength: math.Min(g.rng.Range(0, 20), flowerLength*0.8),
		InnerWidth:  math.Min(choose(g.rng, 0, g.rng.Range(1, 8)), flowerWidth*0.8),
		InnerShape:  func(x float64) float64 { return math.Sin(pi * x) },
		InnerColor:  innerColor,

		BranchWidth: g.rng.Range(0.4, 1.3),
		BranchTwist: int(math.Round(g.rng.Range(2, 5))),
		BranchDepth: int(choose(g.rng, 3, 4)),
		BranchFork:  int(choose(g.rng, 4, 5, 6, 7)),
		BranchColor: ColorRange{
			Min: HSVA{branchHue, branchSaturation, branchValue, 1},
			Max: HSVA{branchHue, branchSaturation, branchValue, 1},
		},

		FlowerWhorls:       int(choose(g.rng, 1, 1, 2, 2, 3)),
		FlowerPetalJitter:  g.rng.Range(0.04, 0.16),
		FlowerEdgeWave:     g.rng.Range(0.15, 1.15),
		FlowerCenterRadius: clamp(flowerWidth*g.rng.Range(0.28, 0.58), 3.2, 12),
		FlowerBend:         flowerLength * g.rng.Range(0.015, 0.075),
	}
}

func choose(rng *PRNG, vals ...float64) float64 {
	return vals[rng.Int(0, len(vals))]
}

func (g *Generator) naturalFlowerPalette() (ColorRange, ColorRange) {
	family := g.rng.Float64()
	var base, tip HSVA

	switch {
	case family < 0.18:
		h := choose(g.rng, g.rng.Range(34, 52), g.rng.Range(330, 352))
		base = HSVA{h, g.rng.Range(0.08, 0.22), g.rng.Range(0.9, 0.98), g.rng.Range(0.9, 1)}
		tip = HSVA{h + g.rng.Range(-8, 8), g.rng.Range(0.02, 0.12), g.rng.Range(0.96, 1), g.rng.Range(0.86, 0.98)}
	case family < 0.45:
		h := choose(g.rng, g.rng.Range(335, 360), g.rng.Range(0, 14), g.rng.Range(316, 342))
		base = HSVA{h + g.rng.Range(-5, 5), g.rng.Range(0.34, 0.72), g.rng.Range(0.72, 0.94), g.rng.Range(0.9, 1)}
		tip = HSVA{h + g.rng.Range(-9, 9), g.rng.Range(0.22, 0.62), g.rng.Range(0.86, 1), g.rng.Range(0.86, 0.98)}
	case family < 0.68:
		h := choose(g.rng, g.rng.Range(18, 36), g.rng.Range(38, 56), g.rng.Range(8, 20))
		base = HSVA{h + g.rng.Range(-4, 4), g.rng.Range(0.52, 0.9), g.rng.Range(0.74, 0.94), g.rng.Range(0.9, 1)}
		tip = HSVA{h + g.rng.Range(-7, 7), g.rng.Range(0.38, 0.78), g.rng.Range(0.88, 1), g.rng.Range(0.86, 0.98)}
	case family < 0.92:
		h := choose(g.rng, g.rng.Range(265, 292), g.rng.Range(292, 326), g.rng.Range(228, 252))
		base = HSVA{h + g.rng.Range(-5, 5), g.rng.Range(0.28, 0.64), g.rng.Range(0.62, 0.88), g.rng.Range(0.9, 1)}
		tip = HSVA{h + g.rng.Range(-10, 10), g.rng.Range(0.2, 0.52), g.rng.Range(0.78, 0.98), g.rng.Range(0.86, 0.98)}
	default:
		h := g.rng.Range(318, 348)
		base = HSVA{h, g.rng.Range(0.46, 0.84), g.rng.Range(0.66, 0.9), g.rng.Range(0.9, 1)}
		tip = HSVA{h + g.rng.Range(-8, 8), g.rng.Range(0.34, 0.72), g.rng.Range(0.82, 0.98), g.rng.Range(0.86, 0.98)}
	}

	centerHue := choose(g.rng, g.rng.Range(30, 44), g.rng.Range(24, 36), g.rng.Range(38, 48))
	center := ColorRange{
		Min: HSVA{centerHue, g.rng.Range(0.28, 0.66), g.rng.Range(0.48, 0.72), 1},
		Max: HSVA{centerHue + g.rng.Range(-6, 6), g.rng.Range(0.22, 0.56), g.rng.Range(0.7, 0.92), 1},
	}

	return ColorRange{Min: base, Max: tip}, center
}
