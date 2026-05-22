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
	flowerShapeMask := func(x float64) float64 { return math.Pow(math.Sin(pi*x), 0.2) }
	leafShapeMask := func(x float64) float64 { return math.Pow(math.Sin(pi*x), 0.5) }

	flowerChance := choose(g.rng,
		g.rng.Range(0, 0.08),
		g.rng.Range(0, 0.03),
	)
	leafChance := choose(g.rng, 0, g.rng.Range(0, 0.1), g.rng.Range(0, 0.1))
	leafTypes := []LeafType{
		{Kind: 1, A: g.rng.Int(2, 5)},
		{Kind: 2, A: g.rng.Int(3, 7), B: g.rng.Int(3, 8)},
		{Kind: 2, A: g.rng.Int(3, 7), B: g.rng.Int(3, 8)},
	}
	leafType := leafTypes[g.rng.Int(0, len(leafTypes))]

	flowerShapeNoiseSeed := g.rng.Float64() * pi
	flowerJaggedness := g.rng.Range(0.5, 8)
	flowerShape := func(x float64) float64 {
		return g.noise.Noise(x*flowerJaggedness, flowerShapeNoiseSeed) * flowerShapeMask(x)
	}

	leafJaggedness := g.rng.Range(0.1, 40)
	leafPointyness := g.rng.Range(0.5, 1.5)
	var leafShape Curve
	if g.rng.Float64() < 0.5 {
		leafShape = func(x float64) float64 {
			return g.noise.Noise(x*leafJaggedness, flowerShapeNoiseSeed) * leafShapeMask(x)
		}
	} else {
		leafShape = func(x float64) float64 {
			return math.Pow(math.Sin(pi*x), leafPointyness)
		}
	}

	flowerHue0 := math.Mod(g.rng.Range(0, 180)-130+360, 360)
	flowerHue1 := math.Floor(math.Mod(flowerHue0+g.rng.Range(-70, 70)+360, 360))
	flowerValue0 := math.Min(1, g.rng.Range(0.5, 1.3))
	flowerValue1 := math.Min(1, g.rng.Range(0.5, 1.3))
	flowerSaturation0 := g.rng.Range(0, 1.1-flowerValue0)
	flowerSaturation1 := g.rng.Range(0, 1.1-flowerValue1)

	curveCoeff0 := [2]float64{g.rng.Range(-0.5, 0.5), g.rng.Range(5, 10)}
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

	innerHue := g.rng.Range(0, 60)
	branchHue := g.rng.Range(30, 60)
	branchSaturation := g.rng.Range(0.05, 0.3)
	branchValue := g.rng.Range(0.7, 0.9)
	flowerWidth := g.rng.Range(5, 30)
	flowerLength := g.rng.Range(5, 55)

	return Params{
		FlowerChance: flowerChance,
		LeafChance:   leafChance,
		LeafType:     leafType,

		FlowerShape:      flowerShape,
		LeafShape:        leafShape,
		FlowerOpenCurve:  flowerOpen,
		FlowerColorCurve: func(x float64) float64 { return sigmoid(x+curveCoeff0[0], curveCoeff0[1]) },

		FlowerColor: ColorRange{
			Min: HSVA{flowerHue0, flowerSaturation0, flowerValue0, g.rng.Range(0.8, 1)},
			Max: HSVA{flowerHue1, flowerSaturation1, flowerValue1, g.rng.Range(0.5, 1)},
		},
		LeafColor: ColorRange{
			Min: HSVA{g.rng.Range(10, 200), g.rng.Range(0.05, 0.4), g.rng.Range(0.3, 0.7), g.rng.Range(0.8, 1)},
			Max: HSVA{g.rng.Range(10, 200), g.rng.Range(0.05, 0.4), g.rng.Range(0.3, 0.7), g.rng.Range(0.8, 1)},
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

		FlowerPetal: int(math.Round(mapVal(flowerWidth, 5, 50, 10, 3))),
		InnerLength: math.Min(g.rng.Range(0, 20), flowerLength*0.8),
		InnerWidth:  math.Min(choose(g.rng, 0, g.rng.Range(1, 8)), flowerWidth*0.8),
		InnerShape:  func(x float64) float64 { return math.Sin(pi * x) },
		InnerColor: ColorRange{
			Min: HSVA{innerHue, g.rng.Range(0.1, 0.7), g.rng.Range(0.5, 0.9), g.rng.Range(0.8, 1)},
			Max: HSVA{innerHue, g.rng.Range(0.1, 0.7), g.rng.Range(0.5, 0.9), g.rng.Range(0.5, 1)},
		},

		BranchWidth: g.rng.Range(0.4, 1.3),
		BranchTwist: int(math.Round(g.rng.Range(2, 5))),
		BranchDepth: int(choose(g.rng, 3, 4)),
		BranchFork:  int(choose(g.rng, 4, 5, 6, 7)),
		BranchColor: ColorRange{
			Min: HSVA{branchHue, branchSaturation, branchValue, 1},
			Max: HSVA{branchHue, branchSaturation, branchValue, 1},
		},
	}
}

func choose(rng *PRNG, vals ...float64) float64 {
	return vals[rng.Int(0, len(vals))]
}
