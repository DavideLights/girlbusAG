package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"girlbusAG/internal/game"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
)

var titleLettering = [...]string{
	".#### ##### ####. #.... ####. #...# .####",
	"#.... ..#.. #...# #.... #...# #...# #....",
	"#.... ..#.. #...# #.... #...# #...# #....",
	"#.### ..#.. ####. #.... ####. #...# .###.",
	"#...# ..#.. #.#.. #.... #...# #...# ....#",
	"#...# ..#.. #..#. #.... #...# #...# ....#",
	".#### ##### #...# ##### ####. .###. ####.",
}

func drawPixelLettering(dst *ebiten.Image, lettering []string, x, y, size float32, c color.Color) {
	for gy, row := range lettering {
		for gx, pixel := range row {
			if pixel == '#' {
				fill(dst, x+float32(gx)*size, y+float32(gy)*size, size, size, c)
			}
		}
	}
}

func (m *Manager) drawTitle(dst *ebiten.Image, r *render.Renderer, save *meta.SaveData, mx, my float32) {

	for i := 0; i < 12; i++ {
		fill(dst, 0, 0, 340-float32(i*6), 241, render.PremulColor(menuInk, 37))
	}
	if m.titleArt == nil {
		m.titleArt = ebiten.NewImage(310, 144)
		drawTitleArt(m.titleArt, r)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-6, -9)
	dst.DrawImage(m.titleArt, &op)
	if title := save.Profile.SelectedTitle; title != "" {
		menuChip(dst, r, fitText(title, 176), 351, 12, 190, menuGold)
	}
	card := mapCards[m.line]
	b := linePanel
	edge := card.accent
	if m.usingPointer && b.Contains(mx, my) {
		edge = menuCream
	}
	render.DrawPixelFrame(dst, b, menuPanel, edge)
	fill(dst, b.X+3, b.Y+3, b.W-6, 23, render.PremulColor(card.accent, 35))
	drawBusPictogram(dst, 43, 153, card.accent)
	r.DrawTextColored(dst, fmt.Sprintf("LINEA %02d", m.line+1), 65, 151, card.accent)
	r.DrawTextColored(dst, "CAMBIA", 230, 151, menuCream)
	menuChevron(dst, 276, 156, menuCream)
	r.DrawScaledText(dst, card.name, 42, 170, 2, menuCream, menuInk)
	r.DrawTextColored(dst, card.headline, 43, 201, card.accent)
	if !m.isWasm {
		box := titleButtonRect(homeExit)
		drawMenuButton(dst, r, box, "ESCI", m.buttonStyle(homeExit, box, mx, my))
		m.icon(dst, homeExit, box.X+12, box.Y+12, .5)
	}
	fill(dst, 0, 239, 640, 121, menuInk)
	fill(dst, 0, 239, 640, 2, menuRule)
	unlocked := save.Profile.IsBossRushUnlocked()
	for i, label := range homeLabels[:homeExit] {
		m.tile(dst, r, titleButtonRect(i), i, label, m.SelectedIdx == i, i == homeBoss && !unlocked)
	}
	focus := m.SelectedIdx
	hints := [...]string{"Parti per " + card.name, "Scegli una linea", "Impara e fai pratica", "Sfide, costumi e livree", "Affronta i sei boss", "Audio, video e velocità", "Configura i tasti", "Chiudi il gioco"}
	if unlocked {
		rec := save.Profile.Records[game.RushID]
		hints[homeBoss] = fmt.Sprintf("Record %d   Vittorie %d", rec.Score, rec.Wins)
	}
	if !unlocked {
		hints[homeBoss] = "Sblocca battendo tutti e 6 i boss"
	}
	key := "INVIO"
	if r.PadActive {
		key = "A"
	}
	r.DrawKeycap(dst, key, 16, 331, 40, 19, menuSurface, homeTints[focus], false)
	r.DrawTextColored(dst, hints[focus], 64, 333, menuCream)
	count := 0
	all := meta.AllChallenges()
	for _, ch := range all {
		if save.Profile.UnlockedChallenges[ch.ID] {
			count++
		}
	}
	stats := fmt.Sprintf("RECORD %d   CORSE %d   SFIDE %d/%d", save.Profile.BestScore, save.Profile.TotalRuns, count, len(all))
	r.DrawTextColored(dst, stats, 624-render.TextPixelWidth(stats, 1), 333, menuGold)
}

func drawTitleArt(dst *ebiten.Image, r *render.Renderer) {
	fill(dst, 36, 36, 15, 3, menuCoral)
	fill(dst, 53, 36, 8, 3, menuTeal)
	r.DrawTextColored(dst, "LINEE 01 + 02   /   ARCADE", 68, 30, menuMuted)
	drawPixelLettering(dst, titleLettering[:], 40, 61, 6, color.RGBA{162, 75, 111, 255})
	drawPixelLettering(dst, titleLettering[:], 36, 55, 6, menuCream)
	fill(dst, 36, 110, 260, 27, menuCoral)
	fill(dst, 39, 133, 254, 1, render.PremulColor(menuInk, 95))
	r.DrawScaledText(dst, "NEON STOP", 47, 107, 2, menuInk, color.Transparent)
	for i := 0; i < 3; i++ {
		fill(dst, 267+float32(i)*7, 119, 3, 9, menuInk)
	}
}

func drawBusPictogram(dst *ebiten.Image, x, y float32, c color.RGBA) {
	fill(dst, x+1, y, 12, 1, c)
	fill(dst, x, y+1, 14, 9, c)
	fill(dst, x+2, y+2, 4, 4, menuInk)
	fill(dst, x+8, y+2, 4, 4, menuInk)
	fill(dst, x+2, y+10, 3, 2, c)
	fill(dst, x+9, y+10, 3, 2, c)
}
