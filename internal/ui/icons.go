package ui

import (
	"image"
	"image/color"
	"math"

	"girlbusAG/internal/game"
	"girlbusAG/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	homePlay = iota
	homeMap
	homeGuide
	homeAwards
	homeBoss
	homeOptions
	homeControls
	homeExit
	iconRestart
	iconHouse
	iconCount
)

var homeLabels = [...]string{"GIOCA", "MAPPA", "TUTORIAL", "SFIDE", "BOSS RUSH", "OPZIONI", "COMANDI", "ESCI"}
var homeTints = [...]color.RGBA{menuTeal, guideSky, menuGold, guideLilac, menuCoral, guideSky, menuTeal, menuCoral}

// Small illustrations drawn on a native pixel grid, shared by the dock and the panels.
func paintHomeIcon(kind int) *image.RGBA {
	a := atlasPaper{image.NewRGBA(image.Rect(0, 0, 44, 36))}
	b, p, c := a.box, a.path, a.disc
	const ink = 0x1d152c
	const white = 0xfff5dc
	const gold = 0xffcf56
	const coral = 0xff536f
	const berry = 0xa62b55
	switch kind {
	case homePlay:
		for i, s := range []int{ink, 0x187769, white, 0x39e9b7} {
			for x := 0; x <= 29-3*i; x++ {
				h := (29 - 3*i - x) * 5 / 9
				b(8+i*2+x, 17-h, 1, 2*h+1, s)
			}
		}
		p(1, 0x98ffe1, 16, 11, 16, 21)
		p(1, 0x15bb99, 16, 26, 29, 19)
	case homeMap:
		// Four alternating folds, a river, a dotted path and the arrival cross.
		for x := 1; x <= 42; x++ {
			fold := min(3, (x-1)/10)
			y := 3 + (x-1)%10*4/10
			if fold%2 == 0 {
				y = 9 - y
			}
			b(x, y, 1, 26, ink)
			if x < 3 || x > 40 {
				continue
			}
			b(x, y+1, 1, 23, 0xc08652)
			b(x, y+1, 1, 21, white)
			if x < 5 || x > 38 {
				continue
			}
			for k := 3; k <= 19; k++ {
				z := y + k
				sea := z < 16 && x < 16 || int(math.Abs(float64(z-16-int(6*math.Sin(float64(x-17)*.13))))) <= 2
				col := [2]int{0x73ed78, 0x47bb66}[fold%2]
				if sea {
					col = [2]int{0x40dbff, 0x1cb5ed}[fold%2]
				}
				if x%10 == 1 {
					col = 0x328e83
				}
				b(x, z, 1, 1, col)
			}
		}
		for _, q := range [][2]int{{7, 22}, {11, 20}, {15, 21}, {19, 20}, {20, 16}, {22, 13}, {25, 12}} {
			c(q[0], q[1], 1, white)
		}
		for i, col := range []int{berry, coral} {
			p(3-i, col, 28, 8, 34, 14)
			p(3-i, col, 34, 8, 28, 14)
		}
		b(28, 7, 2, 2, 0xffb6ac)
	case homeGuide:
		for x := 0; x < 2; x++ {
			for i := 0; i < 19; i++ {
				u := 21 - i
				if x == 1 {
					u = 22 + i
				}
				y := 5 + (18-i)*(18-i)/72
				b(u, y, 1, 25, ink)
				b(u, y+2, 1, 21, 0xc46845)
				if i < 17 {
					b(u, y+1, 1, 20, 0xffae51)
					b(u, y+1, 1, 18, white)
					b(u, y+17, 1, 2, 0xf4c593)
				}
				if i > 3 && i < 14 {
					for k := 0; k < 3; k++ {
						b(u, y+5+k*4, 1, 1, 0xa77b87)
					}
				}
			}
		}
		b(21, 9, 2, 23, 0x79374c)
		b(28, 6, 6, 13, berry)
		b(28, 6, 5, 11, coral)
		b(30, 16, 2, 3, white)
	case homeAwards:
		for _, x := range []int{10, 34} {
			c(x, 12, 8, ink)
			c(x, 12, 6, 0xe68c47)
			c(x, 11, 5, gold)
			c(x, 11, 3, ink)
		}
		b(18, 19, 9, 11, ink)
		b(20, 19, 5, 11, gold)
		b(12, 27, 21, 7, ink)
		b(14, 28, 17, 4, 0xb7623a)
		b(16, 28, 13, 2, gold)
		for y := 0; y < 19; y++ {
			h := 12 - max(0, y-9)*max(0, y-9)/10
			b(22-h, 4+y, 2*h+1, 2, ink)
			b(24-h, 4+y, 2*h-3, 1, 0xe88437)
			b(24-h, 4+y, 2*h-7, 1, gold)
		}
		b(9, 2, 27, 5, ink)
		b(10, 3, 25, 3, 0xffe185)
		b(11, 3, 17, 1, white)
		b(14, 8, 2, 6, white)
		p(1, white, 22, 10, 22, 16)
		p(1, white, 19, 13, 25, 13)
	case homeBoss:
		for _, q := range []int{-1, 1} {
			p(4, ink, 22+q*11, 14, 22+q*17, 10, 22+q*17, 5)
			p(2, 0xffdf9a, 22+q*11, 14, 22+q*17, 10, 22+q*17, 4)
		}
		c(22, 16, 14, ink)
		c(22, 16, 12, berry)
		c(22, 14, 10, coral)
		b(12, 20, 21, 12, ink)
		b(14, 20, 17, 10, 0xdf3c60)
		b(16, 24, 13, 4, ink)
		for _, x := range []int{16, 26} {
			b(x, 24, 3, 5, white)
		}
		for _, q := range []int{-1, 1} {
			p(3, ink, 22+q*4, 18, 22+q*9, 15)
			p(1, gold, 22+q*4, 19, 22+q*8, 17)
		}
		b(17, 6, 7, 2, 0xffada9)
	case homeOptions:
		for j := 0; j < 2; j++ {
			for k := 0; k < 8; k++ {
				angle := math.Pi * float64(k) / 4
				x, y := int(math.Round(13*math.Cos(angle))), int(math.Round(13*math.Sin(angle)))
				b(18+x+j*2, 14+y+j*2, 9-j*4, 9-j*4, []int{ink, 0xa7ddff}[j])
			}
			c(22, 18, 14-j*2, []int{ink, 0x7496d9}[j])
		}
		c(22, 16, 11, 0xa7ddff)
		c(22, 18, 8, 0x4f5796)
		c(22, 18, 6, ink)
		c(22, 18, 3, 0x66eddb)
		b(19, 5, 7, 2, white)
	case homeControls:
		for i, col := range []int{ink, 0x8963b6, 0xecc7ff} {
			for _, x := range []int{12, 32} {
				p(10-i*2, col, x, 14-i, x+(x-22)/3, 25-i)
			}
			b(12, 6+i, 21, 17-i*2, col)
		}
		b(7, 13, 11, 3, ink)
		b(11, 9, 3, 11, ink)
		for i, pt := range [][2]int{{31, 10}, {35, 14}, {31, 18}, {27, 14}} {
			c(pt[0], pt[1], 2, ink)
			c(pt[0], pt[1], 1, []int{gold, coral, 0x41eeda, 0x60b1ff}[i])
		}
		b(19, 9, 6, 2, white)
	case iconRestart:
		for i, s := range []int{ink, 0xff9756, gold} {
			for j := 0; j < 52; j++ {
				angle := float64(j)*math.Pi/32 - 1.42
				c(22+int(math.Round(12*math.Cos(angle))), 18+int(math.Round(12*math.Sin(angle))), 5-i*2, s)
			}
		}
		p(4, ink, 18, 3, 11, 8, 19, 14)
		p(2, gold, 18, 3, 11, 8, 19, 14)
	case iconHouse:
		b(7, 15, 30, 19, ink)
		b(10, 15, 24, 16, white)
		b(18, 21, 8, 11, 0x535380)
		b(28, 20, 4, 5, 0x45c0ce)
		p(5, ink, 5, 17, 22, 5, 39, 17)
		p(3, coral, 5, 17, 22, 5, 39, 17)
		p(1, 0xffb488, 5, 15, 22, 3, 39, 15)
	case homeExit:
		b(8, 3, 20, 30, ink)
		b(10, 5, 16, 26, 0xc47068)
		b(13, 7, 13, 22, 0x5c3958)
		p(2, white, 19, 18, 38, 18)
		p(2, white, 31, 11, 38, 18, 31, 25)
	}
	return a.RGBA
}

