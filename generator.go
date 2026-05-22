package main

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"
)

type Options struct {
	Seed string
	Size int
}

func Generate(opts Options) (image.Image, error) {
	if opts.Size == 0 {
		opts.Size = 600
	}
	g := NewGenerator(opts.Seed)
	canvas := g.generate600()
	if opts.Size == 600 {
		return canvas.Image(), nil
	}
	dc := gg.NewContext(opts.Size, opts.Size)
	scale := float64(opts.Size) / 600
	dc.Scale(scale, scale)
	dc.DrawImage(canvas.Image(), 0, 0)
	return dc.Image(), nil
}

func (g *Generator) generate600() *Layer {
	canvas := NewLayer(600, 600)
	paper := g.paper([3]float64{0.98, 0.91, 0.74}, 20, 1)
	for x := 0; x < canvas.Width(); x += paper.Width() {
		for y := 0; y < canvas.Height(); y += paper.Height() {
			canvas.DrawImage(paper.Image(), x, y)
		}
	}
	if g.rng.Float64() <= 0.5 {
		g.woody(canvas, 300, 550, g.genParams())
	} else {
		g.herbal(canvas, 300, 600, g.genParams())
	}
	canvas.Border(squircle(0.98, 3))
	return canvas
}

func (g *Generator) paper(col [3]float64, tex, spr float64) *Layer {
	layer := NewLayer(512, 512)
	img := layer.Image()
	reso := 512
	for i := 0; i < reso/2+1; i++ {
		for j := 0; j < reso/2+1; j++ {
			c := 255 - g.noise.Noise(float64(i)*0.1, float64(j)*0.1)*tex*0.5
			c -= g.rng.Float64() * tex
			r := c * col[0]
			gr := c * col[1]
			b := c * col[2]
			if g.noise.Noise(float64(i)*0.04, float64(j)*0.04, 2)*g.rng.Float64()*spr > 0.7 || g.rng.Float64() < 0.005*spr {
				r = c * 0.7
				gr = c * 0.5
				b = c * 0.2
			}
			pix := rgba(r, gr, b, 1)
			points := [][2]int{{i, j}, {reso - i, j}, {i, reso - j}, {reso - i, reso - j}}
			for _, p := range points {
				if p[0] >= 0 && p[0] < reso && p[1] >= 0 && p[1] < reso {
					img.Set(p[0], p[1], pix)
				}
			}
		}
	}
	return layer
}

func (g *Generator) woody(ctx *Layer, xof, yof float64, par Params) {
	cwid := 1200
	lay0 := NewLayer(cwid, cwid)
	lay1 := NewLayer(cwid, cwid)

	segments := g.branch(lay0, float64(cwid)*0.5, float64(cwid)*0.7, V(pi/2, 0, 0), 400, 40, par.BranchWidth, par.BranchTwist, par.BranchColor, par.BranchDepth, par.BranchFork)
	for i, seg := range segments {
		if float64(i)/float64(len(segments)) <= 0.1 {
			continue
		}
		for j, pt := range seg.Points {
			if g.rng.Float64() < par.LeafChance {
				g.leaf(lay0, pt.X, pt.Y,
					V(g.rng.Range(-1, 1)*pi, g.rng.Range(-1, 1)*pi, 0),
					par.LeafLength*g.rng.Range(0.8, 1.2), 40,
					func(x float64) float64 { return par.LeafShape(x) * par.LeafWidth },
					par.LeafType, false, par.LeafColor, nil,
					func(x float64) Vec3 {
						return V(
							mapVal(g.noise.Noise(x, float64(i)), 0, 1, -1, 1)*5,
							0,
							mapVal(g.noise.Noise(x, float64(i)+pi), 0, 1, -1, 1)*5,
						)
					})
			}
			if g.rng.Float64() < par.FlowerChance {
				hr := V(g.rng.Range(-1, 1)*pi, g.rng.Range(-1, 1)*pi, 0)
				pedicel := g.stem(lay0, pt.X, pt.Y, hr, par.PedicelLength, 40,
					func(x float64) float64 { return math.Sin(x*pi)*x*2 + 1 },
					ColorRange{Min: HSVA{50, 1, 0.9, 1}, Max: HSVA{50, 1, 0.9, 1}},
					func(float64) Vec3 { return V(0, 0, 0) })
				op := g.rng.Float64()
				hhr := grot(pedicel, -1)
				end := pedicel[len(pedicel)-1]
				for k := 0; k < par.FlowerPetal; k++ {
					rot := V(hhr.X, hhr.Y, hhr.Z+float64(k)/float64(par.FlowerPetal)*pi*2)
					g.leaf(lay1, pt.X+end.X, pt.Y+end.Y, rot,
						par.FlowerLength*g.rng.Range(0.7, 1.3), 40,
						func(x float64) float64 { return par.FlowerShape(x) * par.FlowerWidth },
						LeafType{}, true, par.FlowerColor, par.FlowerColorCurve,
						func(x float64) Vec3 { return V(par.FlowerOpenCurve(x, op), 0, 0) })
					g.leaf(lay1, pt.X+end.X, pt.Y+end.Y, rot,
						par.InnerLength*g.rng.Range(0.8, 1.2), 40,
						func(x float64) float64 { return math.Sin(x*pi) * 4 },
						LeafType{}, true, par.InnerColor, func(x float64) float64 { return x },
						func(x float64) Vec3 { return V(par.FlowerOpenCurve(x, op), 0, 0) })
				}
			}
			_ = j
		}
	}
	g.finishPlant(ctx, lay0, lay1, xof, yof)
}

