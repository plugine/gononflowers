package main

import (
	"image/color"
	"math"
)

func offsetPoints(points []Vec3, xof, yof float64) []Vec3 {
	out := make([]Vec3, len(points))
	for i, p := range points {
		out[i] = V(p.X+xof, p.Y+yof, p.Z)
	}
	return out
}

func tubify(points []Vec3, wid WidthFunc) ([]Vec3, []Vec3) {
	if len(points) < 2 {
		return nil, nil
	}
	left := make([]Vec3, 0, len(points))
	right := make([]Vec3, 0, len(points))
	for i := 1; i < len(points)-1; i++ {
		w := wid(float64(i) / float64(len(points)))
		a1 := math.Atan2(points[i].Y-points[i-1].Y, points[i].X-points[i-1].X)
		a2 := math.Atan2(points[i].Y-points[i+1].Y, points[i].X-points[i+1].X)
		a := (a1 + a2) / 2
		if a < a2 {
			a += pi
		}
		left = append(left, V(points[i].X+w*math.Cos(a), points[i].Y+w*math.Sin(a), points[i].Z))
		right = append(right, V(points[i].X-w*math.Cos(a), points[i].Y-w*math.Sin(a), points[i].Z))
	}
	last := len(points) - 1
	a0 := math.Atan2(points[1].Y-points[0].Y, points[1].X-points[0].X) - pi/2
	a1 := math.Atan2(points[last].Y-points[last-1].Y, points[last].X-points[last-1].X) - pi/2
	w0, w1 := wid(0), wid(1)

	left = append([]Vec3{V(points[0].X+w0*math.Cos(a0), points[0].Y+w0*math.Sin(a0), points[0].Z)}, left...)
	right = append([]Vec3{V(points[0].X-w0*math.Cos(a0), points[0].Y-w0*math.Sin(a0), points[0].Z)}, right...)
	left = append(left, V(points[last].X+w1*math.Cos(a1), points[last].Y+w1*math.Sin(a1), points[last].Z))
	right = append(right, V(points[last].X-w1*math.Cos(a1), points[last].Y-w1*math.Sin(a1), points[last].Z))
	return left, right
}

func reversePoints(points []Vec3) []Vec3 {
	out := make([]Vec3, len(points))
	for i := range points {
		out[len(points)-1-i] = points[i]
	}
	return out
}

func (g *Generator) stroke(layer *Layer, pts []Vec3, xof, yof float64, c color.Color, wid WidthFunc) ([]Vec3, []Vec3) {
	if wid == nil {
		wid = func(x float64) float64 {
			return math.Sin(x*pi) * mapVal(g.noise.Noise(x*10), 0, 1, 0.5, 1)
		}
	}
	left, right := tubify(pts, wid)
	poly := append(offsetPoints(left, xof, yof), offsetPoints(reversePoints(right), xof, yof)...)
	layer.Polygon(poly, c, true, false)
	return left, right
}

func (g *Generator) leaf(layer *Layer, xof, yof float64, rot Vec3, length float64, seg int, wid WidthFunc, vei LeafType, flo bool, col ColorRange, cof Curve, ben BendFunc) []Vec3 {
	if seg == 0 {
		seg = 40
	}
	if wid == nil {
		wid = func(x float64) float64 { return math.Sin(x*pi) * 20 }
	}
	if cof == nil {
		cof = func(x float64) float64 { return x }
	}
	if ben == nil {
		ben = func(float64) Vec3 { return V(g.rng.Range(-10, 10), 0, g.rng.Range(-5, 5)) }
	}

	disp := V(0, 0, 0)
	crot := V(0, 0, 0)
	p := []Vec3{disp}
	left := []Vec3{disp}
	right := []Vec3{disp}
	orient := func(v Vec3) Vec3 { return rotEuler(v, rot) }

	for i := 0; i < seg; i++ {
		t := float64(i) / float64(seg-1)
		crot = crot.Add(ben(t).Scale(1 / float64(seg)))
		disp = disp.Add(orient(rotEuler(V(0, 0, length/float64(seg)), crot)))
		w := wid(t)
		l := disp.Add(orient(rotEuler(V(-w, 0, 0), crot)))
		r := disp.Add(orient(rotEuler(V(w, 0, 0), crot)))
		if i > 0 {
			v0 := disp.Sub(left[len(left)-1])
			v1 := l.Sub(disp)
			v2 := v0.Cross(v1)
			var lt float64
			if flo {
				lt = t * g.rng.Range(0.95, 1)
			} else {
				lt = mapVal(math.Abs(angle(v2, V(0, -1, 0))), 0, pi, 1, 0)
			}
			lt = cof(lt)
			if math.IsNaN(lt) {
				lt = 0
			}
			c := lerpColor(col, lt)
			layer.Polygon(offsetPoints([]Vec3{l, left[len(left)-1], p[len(p)-1], disp}, xof, yof), c, true, true)
			layer.Polygon(offsetPoints([]Vec3{r, right[len(right)-1], p[len(p)-1], disp}, xof, yof), c, true, true)
		}
		p = append(p, disp)
		left = append(left, l)
		right = append(right, r)
	}

	switch vei.Kind {
	case 1:
		for i := 1; i < len(p); i++ {
			for j := 0; j < vei.A; j++ {
				q := float64(j) / float64(vei.A)
				layer.Polygon(offsetPoints([]Vec3{left[i-1].Lerp(p[i-1], q), left[i].Lerp(p[i], q)}, xof, yof), rgba(0, 0, 0, g.rng.Range(0.4, 0.9)), false, true)
				layer.Polygon(offsetPoints([]Vec3{right[i-1].Lerp(p[i-1], q), right[i].Lerp(p[i], q)}, xof, yof), rgba(0, 0, 0, g.rng.Range(0.4, 0.9)), false, true)
			}
		}
		g.stroke(layer, p, xof, yof, rgba(0, 0, 0, 0.3), nil)
	case 2:
		for i := 1; i < len(p)-vei.A; i += vei.B {
			layer.Polygon(offsetPoints([]Vec3{p[i], left[i+vei.A]}, xof, yof), rgba(0, 0, 0, g.rng.Range(0.4, 0.9)), false, true)
			layer.Polygon(offsetPoints([]Vec3{p[i], right[i+vei.A]}, xof, yof), rgba(0, 0, 0, g.rng.Range(0.4, 0.9)), false, true)
		}
		g.stroke(layer, p, xof, yof, rgba(0, 0, 0, 0.3), nil)
	}

	g.stroke(layer, left, xof, yof, rgba(120, 100, 0, 0.3), nil)
	g.stroke(layer, right, xof, yof, rgba(120, 100, 0, 0.3), nil)
	return p
}

