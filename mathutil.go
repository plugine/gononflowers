package main

import "math"

const (
	pi      = math.Pi
	deg2rad = math.Pi / 180
)

func mapVal(value, istart, istop, ostart, ostop float64) float64 {
	return ostart + (ostop-ostart)*((value-istart)/(istop-istart))
}

func sigmoid(x, k float64) float64 {
	return 1 / (1 + math.Exp(-k*(x-0.5)))
}

func lerpHue(h0, h1, p float64) float64 {
	type method struct{ dist, value float64 }
	methods := []method{
		{math.Abs(h1 - h0), mapVal(p, 0, 1, h0, h1)},
		{math.Abs(h1 + 360 - h0), mapVal(p, 0, 1, h0, h1+360)},
		{math.Abs(h1 - 360 - h0), mapVal(p, 0, 1, h0, h1-360)},
	}
	best := methods[0]
	for _, m := range methods[1:] {
		if m.dist < best.dist {
			best = m
		}
	}
	return math.Mod(best.value+720, 360)
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

func squircle(r, a float64) func(float64) float64 {
	return func(th float64) float64 {
		for th > pi/2 {
			th -= pi / 2
		}
		for th < 0 {
			th += pi / 2
		}
		return r * math.Pow(1/(math.Pow(math.Cos(th), a)+math.Pow(math.Sin(th), a)), 1/a)
	}
}

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func V(x, y, z float64) Vec3 { return Vec3{X: x, Y: y, Z: z} }

func (v Vec3) Add(u Vec3) Vec3      { return V(v.X+u.X, v.Y+u.Y, v.Z+u.Z) }
func (v Vec3) Sub(u Vec3) Vec3      { return V(v.X-u.X, v.Y-u.Y, v.Z-u.Z) }
func (v Vec3) Scale(s float64) Vec3 { return V(v.X*s, v.Y*s, v.Z*s) }
func (v Vec3) Mag() float64         { return math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z) }
func (v Vec3) Dot(u Vec3) float64   { return v.X*u.X + v.Y*u.Y + v.Z*u.Z }
func (v Vec3) Cross(u Vec3) Vec3 {
	return V(v.Y*u.Z-v.Z*u.Y, v.Z*u.X-v.X*u.Z, v.X*u.Y-v.Y*u.X)
}

func (v Vec3) Lerp(u Vec3, p float64) Vec3 {
	return V(v.X*(1-p)+u.X*p, v.Y*(1-p)+u.Y*p, v.Z*(1-p)+u.Z*p)
}

func rotVec(vec, axis Vec3, th float64) Vec3 {
	l, m, n := axis.X, axis.Y, axis.Z
	x, y, z := vec.X, vec.Y, vec.Z
	costh, sinth := math.Cos(th), math.Sin(th)
	return V(
		x*(l*l*(1-costh)+costh)+y*(m*l*(1-costh)-n*sinth)+z*(n*l*(1-costh)+m*sinth),
		x*(l*m*(1-costh)+n*sinth)+y*(m*m*(1-costh)+costh)+z*(n*m*(1-costh)-l*sinth),
		x*(l*n*(1-costh)-m*sinth)+y*(m*n*(1-costh)+l*sinth)+z*(n*n*(1-costh)+costh),
	)
}

func rotEuler(vec, rot Vec3) Vec3 {
	if rot.Z != 0 {
		vec = rotVec(vec, V(0, 0, 1), rot.Z)
	}
	if rot.X != 0 {
		vec = rotVec(vec, V(1, 0, 0), rot.X)
	}
	if rot.Y != 0 {
		vec = rotVec(vec, V(0, 1, 0), rot.Y)
	}
	return vec
}

func angle(u, v Vec3) float64 {
	den := u.Mag() * v.Mag()
	if den == 0 {
		return 0
	}
	c := clamp(u.Dot(v)/den, -1, 1)
	return math.Acos(c)
}

func toEuler(v0 Vec3) Vec3 {
	ep := 5.0
	ma := 2 * pi
	mr := V(0, 0, 0)
	for x := -180.0; x < 180; x += ep {
		for y := -90.0; y < 90; y += ep {
			r := V(x*deg2rad, y*deg2rad, 0)
			v := rotEuler(V(0, 0, 1), r)
			a := angle(v0, v)
			if a < ep*deg2rad {
				return r
			}
			if a < ma {
				ma = a
				mr = r
			}
		}
	}
	return mr
}

func grot(points []Vec3, ind int) Vec3 {
	if ind < 0 {
		ind = len(points) + ind
	}
	if ind <= 0 {
		ind = 1
	}
	if ind >= len(points) {
		ind = len(points) - 1
	}
	return toEuler(points[ind].Sub(points[ind-1]))
}