func (g *Generator) herbal(ctx *Layer, xof, yof float64, par Params) {
	cwid := 1200
	lay0 := NewLayer(cwid, cwid)
	lay1 := NewLayer(cwid, cwid)
	x0 := float64(cwid) * 0.5
	y0 := float64(cwid) * 0.7

	for i := 0; i < par.StemCount; i++ {
		branchIndex := i
		stem := g.stem(lay0, x0, y0, V(pi/2, 0, g.rng.Range(-1, 1)*pi),
			par.StemLength*g.rng.Range(0.7, 1.3), 40,
			func(x float64) float64 {
				return par.StemWidth * (math.Pow(math.Sin(x*pi/2+pi/2), 0.5)*g.noise.Noise(x*10)*0.5 + 0.5)
			},
			ColorRange{Min: HSVA{250, 0.2, 0.4, 1}, Max: HSVA{250, 0.3, 0.6, 1}},
			func(x float64) Vec3 {
				return V(
					mapVal(g.noise.Noise(x, float64(branchIndex)), 0, 1, -1, 1)*x*par.StemBend,
					0,
					mapVal(g.noise.Noise(x, float64(branchIndex)+pi), 0, 1, -1, 1)*x*par.StemBend,
				)
			})

		if par.LeafPosition == 2 {
			for _, p := range stem {
				if g.rng.Float64() < par.LeafChance*2 {
					g.leaf(lay0, x0+p.X, y0+p.Y,
						V(g.rng.Range(-1, 1)*pi, g.rng.Range(-1, 1)*pi, 0),
						2*par.LeafLength*g.rng.Range(0.8, 1.2), 40,
						func(x float64) float64 { return 2 * par.LeafShape(x) * par.LeafWidth },
						par.LeafType, false, par.LeafColor, nil,
						func(x float64) Vec3 {
							return V(
								mapVal(g.noise.Noise(x, float64(branchIndex)), 0, 1, -1, 1)*5,
								0,
								mapVal(g.noise.Noise(x, float64(branchIndex)+pi), 0, 1, -1, 1)*5,
							)
						})
				}
			}
		}

		hr := grot(stem, -1)
		tip := stem[len(stem)-1]
		if par.SheathLength != 0 {
			g.stem(lay0, x0+tip.X, y0+tip.Y, hr, par.SheathLength, 40,
				func(x float64) float64 { return par.SheathWidth * (math.Pow(math.Sin(x*pi), 2) - x*0.5 + 0.5) },
				ColorRange{Min: HSVA{60, 0.3, 0.9, 1}, Max: HSVA{60, 0.3, 0.9, 1}},
				func(float64) Vec3 { return V(0, 0, 0) })
		}
		shoots := int(math.Max(1, par.ShootCount*g.rng.Range(0.5, 1.5)))
		for j := 0; j < shoots; j++ {
			shootIndex := j
			shoot := g.stem(lay0, x0+tip.X, y0+tip.Y, hr,
				par.ShootLength*g.rng.Range(0.5, 1.5), 40,
				func(float64) float64 { return 2 },
				ColorRange{Min: HSVA{70, 0.2, 0.9, 1}, Max: HSVA{70, 0.2, 0.9, 1}},
				func(x float64) Vec3 {
					return V(
						mapVal(g.noise.Noise(x, float64(shootIndex)), 0, 1, -1, 1)*x*10,
						0,
						mapVal(g.noise.Noise(x, float64(shootIndex)+pi), 0, 1, -1, 1)*x*10,
					)
				})
			op := g.rng.Float64()
			hhr := V(g.rng.Range(-1, 1)*pi, g.rng.Range(-1, 1)*pi, g.rng.Range(-1, 1)*pi)
			end := shoot[len(shoot)-1]
			for k := 0; k < par.FlowerPetal; k++ {
				rot := V(hhr.X, hhr.Y, hhr.Z+float64(k)/float64(par.FlowerPetal)*pi*2)
				g.leaf(lay1, x0+tip.X+end.X, y0+tip.Y+end.Y, rot,
					par.FlowerLength*g.rng.Range(0.7, 1.3)*1.5, 40,
					func(x float64) float64 { return 1.5 * par.FlowerShape(x) * par.FlowerWidth },
					LeafType{}, true, par.FlowerColor, par.FlowerColorCurve,
					func(x float64) Vec3 { return V(par.FlowerOpenCurve(x, op), 0, 0) })
				g.leaf(lay1, x0+tip.X+end.X, y0+tip.Y+end.Y, rot,
					par.InnerLength*g.rng.Range(0.8, 1.2), 40,
					func(x float64) float64 { return math.Sin(x*pi) * 4 },
					LeafType{}, true, par.InnerColor, func(x float64) float64 { return x },
					func(x float64) Vec3 { return V(par.FlowerOpenCurve(x, op), 0, 0) })
			}
		}
	}

	if par.LeafPosition == 1 {
		for i := 0; i < int(par.LeafChance*100); i++ {
			idx := i
			g.leaf(lay0, x0, y0, V(pi/3, 0, g.rng.Range(-1, 1)*pi),
				4*par.LeafLength*g.rng.Range(0.8, 1.2), 40,
				func(x float64) float64 { return 2 * par.LeafShape(x) * par.LeafWidth },
				par.LeafType, false, par.LeafColor, nil,
				func(x float64) Vec3 {
					return V(
						mapVal(g.noise.Noise(x, float64(idx)), 0, 1, -1, 1)*10,
						0,
						mapVal(g.noise.Noise(x, float64(idx)+pi), 0, 1, -1, 1)*10,
					)
				})
		}
	}
	g.finishPlant(ctx, lay0, lay1, xof, yof)
}