func (g *Generator) stem(layer *Layer, xof, yof float64, rot Vec3, length float64, seg int, wid WidthFunc, col ColorRange, ben BendFunc) []Vec3 {
	if seg == 0 {
		seg = 40
	}
	if wid == nil {
		wid = func(float64) float64 { return 6 }
	}
	if ben == nil {
		ben = func(float64) Vec3 { return V(g.rng.Range(-10, 10), 0, g.rng.Range(-5, 5)) }
	}

	disp := V(0, 0, 0)
	crot := V(0, 0, 0)
	points := []Vec3{disp}
	orient := func(v Vec3) Vec3 { return rotEuler(v, rot) }

	for i := 0; i < seg; i++ {
		t := float64(i) / float64(seg-1)
		crot = crot.Add(ben(t).Scale(1 / float64(seg)))
		disp = disp.Add(orient(rotEuler(V(0, 0, length/float64(seg)), crot)))
		points = append(points, disp)
	}

	left, right := tubify(points, wid)
	wseg := 4
	for i := 1; i < len(points); i++ {
		for j := 1; j < wseg; j++ {
			m := float64(j-1) / float64(wseg-1)
			n := float64(j) / float64(wseg-1)
			t := float64(i) / float64(len(points)-1)
			p0 := left[i-1].Lerp(right[i-1], m)
			p1 := left[i].Lerp(right[i], m)
			p2 := left[i-1].Lerp(right[i-1], n)
			p3 := left[i].Lerp(right[i], n)
			lt := clamp(0.75*t+0.25*n, 0, 1)
			noise := mapVal(g.noise.Noise(t*10, m*10, n*10), 0, 1, 0.5, 1)
			hueNoise := mapVal(g.noise.Noise(t*6, m*4, n*4, 3), 0, 1, -5, 5)
			c := hsv(HSVA{
				H: lerpHue(col.Min.H, col.Max.H, lt) + hueNoise,
				S: mapVal(lt, 0, 1, col.Min.S, col.Max.S) * mapVal(noise, 0.5, 1, 0.82, 1.08),
				V: mapVal(lt, 0, 1, col.Min.V, col.Max.V) * mapVal(noise, 0.5, 1, 0.78, 1.06),
				A: mapVal(lt, 0, 1, col.Min.A, col.Max.A),
			})
			layer.Polygon(offsetPoints([]Vec3{p0, p1, p3, p2}, xof, yof), c, true, true)
		}
	}
	g.stroke(layer, left, xof, yof, rgba(0, 0, 0, 0.5), nil)
	g.stroke(layer, right, xof, yof, rgba(0, 0, 0, 0.5), nil)
	return points
}

type BranchSegment struct {
	Depth  int
	Points []Vec3
}

func (g *Generator) branch(layer *Layer, xof, yof float64, rot Vec3, length float64, seg int, wid float64, twi int, col ColorRange, dep int, frk int) []BranchSegment {
	joints := make([]struct {
		Index int
		Turn  float64
	}, twi)
	for i := range joints {
		joints[i].Index = g.rng.Int(0, seg)
		joints[i].Turn = g.rng.Range(-1, 1)
	}
	jointDist := func(x float64) (float64, float64) {
		m := float64(seg)
		jval := 0.0
		for _, j := range joints {
			n := math.Abs(x*float64(seg) - float64(j.Index))
			if n < m {
				m = n
				jval = j.Turn
			}
		}
		return m, jval
	}
	wfun := func(x float64) float64 {
		m, _ := jointDist(x)
		if m < 1 {
			return wid * (3 + 5*(1-x))
		}
		return wid * (2 + 7*(1-x)*mapVal(g.noise.Noise(x*10), 0, 1, 0.5, 1))
	}
	bfun := func(x float64) Vec3 {
		m, j := jointDist(x)
		if m < 1 {
			return V(0, j*20, 0)
		}
		return V(0, g.rng.Range(-5, 5), 0)
	}
	points := g.stem(layer, xof, yof, rot, length, seg, wfun, col, bfun)
	segments := []BranchSegment{{Depth: dep, Points: offsetPoints(points, xof, yof)}}

	if dep > 0 && wid > 0.1 {
		for i := 0; float64(i) < float64(frk)*g.rng.Float64(); i++ {
			ind := g.rng.Int(1, len(points))
			r := grot(points, ind)
			child := g.branch(layer,
				xof+points[ind].X, yof+points[ind].Y,
				V(r.X+g.rng.Range(-1, 1)*pi/6, r.Y+g.rng.Range(-1, 1)*pi/6, r.Z+g.rng.Range(-1, 1)*pi/6),
				length*g.rng.Range(0.4, 0.6), seg, wid*g.rng.Range(0.4, 0.7), int(float64(twi)*0.7), col, dep-1, frk)
			segments = append(segments, child...)
		}
	}
	return segments
}
