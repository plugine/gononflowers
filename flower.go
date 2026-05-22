package main

import "math"

var goldenAngle = math.Pi * (3 - math.Sqrt(5))

func (g *Generator) flowerHead(layer *Layer, cx, cy, orientation float64, par Params, scale float64) {
	if par.FlowerPetal < 3 {
		return
	}
	whorls := par.FlowerWhorls
	if whorls < 1 {
		whorls = 1
	}

	for w := 0; w < whorls; w++ {
		whorlT := 0.0
		if whorls > 1 {
			whorlT = float64(w) / float64(whorls-1)
		}
		count := par.FlowerPetal
		if w > 0 && count > 7 {
			count -= w
		}
		if count < 4 {
			count = 4
		}
		spacing := 2 * pi / float64(count)
		length := par.FlowerLength * scale * mapVal(whorlT, 0, 1, 1, 0.62)
		width := par.FlowerWidth * scale * mapVal(whorlT, 0, 1, 1, 0.74)
		inset := par.FlowerCenterRadius * scale * mapVal(whorlT, 0, 1, 0.38, 0.08)
		layerOffset := spacing * 0.5 * float64(w%2)

		for i := 0; i < count; i++ {
			angle := orientation + layerOffset + spacing*float64(i)
			angle += spacing * g.rng.Range(-par.FlowerPetalJitter, par.FlowerPetalJitter)
			px := cx + math.Cos(angle)*inset
			py := cy + math.Sin(angle)*inset
			bend := par.FlowerBend * scale * g.rng.Range(-1, 1) * mapVal(whorlT, 0, 1, 1, 0.55)
			g.petal2D(layer, px, py, angle,
				length*g.rng.Range(0.88, 1.14),
				width*g.rng.Range(0.82, 1.16),
				bend,
				par.FlowerEdgeWave*scale*g.rng.Range(0.6, 1.35),
				par.FlowerColor,
				par.FlowerShape,
				par.FlowerColorCurve,
				float64(w*97+i)*0.37+orientation,
			)
		}
	}

	r := par.FlowerCenterRadius * scale * g.rng.Range(0.78, 1.18)
	g.flowerCenter(layer, cx, cy, r, orientation, par.InnerColor)
}

func (g *Generator) petal2D(layer *Layer, x, y, angle, length, maxWidth, bend, edgeWave float64, col ColorRange, shape Curve, colorCurve Curve, noiseSeed float64) {
	if shape == nil {
		shape = func(t float64) float64 { return math.Sin(pi * t) }
	}
	if colorCurve == nil {
		colorCurve = func(t float64) float64 { return t }
	}

	const seg = 30
	dir := V(math.Cos(angle), math.Sin(angle), 0)
	normal := V(-math.Sin(angle), math.Cos(angle), 0)
	root := V(x, y, 0)
	center := make([]Vec3, seg+1)
	left := make([]Vec3, seg+1)
	right := make([]Vec3, seg+1)

	for i := 0; i <= seg; i++ {
		t := float64(i) / seg
		arch := math.Sin(pi * t)
		mid := root.Add(dir.Scale(length * t)).Add(normal.Scale(bend * arch))
		w := maxWidth * clamp(shape(t), 0, 1.35)
		w *= 1 + mapVal(g.noise.Noise(t*4.5, noiseSeed), 0, 1, -0.08, 0.08)*arch
		edge := edgeWave * arch
		lwave := mapVal(g.noise.Noise(t*12, noiseSeed, 1), 0, 1, -edge, edge)
		rwave := mapVal(g.noise.Noise(t*12, noiseSeed, 2), 0, 1, -edge, edge)

		center[i] = mid
		left[i] = mid.Add(normal.Scale(-w + lwave))
		right[i] = mid.Add(normal.Scale(w + rwave))
	}

	for i := 1; i <= seg; i++ {
		t := (float64(i) - 0.5) / seg
		lt := clamp(colorCurve(t)+mapVal(g.noise.Noise(t*5, noiseSeed, 3), 0, 1, -0.035, 0.035), 0, 1)
		layer.Polygon([]Vec3{left[i-1], left[i], right[i], right[i-1]}, lerpColor(col, lt), true, false)
	}

	vein := lerpColor(col, 0.22)
	vein.A = uint8(clamp(float64(vein.A)*0.32, 20, 70))
	layer.Polyline(center, vein, clamp(maxWidth*0.045, 0.35, 1.15))

	edge := lerpColor(col, 0.72)
	edge.A = uint8(clamp(float64(edge.A)*0.22, 14, 46))
	layer.Polyline(left, edge, clamp(maxWidth*0.028, 0.25, 0.75))
	layer.Polyline(right, edge, clamp(maxWidth*0.028, 0.25, 0.75))

	vein.A = uint8(clamp(float64(vein.A)*0.62, 12, 42))
	for i := 5; i < seg-4; i += 6 {
		layer.Polyline([]Vec3{center[i], center[i].Lerp(left[i], g.rng.Range(0.35, 0.62))}, vein, 0.35)
		layer.Polyline([]Vec3{center[i], center[i].Lerp(right[i], g.rng.Range(0.35, 0.62))}, vein, 0.35)
	}
}

func (g *Generator) flowerCenter(layer *Layer, cx, cy, r, orientation float64, col ColorRange) {
	shadow := lerpColor(col, 0.12)
	shadow.A = 52
	layer.Circle(cx+0.7, cy+0.9, r*1.08, shadow, true, false)
	layer.Circle(cx, cy, r, lerpColor(col, 0.42), true, false)

	dots := int(clamp(r*r*0.72, 14, 88))
	for i := 0; i < dots; i++ {
		t := (float64(i) + 0.5) / float64(dots)
		rr := math.Sqrt(t) * r * g.rng.Range(0.18, 0.98)
		a := orientation + float64(i)*goldenAngle + g.rng.Range(-0.05, 0.05)
		dot := lerpColor(col, g.rng.Range(0.38, 1))
		dot.A = uint8(clamp(float64(dot.A)*g.rng.Range(0.62, 1), 120, 255))
		layer.Circle(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, g.rng.Range(0.45, 1.15), dot, true, false)
	}
}