func (g *Generator) finishPlant(ctx, lay0, lay1 *Layer, xof, yof float64) {
	g.fade(lay0)
	g.wispy(lay0)
	g.wispy(lay1)

	b1 := lay0.Bound()
	b2 := lay1.Bound()
	xmin := math.Min(float64(b1.XMin), float64(b2.XMin))
	xmax := math.Max(float64(b1.XMax), float64(b2.XMax))
	ymax := math.Max(float64(b1.YMax), float64(b2.YMax))
	xref := xof - (xmin+xmax)/2
	yref := yof - ymax
	BlitMultiply(ctx, lay0, xref, yref)
	BlitNormal(ctx, lay1, xref, yref)
}

func (g *Generator) wispy(layer *Layer) {
	layer.Filter(func(x, y int, r, gr, b, a uint8) color.NRGBA {
		n := g.noise.Noise(float64(x)*0.2, float64(y)*0.2)
		m := g.noise.Noise(float64(x)*0.5, float64(y)*0.5, 2)
		return color.NRGBA{
			R: r,
			G: uint8(clamp(float64(gr)*mapVal(m, 0, 1, 0.95, 1), 0, 255)),
			B: uint8(clamp(float64(b)*mapVal(m, 0, 1, 0.9, 1), 0, 255)),
			A: uint8(clamp(float64(a)*mapVal(n, 0, 1, 0.5, 1), 0, 255)),
		}
	})
}

func (g *Generator) fade(layer *Layer) {
	layer.Filter(func(x, y int, r, gr, b, a uint8) color.NRGBA {
		n := g.noise.Noise(float64(x)*0.01, float64(y)*0.01)
		return color.NRGBA{R: r, G: gr, B: b, A: uint8(clamp(float64(a)*clamp(mapVal(n, 0, 1, 0, 1), 0, 1), 0, 255))}
	})
}
