package ui

import (
	"girlbusAG/assets"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

func dusk(v int) color.RGBA { return color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255} }

// The city is baked once. Only the tram, glints and characters need animation.
func cityAtDusk() *ebiten.Image {
	d := ebiten.NewImage(640, 360)
	bands := []int{0x29214d, 0x49316b, 0x83447e, 0xc35783, 0xf67683, 0xffac83}
	for i := 0; i < len(bands)-1; i++ {
		a, b := dusk(bands[i]), dusk(bands[i+1])
		for j := 0; j < 20; j++ {
			mix := func(x, y byte) byte { return byte((int(x)*(20-j) + int(y)*j) / 20) }
			fill(d, 0, float32(i*40+j*2), 640, 2, color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255})
		}
	}
	for i := 0; i < 55; i++ {
		fill(d, float32(i*173%640), float32(i*i*7%87), 1, 1, menuGold)
	}
	for i, c := range []int{0xf87886, 0xffaa86, 0xffdb9c} {
		vector.DrawFilledCircle(d, 487, 110, float32(76-i*5), dusk(c), false)
	}
	for i := 0; i < 6; i++ {
		fill(d, 420, float32(111+i*10), 134, float32(i+1), dusk(0xf78283))
	}
	for i := 0; i < 11; i++ {
		x, y := float32(270+i*113%370), float32(44+i*39%83)
		fill(d, x, y, 44, 2, dusk(0xf591a2))
		fill(d, x+14, y-3, 21, 3, dusk(0xf591a2))
	}
	for layer, c := range []int{0xb35979, 0x743965, 0x412952} {
		for i := 0; i < 31; i++ {
			x := float32(i*23 - layer*7)
			top := float32(92 + layer*25 + (i*53+i*i*13+layer*17)%65)
			if x > 420 && x < 540 {
				top += 32
			}
			fill(d, x, top, 24, 237-top, dusk(c))
			fill(d, x+3, top-5, 13, 6, dusk(c))
			if i%3 == 0 {
				fill(d, x+7, top-23, 1, 19, dusk(c))
				fill(d, x+7, top-23, 2, 2, menuCoral)
			}
			for y := top + 5; y < 210; y += 7 {
				for k := 0; k < 4; k++ {
					if (i*37+k*13+int(y))%5 < 2 {
						fill(d, x+3+float32(k*5), y, 3, 2, dusk(0xffb287))
					}
				}
			}
		}
	}
	for _, x := range []float32{332, 411, 490, 569} {
		fill(d, x, 148, 5, 72, menuInk)
	}
	fill(d, 300, 142, 340, 9, menuInk)
	fill(d, 300, 142, 340, 1, menuGold)
	for i := 0; i < 3; i++ {
		vector.StrokeLine(d, 310, 25+float32(i*5), 640, 80+float32(i*5), 1, menuInk, false)
	}
	fill(d, 610, 21, 6, 194, menuInk)
	fill(d, 595, 64, 42, 5, menuInk)
	fill(d, 0, 210, 640, 150, dusk(0x272139))
	for i := 0; i < 155; i++ {
		x, y := float32(i*97%640), float32(212+i*17%116)
		fill(d, x, y, float32(i%22+3), 1, dusk(0x443051))
	}
	fill(d, 290, 215, 350, 2, dusk(0xa05472))
	return d
}

func (m *Manager) drawSkyline(d *ebiten.Image, r *render.Renderer, s *meta.SaveData) {
	if m.skyline == nil {
		m.skyline = cityAtDusk()
	}
	d.DrawImage(m.skyline, nil)
	t := m.titleTime
	for i := 0; i < 4; i++ {
		x := float32(650 - (t/2)%670 + i*69)
		fill(d, x, 127, 67, 15, menuInk)
		fill(d, x, 138, 67, 2, menuCoral)
		for k := 0; k < 7; k++ {
			fill(d, x+3+float32(k*9), 129, 6, 6, menuGold)
		}
	}
	for i := 0; i < 15; i++ {
		x, y := float32(313+i*71%320), float32(7+i*19%65)
		if (t/9+i*3)%17 < 4 {
			fill(d, x-2, y, 5, 1, menuCream)
			fill(d, x, y-2, 1, 5, menuCream)
		}
	}
	bus := assets.SpriteBusNeon
	if s.Profile.SelectedBusSkin == meta.BusGoldDrift {
		bus = assets.SpriteBusGold
	}
	fill(d, 337, 215, 273, 10, menuInk)
	drawSpriteIconCentered(d, r, bus, 451, 161, 3)
	if m.line == titleMapCampus {
		fill(d, 544, 122, 15, 15, menuInk)
		for _, dy := range []float32{0, 6, 12} {
			fill(d, 547, 122+dy, 9, 3, menuGold)
		}
		fill(d, 553, 125, 3, 3, menuGold)
		fill(d, 547, 131, 3, 3, menuGold)
	}
	for i := 0; i < 16; i++ {
		x := float32(342 + i*17)
		fill(d, x, 228+float32(i%3)*2, 12, 1, render.PremulColor(menuTeal, 90))
	}
	// The lineup shares the in-game sprite strips. Stagger the blinks and breaths.
	for i := 0; i < 4; i++ {
		name := render.StopCast(m.line == titleMapCampus, i)
		x, y := 348+i*58, 199+i%2*4
		fill(d, float32(x-18), float32(y+33), 36, 5, menuInk)
		drawPortrait(d, r.Sprites().Cast(name, portraitFrame(t+23+i*57)), float64(x), float64(y), 2)
	}
	fill(d, 560, 233, 54, 5, menuInk)
	drawOutfit(d, r, s.Profile.SelectedPlayerSkin, t+137, 586, 181, 3)
}

func portraitFrame(t int) int {
	frame := (t / 38) % 2
	if t%241 < 5 {
		frame = 2
	}
	return frame
}
func drawOutfit(d *ebiten.Image, r *render.Renderer, skin, t int, x, y, scale float64) {
	drawPortrait(d, r.Sprites().PlayerFrame(skin, portraitFrame(t)), x, y, scale)
}
func drawPortrait(d, img *ebiten.Image, x, y, scale float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-20, -20)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	d.DrawImage(img, op)
}
