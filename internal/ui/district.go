package ui

import (
	"fmt"
	"girlbusAG/internal/game"
	"girlbusAG/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"image/color"
)

func mapToggleRect() game.Rect { return game.Rect{X: 476, Y: 47, W: 116, H: 25} }

func (m *Manager) drawDistrict(d *ebiten.Image, r *render.Renderer, w *game.World) {
	menuHeading(d, r, "Mappa", 305, 46)
	// Each map pixel represents five world pixels.
	const x, y = float32(320), float32(96)
	fill(d, x-1, y-1, 258, 146, menuRule)
	fill(d, x, y, 256, 144, menuSurface)
	if w.IsCampus() {
		fill(d, x, y, 256, 144, dusk(0x865b65))
	} else {
		fill(d, x, y+136, 256, 8, color.RGBA{58, 93, 131, 255})
		fill(d, x, y+25, 256, 5, menuRule)
		fill(d, x, y+106, 256, 5, menuRule)
		fill(d, x+101, y, 6, 136, menuRule)
		fill(d, x+149, y, 6, 136, menuRule)
	}
	for _, z := range w.ZTLZones {
		fill(d, x+z.X/5, y+z.Y/5, z.W/5, z.H/5, render.PremulColor(menuCoral, 116))
	}
	for _, b := range w.BusBays {
		fill(d, x+b.X/5, y+b.Y/5, b.W/5, b.H/5, render.PremulColor(menuGold, 100))
	}
	for _, p := range w.ParkIslands {
		fill(d, x+p.X/5, y+p.Y/5, p.W/5, p.H/5, color.RGBA{53, 101, 92, 255})
	}
	for _, pr := range w.Props {
		if !pr.Solid {
			continue
		}
		c := menuInk
		if pr.Kind >= game.PropFlorist && pr.Kind <= game.PropBooks {
			c = menuRule
		}
		fill(d, x+pr.X/5, y+pr.Y/5, pr.W/5, pr.H/5, c)
	}
	dot := func(wx, wy float32, c color.RGBA) {
		u, v := x+wx/5, y+wy/5
		fill(d, u-3, v-3, 7, 7, menuInk)
		fill(d, u-2, v-2, 5, 5, c)
	}
	for _, s := range w.Shops {
		dot(s.X, s.Y, menuTeal)
	}
	for _, ch := range w.Chests {
		if !ch.Opened {
			dot(ch.X, ch.Y, menuGold)
		}
	}
	for _, s := range w.SlotMachines {
		dot(s.X, s.Y, guideLilac)
	}
	if w.ExploreDistrict() {
		for _, c := range w.Cats {
			u, v := x+c.X/5, y+c.Y/5
			if c.Found {
				dot(c.X, c.Y, menuCoral)
			} else {
				fill(d, u-4, v-5, 9, 11, menuInk)
				r.DrawTextColored(d, "?", int(u)-2, int(v)-8, menuCoral)
			}
		}
	}
	if w.IsCampus() {
		for _, s := range w.Stamps {
			c := menuTeal
			if !s.Found {
				c = menuGold
			}
			u, v := x+s.X/5, y+s.Y/5
			fill(d, u-5, v-6, 11, 13, menuInk)
			fill(d, u-3, v-4, 7, 9, c)
			fill(d, u-2, v-2, 5, 1, menuInk)
			fill(d, u-2, v, 4, 1, menuInk)
		}
	}
	wx, wy := x+w.Player.X/5, y+w.Player.Y/5
	fill(d, wx-5, wy-5, 11, 11, menuInk)
	fill(d, wx-4, wy-1, 9, 3, menuCream)
	fill(d, wx-1, wy-4, 3, 9, menuCream)
	for i, l := range []struct {
		name string
		c    color.RGBA
	}{{"+ Tu", menuCream}, {"Shop", menuTeal}, {"Baule", menuGold}, {"Slot", guideLilac}, {"? Gatto", menuCoral}} {
		if i == 4 && !w.ExploreDistrict() {
			continue
		}
		r.DrawTextColored(d, l.name, 319+i*54, 244, l.c)
	}
	if w.ExploreDistrict() {
		r.DrawTextColored(d, fmt.Sprintf("Gatti salutati  %d / %d", w.CatsFound, len(w.Cats)), 319, 267, menuGold)
		tip := "4 gatti in una corsa  /  Titolo Gattaro Neon"
		if w.CatsFound == len(w.Cats) {
			tip = "Il quartiere fa le fusa!"
		}
		r.DrawTextColored(d, tip, 319, 285, menuCream)
	} else if w.IsCampus() {
		r.DrawTextColored(d, fmt.Sprintf("Timbri %d/4", w.StampsFound), 523, 244, menuGold)
		r.DrawTextColored(d, "Rosso  Riservato   /   Giallo  Area bus", 319, 265, menuMuted)
		r.DrawTextColored(d, "4 timbri in una corsa  /  Titolo Con lode", 319, 284, menuCream)
	} else {
		r.DrawTextColored(d, "Rosso  ZTL   /   Giallo  Area bus", 319, 275, menuMuted)
	}
}