func (m *Manager) icon(dst *ebiten.Image, kind int, cx, cy, scale float32) {
	if m.icons[kind] == nil {
		m.icons[kind] = ebiten.NewImageFromImage(paintHomeIcon(kind))
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(scale), float64(scale))
	op.GeoM.Translate(float64(cx-22*scale), float64(cy-18*scale))
	dst.DrawImage(m.icons[kind], &op)
}

func (m *Manager) tile(d *ebiten.Image, r *render.Renderer, b game.Rect, kind int, label string, selected, locked bool) {
	tint := homeTints[kind]
	face, edge := menuSurface, menuRule
	if kind == homePlay {
		face = dusk(0x144c52)
		edge = menuTeal
	}
	if selected {
		face, edge = menuRaised, tint
		if kind == homePlay {
			face = dusk(0x157466)
		}
	}
	if locked {
		face = menuPanel
	}
	render.DrawPixelFrame(d, b, face, edge)
	fill(d, b.X+4, b.Y+2, b.W-8, 2, render.PremulColor(tint, 68))
	fill(d, b.X+4, b.Y+b.H-5, b.W-8, 3, render.PremulColor(menuInk, 118))
	x := b.X + b.W/2
	y := b.Y + (b.H-17)/2 - 1
	if selected {
		if m.Scene != SceneRoutes {
			for i := float32(0); i < 5; i++ {
				fill(d, x-5+i, b.Y-6+i, 11-2*i, 1, menuGold)
			}
		}
		fill(d, b.X+6, b.Y+b.H-3, b.W-12, 2, tint)
		y -= 1
	}
	m.icon(d, kind, x, y, 1)
	if locked {
		menuLock(d, b.X+b.W-17, b.Y+8, menuGold)
	}
	fg := menuCream
	if selected {
		fg = tint
	}
	if locked {
		fg = menuMuted
	}
	centerText(d, r, label, b.X, b.Y+b.H-22, b.W, fg)
}
