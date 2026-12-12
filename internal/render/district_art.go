package render

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

// Permanent pavement markings use muted pigments, leaving saturated signals for hazards.
func (r *Renderer) drawDistrictInlays(d *ebiten.Image, cx, cy float32) {
	x, y := 640-cx, 352-cy
	paint := func(dx, dy, w, h float32, c color.RGBA) { vector.DrawFilledRect(d, x+dx, y+dy, w, h, c, false) }
	ink := Premul(46, 37, 67, 140)
	brass := Premul(247, 207, 151, 157)
	mint := Premul(129, 213, 201, 158)
	for _, offset := range []float32{-88, 86} {
		paint(offset, -208, 3, 400, ink)
		paint(offset, -208, 1, 400, brass)
	}
	for _, sign := range []float32{-1, 1} {
		offset := sign * 108
		paint(offset-2, -206, 4, 392, ink)
		paint(offset, -206, 1, 392, brass)
		for i := 0; i < 8; i++ {
			offset := sign * 106
			z := float32(i*48 - 184)
			paint(offset-5, z, 10, 16, ink)
			paint(offset-3, z+2, 6, 9, mint)
			paint(offset-2, z+2, 4, 1, brass)
		}
		// Painted bus corridors, drain grates, and directional arrows.
		for _, lane := range []float32{-104, 88} {
			start := float32(126)
			if sign < 0 {
				start = -640
			}
			paint(start, lane-14, 514, 26, Premul(42, 33, 66, 55))
			paint(start, lane-15, 514, 1, ink)
			paint(start, lane+12, 514, 1, brass)
			for i := 0; i < 5; i++ {
				ax := sign * float32(180+i*103)
				dir := float32(1)
				if lane < 0 {
					dir = -1
				}
				for j := 0; j < 2; j++ {
					tip := ax + dir*float32(j*7)
					for k := 0; k < 6; k++ {
						paint(tip-dir*float32(k), lane-float32(k), 3, 1, brass)
						paint(tip-dir*float32(k), lane+float32(k), 3, 1, brass)
					}
				}
				paint(ax-8, lane+20, 16, 6, ink)
				for k := 0; k < 5; k++ {
					paint(ax-7+float32(k*3), lane+21, 1, 4, Premul(161, 143, 161, 120))
				}
			}
		}
		// A stepped feather edge on both sides of the route emblem.
		for i := 0; i < 5; i++ {
			span := float32(52 - 7*i)
			for row := 0; row < 5; row++ {
				width := span - float32(row)
				dx := float32(51)
				if sign < 0 {
					dx = -51 - width
				}
				paint(dx, float32(-17+7*i+row), width, 1, brass)
			}
		}
		for j := 0; j < 7; j++ {
			a := .21 + float64(j)*.15
			dx, dy := float32(math.Sin(a))*sign, float32(math.Cos(a))
			for n := 0; n < 6; n++ {
				paint(dx*(55+float32(n))+sign*float32(n), dy*(56+float32(n)), 3, 2, brass)
			}
		}
	}
	vector.DrawFilledCircle(d, x, y, 53, ink, false)
	for i, c := range []color.RGBA{brass, mint, brass} {
		vector.StrokeCircle(d, x, y, 51-float32(i*5), 2, c, false)
	}
	for i := 0; i < 16; i++ {
		a := float64(i) * math.Pi / 8
		paint(float32(math.Cos(a)*46)-1, float32(math.Sin(a)*46)-1, 3, 3, brass)
	}
	// Mosaic of the Linea 01 bus.
	paint(-22, -25, 44, 45, brass)
	paint(-19, -28, 38, 5, brass)
	paint(-16, -24, 32, 5, ink)
	paint(-9, -23, 18, 2, mint)
	paint(-19, -16, 38, 20, ink)
	paint(-1, -16, 2, 20, brass)
	for _, dx := range []float32{-17, 10} {
		paint(dx, 10, 7, 4, ink)
		paint(dx, 20, 7, 6, brass)
	}
	paint(-6, 11, 12, 2, ink)
}
