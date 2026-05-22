package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"

	"github.com/fogleman/gg"
)

type Layer struct {
	ctx *gg.Context
}

type Bounds struct {
	XMin int
	XMax int
	YMin int
	YMax int
}

func NewLayer(w, h int) *Layer {
	return &Layer{ctx: gg.NewContext(w, h)}
}

func (l *Layer) Image() *image.RGBA {
	return l.ctx.Image().(*image.RGBA)
}

func (l *Layer) Width() int  { return l.ctx.Width() }
func (l *Layer) Height() int { return l.ctx.Height() }

func (l *Layer) Fill(c color.Color) {
	l.ctx.SetColor(c)
	l.ctx.Clear()
}

func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func (l *Layer) DrawImage(src image.Image, x, y int) {
	draw.Draw(l.Image(), image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()), src, src.Bounds().Min, draw.Over)
}

func ScaleLayer(src *Layer, scale float64) *Layer {
	if scale >= 0.999 {
		return src
	}
	w := int(math.Ceil(float64(src.Width()) * scale))
	h := int(math.Ceil(float64(src.Height()) * scale))
	out := NewLayer(w, h)
	out.ctx.Scale(scale, scale)
	out.ctx.DrawImage(src.Image(), 0, 0)
	return out
}

func (l *Layer) Polygon(points []Vec3, c color.Color, fill bool, stroke bool) {
	if len(points) == 0 {
		return
	}
	l.ctx.NewSubPath()
	l.ctx.MoveTo(points[0].X, points[0].Y)
	for _, p := range points[1:] {
		l.ctx.LineTo(p.X, p.Y)
	}
	l.ctx.SetColor(c)
	if fill && stroke {
		l.ctx.FillPreserve()
		l.ctx.Stroke()
		return
	}
	if fill {
		l.ctx.Fill()
		return
	}
	if stroke {
		l.ctx.Stroke()
	}
}

func (l *Layer) Polyline(points []Vec3, c color.Color, width float64) {
	if len(points) == 0 {
		return
	}
	l.ctx.NewSubPath()
	l.ctx.MoveTo(points[0].X, points[0].Y)
	for _, p := range points[1:] {
		l.ctx.LineTo(p.X, p.Y)
	}
	l.ctx.SetLineWidth(width)
	l.ctx.SetColor(c)
	l.ctx.Stroke()
}

func (l *Layer) Circle(x, y, r float64, c color.Color, fill bool, stroke bool) {
	if r <= 0 {
		return
	}
	l.ctx.DrawCircle(x, y, r)
	l.ctx.SetColor(c)
	if fill && stroke {
		l.ctx.FillPreserve()
		l.ctx.Stroke()
		return
	}
	if fill {
		l.ctx.Fill()
		return
	}
	if stroke {
		l.ctx.Stroke()
	}
}

func (l *Layer) Bound() Bounds {
	img := l.Image()
	b := img.Bounds()
	out := Bounds{XMin: b.Max.X, XMax: 0, YMin: b.Max.Y, YMax: 0}
	found := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A > 0 {
				found = true
				if x < out.XMin {
					out.XMin = x
				}
				if x > out.XMax {
					out.XMax = x
				}
				if y < out.YMin {
					out.YMin = y
				}
				if y > out.YMax {
					out.YMax = y
				}
			}
		}
	}
	if !found {
		return Bounds{}
	}
	return out
}

func (l *Layer) Filter(f func(x, y int, r, g, b, a uint8) color.NRGBA) {
	img := l.Image()
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			img.Set(x, y, f(x, y, c.R, c.G, c.B, c.A))
		}
	}
}

func (l *Layer) Border(f func(float64) float64) {
	img := l.Image()
	w, h := float64(l.Width()), float64(l.Height())
	for y := 0; y < l.Height(); y++ {
		for x := 0; x < l.Width(); x++ {
			nx := (float64(x)/w - 0.5) * 2
			ny := (float64(y)/h - 0.5) * 2
			theta := math.Atan2(ny, nx)
			r := math.Hypot(nx, ny)
			if r > f(theta) {
				img.SetRGBA(x, y, color.RGBA{})
			}
		}
	}
}

func BlitNormal(dst, src *Layer, xof, yof float64) {
	draw.Draw(dst.Image(), image.Rect(int(xof), int(yof), int(xof)+src.Width(), int(yof)+src.Height()), src.Image(), image.Point{}, draw.Over)
}

func BlitMultiply(dst, src *Layer, xof, yof float64) {
	di := dst.Image()
	si := src.Image()
	dx0, dy0 := int(xof), int(yof)
	for y := 0; y < src.Height(); y++ {
		dy := dy0 + y
		if dy < 0 || dy >= dst.Height() {
			continue
		}
		for x := 0; x < src.Width(); x++ {
			dx := dx0 + x
			if dx < 0 || dx >= dst.Width() {
				continue
			}
			s := si.RGBAAt(x, y)
			if s.A == 0 {
				continue
			}
			d := di.RGBAAt(dx, dy)
			a := float64(s.A) / 255
			mr := float64(d.R) * float64(s.R) / 255
			mg := float64(d.G) * float64(s.G) / 255
			mb := float64(d.B) * float64(s.B) / 255
			di.SetRGBA(dx, dy, color.RGBA{
				R: uint8(clamp(float64(d.R)*(1-a)+mr*a, 0, 255)),
				G: uint8(clamp(float64(d.G)*(1-a)+mg*a, 0, 255)),
				B: uint8(clamp(float64(d.B)*(1-a)+mb*a, 0, 255)),
				A: 255,
			})
		}
	}
}
