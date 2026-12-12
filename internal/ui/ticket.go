package ui

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"

	"girlbusAG/internal/game"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
)

const photoW, photoH = 194, 108

// UI previews use their own renderer and simulation, isolated from the run,
// cursor, shake, particles and camera in the main game.
func (m *Manager) postcard(r *render.Renderer, index int) *ebiten.Image {
	if m.mapPreviews[index] != nil {
		return m.mapPreviews[index]
	}
	img := ebiten.NewImage(photoW, photoH)
	switch index {
	case titleMapCity, titleMapCampus:
		scene := ebiten.NewImage(game.ScreenWidth, game.ScreenHeight)
		v := render.NewRenderer(r.Sprites())
		v.SetPlayingActive(false)
		world := game.NewWorldWithSeed(101)
		if index == titleMapCampus {
			world = game.NewCampusWorld(101)
		}
		v.DrawWorldScene(scene, world, false)
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(-126, -38)
		op.GeoM.Scale(.5, .5)
		img.DrawImage(scene, &op)

	case titleMapBeach:
		drawSeaside(img)
	}
	m.mapPreviews[index] = img
	return img
}

func (m *Manager) drawTicket(d *ebiten.Image, r *render.Renderer, index int, save *meta.SaveData) {
	card := mapCards[index]
	drawBusPictogram(d, 413, 22, card.accent)
	r.DrawTextColored(d, fmt.Sprintf("LINEA %02d", index+1), 435, 20, card.accent)
	status := "SELEZIONATA"
	if index == titleMapBeach {
		status = "IN ARRIVO"
	} else if index != m.trip.target {
		status = "ANTEPRIMA"
	}
	r.DrawTextColored(d, status, 606-render.TextPixelWidth(status, 1), 20, menuCream)
	fill(d, 399, 48, 1, 284, menuRule)
	menuHeading(d, r, card.name, 412, 45)
	fill(d, 411, 79, 196, 110, card.accent)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(412, 80)
	d.DrawImage(m.postcard(r, index), &op)
	if index == titleMapBeach {
		centerText(d, r, card.headline, 411, 192, 196, card.accent)
		centerText(d, r, card.description, 411, 220, 196, menuCream)
		drawMenuButton(d, r, game.Rect{X: 412, Y: 267, W: 194, H: 65}, "SOLO ANTEPRIMA", menuButtonStyle{locked: true})
		return
	}
	rec := save.Profile.Records[game.Lines[index].ID]
	quest := "Gatti"
	if index == titleMapCampus {
		quest = "Timbri"
	}
	fill(d, 412, 168, 194, 20, render.PremulColor(menuInk, 239))
	centerText(d, r, fitText(fmt.Sprintf("Record %d   /   Vittorie %d", rec.Score, rec.Wins), 190), 412, 170, 194, menuCream)
	centerText(d, r, fmt.Sprintf("Serie x%d    %s %d/4", rec.Streak, quest, rec.Secrets), 411, 191, 196, card.accent)
	if tag := rec.Medal(); tag != "" {
		accent := dusk(0xffaa78)
		if tag == "ARGENTO" {
			accent = guideSky
		} else if tag == "ORO" {
			accent = menuGold
		}
		fill(d, 419, 86, 74, 20, menuInk)
		drawStarOutlineIcon(d, 430, 96, accent)
		r.DrawTextColored(d, tag, 442, 88, accent)
	}
	for i := 0; i < 4; i++ {
		x := float32(436 + 49*i)
		fill(d, x-21, 212, 42, 37, menuSurface)
		drawPortrait(d, r.Sprites().Cast(render.StopCast(index == titleMapCampus, i), portraitFrame(m.titleTime+i*45)), float64(x), 230, 1)
		fill(d, x-21, 248, 42, 2, []color.RGBA{guideLilac, guideSky, menuCoral, menuTeal}[i])
		if rec.Trials[i] > 0 {
			centerText(d, r, fmt.Sprintf("%d%%", rec.Trials[i]), x-21, 249, 42, menuGold)
		}
	}
	if index != m.trip.target {
		centerText(d, r, "Clicca la fermata", 411, 282, 196, menuCream)
		centerText(d, r, "per sceglierla", 411, 299, 196, menuMuted)
		return
	}
	key := "P"
	if r.PadActive {
		key = "Y"
	}
	hover := m.usingPointer && routeLab.Contains(m.pointerX, m.pointerY)
	m.tile(d, r, routePlay, homePlay, "GIOCA", !hover, false)
	m.tile(d, r, routeLab, homeGuide, "PROVA ["+key+"]", hover, false)
}

func drawSeaside(d *ebiten.Image) {
	for i, ink := range []int{0x7560a4, 0xa866a0, 0xe9778a, 0xff997a, 0xffc882, 0x437e9d, 0x438eaa, 0x58b2b1, 0x97d4ba, 0xfad49e, 0xf3b080} {
		fill(d, 0, float32(i*10), photoW, 10, dusk(ink))
	}
	vector.DrawFilledCircle(d, 119, 38, 23, dusk(0xffe6a1), false)
	fill(d, 0, 50, 194, 13, dusk(0x517e9f))
	for i := 0; i < 15; i++ {
		y := float32(51 + i*2)
		fill(d, float32(102+i*11%21), y, float32(30-i), 1, menuGold)
		fill(d, float32(i*37%185), y+3, 12, 1, menuTeal)
	}
	for _, x := range []float32{19, 55, 175} {
		y := float32(23)
		if x == 55 {
			y = 40
		}
		vector.StrokeLine(d, x, y, x+9, 100, 6, dusk(0x45264b), false)
		for _, s := range []float32{-1, 1} {
			for i := 0; i < 3; i++ {
				for j := 0; j < 20; j++ {
					k := float32(j)
					fill(d, x+s*k, y+k*(float32(i)*.78-1)+k*k*.038, 4, 5, dusk(0x282044))
				}
			}
		}
	}
	fill(d, 141, 75, 3, 26, menuInk)
	for j := 0; j < 10; j++ {
		fill(d, float32(139-2*j), float32(68+j), float32(7+4*j), 1, menuCoral)
		fill(d, float32(141-j), float32(68+j), float32(3+2*j), 1, menuCream)
	}
}
