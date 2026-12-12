package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"girlbusAG/internal/game"
)

var (
	actionCream = color.RGBA{255, 243, 224, 255}
	actionTeal  = color.RGBA{114, 226, 197, 255}
	actionCoral = color.RGBA{255, 136, 122, 255}
)

func snapPixel(value float32) float32 {
	return float32(math.Round(float64(value)))
}

func drawContactShadow(dst *ebiten.Image, x, y, width float32) {
	x, y = snapPixel(x), snapPixel(y)
	outer := Premul(26, 16, 38, 72)
	inner := Premul(26, 16, 38, 104)
	vector.DrawFilledRect(dst, x-width/2, y, width, 2, outer, false)
	vector.DrawFilledRect(dst, x-width/2+2, y-1, width-4, 4, outer, false)
	vector.DrawFilledRect(dst, x-width/2+3, y, width-6, 2, inner, false)
}

func drawImpactSparks(dst *ebiten.Image, x, y, radius, fade float32, tint color.RGBA, shield bool) {
	vector.StrokeCircle(dst, x, y, max(3, radius*0.72), 1.5, PremulColor(tint, uint8(136*fade)), true)
	vector.StrokeCircle(dst, x, y, max(2, radius*0.48), 1, PremulColor(actionCream, uint8(105*fade)), true)
	sparks := 8
	if shield {
		sparks = 6
	}
	for i := 0; i < sparks; i++ {
		angle := (float64(i) + 0.5) * 2 * math.Pi / float64(sparks)
		dx, dy := float32(math.Cos(angle)), float32(math.Sin(angle))
		x1, y1 := x+dx*(radius-4), y+dy*(radius-4)
		x2, y2 := x+dx*(radius+4+6*fade), y+dy*(radius+4+6*fade)
		vector.StrokeLine(dst, x1, y1, x2, y2, 2.2, PremulColor(tint, uint8(230*fade)), true)
		vector.StrokeLine(dst, x1, y1, (x1+x2)*0.5, (y1+y2)*0.5, 1.0, PremulColor(actionCream, uint8(210*fade)), true)
		vector.DrawFilledRect(dst, snapPixel(x2)-1, snapPixel(y2)-1, 2, 2, PremulColor(actionCream, uint8(240*fade)), false)
	}
}

func drawTether(dst *ebiten.Image, x1, y1, x2, y2, clock float32, tint color.RGBA) {
	dx, dy := x2-x1, y2-y1
	length := float32(math.Hypot(float64(dx), float64(dy)))
	nx, ny := float32(0), float32(0)
	if length > 1 {
		nx, ny = -dy/length, dx/length
	}
	vector.StrokeLine(dst, x1, y1, x2, y2, 5, PremulColor(tint, 42), true)
	vector.StrokeLine(dst, x1, y1, x2, y2, 3, Premul(27, 18, 42, 172), true)
	vector.StrokeLine(dst, x1, y1, x2, y2, 1.5, PremulColor(tint, 240), true)
	for i := 0; i < 3; i++ {
		phase := clock*2.1 + float32(i)/3.0
		phase -= float32(math.Floor(float64(phase)))
		wobble := float32(math.Sin(float64(phase*math.Pi*4+clock*6))) * 2.2
		x := snapPixel(x1 + dx*phase + nx*wobble)
		y := snapPixel(y1 + dy*phase + ny*wobble)
		vector.DrawFilledRect(dst, x-1.5, y-1.5, 3, 3, PremulColor(tint, 220), false)
		vector.DrawFilledRect(dst, x-0.5, y-0.5, 2, 2, actionCream, false)
	}
}

func drawHazardWarning(dst *ebiten.Image, x1, y1, x2, y2, progress float32, cruiser bool) {
	dx, dy := x2-x1, y2-y1
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length < 1 {
		return
	}

	halfWidth := float32(6)
	if cruiser {
		halfWidth = 9
	}
	nx, ny := -dy/length*halfWidth, dx/length*halfWidth
	edge := PremulColor(actionCoral, uint8(92+116*progress))
	vector.StrokeLine(dst, x1, y1, x2, y2, 2*halfWidth, Premul(82, 21, 45, uint8(58+42*progress)), true)
	vector.StrokeLine(dst, x1+nx, y1+ny, x2+nx, y2+ny, 1, edge, true)
	vector.StrokeLine(dst, x1-nx, y1-ny, x2-nx, y2-ny, 1, edge, true)
	vector.StrokeLine(dst, x1, y1, x2, y2, 1, PremulColor(actionCoral, 174), true)
	vector.StrokeLine(dst, x1, y1, x1+dx*progress, y1+dy*progress, 2, PremulColor(actionCream, uint8(82+148*progress)), true)
}

func drawStopDeployment(dst *ebiten.Image, x, y, height, age float32, tint color.RGBA) {
	fade := 1 - clampF(age/0.18, 0, 1)
	if fade <= 0 {
		return
	}
	vector.StrokeLine(dst, x-13, y+11, x-13, y-height-15, 1, PremulColor(tint, uint8(190*fade)), false)
	vector.StrokeLine(dst, x+13, y+11, x+13, y-height-15, 1, PremulColor(tint, uint8(190*fade)), false)
	vector.DrawFilledRect(dst, x-13, y+11, 6, 1, PremulColor(actionCream, uint8(225*fade)), false)
	vector.DrawFilledRect(dst, x+8, y+11, 6, 1, PremulColor(actionCream, uint8(225*fade)), false)
}

func drawDashStreak(dst *ebiten.Image, x, y, dx, dy, fade float32, tint color.RGBA) {
	vector.StrokeLine(dst, x-dx*36-dy*5, y-dy*36+dx*5, x-dx*8-dy*5, y-dy*8+dx*5, 1.8, PremulColor(tint, uint8(165*fade)), true)
	vector.StrokeLine(dst, x-dx*25+dy*7, y-dy*25-dx*7, x-dx*5+dy*7, y-dy*5-dx*7, 1.2, PremulColor(actionCream, uint8(190*fade)), true)
	vector.StrokeLine(dst, x-dx*28, y-dy*28, x-dx*4, y-dy*4, 1.5, PremulColor(tint, uint8(125*fade)), true)
	vector.DrawFilledRect(dst, snapPixel(x-dx*10)-1, snapPixel(y-dy*10)-1, 2, 2, PremulColor(actionCream, uint8(220*fade)), false)
}

func drawStopPanel(dst *ebiten.Image, x, y, width, height float32, accent color.RGBA) {
	DrawPixelFrame(dst, game.Rect{X: x, Y: y, W: width, H: height}, runPlum, accent)
	vector.DrawFilledRect(dst, x+5, y+2, width-10, 17, PremulColor(accent, 44), false)
	vector.DrawFilledRect(dst, x+5, y+19, width-10, 1, PremulColor(accent, 140), false)
}

// Draw the next direction at twice the stroke width of the compass icons.
// Completed steps become checks so the eye can resume at the first arrow.
func drawBoardingSequence(d *ebiten.Image, box game.Rect, combo *game.ComboState, hover int) {
	edge := actionTeal
	if combo.LastErrorFlash > 0 || combo.StrictMode {
		edge = actionCoral
	}
	DrawPixelFrame(d, box, runPlum, edge)
	for step, dir := range combo.Sequence {
		x, y := box.X+23+float32(step)*34, box.Y+18
		current := step == combo.ComboIndex
		if step < combo.ComboIndex {
			if step == combo.ComboIndex-1 && combo.StepFlash > 0 {
				DrawPixelFrame(d, game.Rect{X: x - 12, Y: y - 11, W: 24, H: 22}, color.RGBA{18, 65, 68, 255}, runTeal)
			}
			vector.StrokeLine(d, x-6, y, x-2, y+4, 3, runTeal, false)
			vector.StrokeLine(d, x-2, y+4, x+6, y-5, 3, runTeal, false)
			continue
		}
		face, outline, ink := runFace, runLine, runCream
		if current {
			face, outline, ink = runGold, runCream, runInk
			if hover == dir {
				face = runTeal
			}
			if combo.LastErrorFlash > 0 {
				face = runCoral
			}
		}
		DrawPixelFrame(d, game.Rect{X: x - 14, Y: y - 13, W: 28, H: 26}, face, outline)
		dx, dy := float32(0), float32(0)
		switch dir {
		case game.ActionLeft:
			dx = -1
		case game.ActionRight:
			dx = 1
		case game.ActionUp:
			dy = -1
		case game.ActionDown:
			dy = 1
		}
		vector.StrokeLine(d, x-7*dx, y-7*dy, x+6*dx, y+6*dy, 4, ink, false)
		for _, sign := range []float32{-1, 1} {
			vector.StrokeLine(d, x+7*dx, y+7*dy, x+sign*7*dy, y+sign*7*dx, 4, ink, false)
		}
	}
	frac := float32(0)
	if combo.MaxTimer > 0 {
		frac = clampF(combo.Timer/combo.MaxTimer, 0, 1)
	}
	timerColor := actionTeal
	if frac < 0.35 {
		timerColor = actionCoral
	}
	drawRunMeter(d, box.X+8, box.Y+35, box.W-16, 6, frac, timerColor)
}

const uniCellSize = 11

var uniRouteMarkers = [game.NodeBoard + 1]struct {
	label  string
	fill   color.RGBA
	symbol [5]string
}{
	game.NodeBlue: {
		label: "BONUS XP", fill: color.RGBA{123, 203, 255, 255},
		symbol: [5]string{"#.#.##.", "#.#.#.#", ".#..##.", "#.#.#..", "#.#.#.."},
	},
	game.NodeYellow: {
		label: "COLPI LENTI", fill: color.RGBA{255, 212, 115, 255},
		symbol: [5]string{".#####.", "..#.#..", "...#...", "..#.#..", ".#####."},
	},
	game.NodeBoard: {
		label: "ARRIVO", fill: color.RGBA{145, 239, 171, 255},
		symbol: [5]string{".#####.", ".#.#.#.", ".#####.", ".#.....", ".#....."},
	},
}

func (r *Renderer) drawUniRoute(dst *ebiten.Image, x, y float32, state *game.MinigameState) {
	for gy, row := range state.GridNodes {
		for gx, node := range row {
			cx := x + 8 + float32(gx)*(uniCellSize+1)
			cy := y + 6 + float32(gy)*(uniCellSize+1)
			drawUniRouteNode(dst, cx, cy, node)
			if gx == state.GridX && gy == state.GridY {
				vector.StrokeRect(dst, cx+0.5, cy+0.5, uniCellSize-1, uniCellSize-1, 1, actionCream, false)
				// A light diamond distinguishes the current cell from the trail.
				for row := -3; row <= 3; row++ {
					half := 3 - float32(math.Abs(float64(row)))
					vector.DrawFilledRect(dst, cx+5-half, cy+5+float32(row), 1+2*half, 1, actionCream, false)
				}
			}
		}
	}

	vector.DrawFilledRect(dst, x+58, y+21, 75, 1, Premul(226, 210, 238, 55), false)
	for i, kind := range [...]int{game.NodeBoard, game.NodeBlue, game.NodeYellow} {
		lineY := y + 7 + float32(i)*16
		drawUniRouteNode(dst, x+58, lineY, kind)
		marker := uniRouteMarkers[kind]
		if i == 0 && state.CueTime > 0 {
			r.drawTextColored(dst, state.Cue, int(x+72), int(lineY)-2, runCoral)
			continue
		}
		r.drawTextColored(dst, marker.label, int(x+72), int(lineY)-2, marker.fill)
	}
}

func drawUniRouteNode(dst *ebiten.Image, x, y float32, kind int) {
	if kind < game.NodeBlue || kind > game.NodeVisited {
		vector.DrawFilledRect(dst, x, y, uniCellSize, uniCellSize, Premul(54, 59, 86, 230), false)
		return
	}
	if kind == game.NodeVisited {
		vector.DrawFilledRect(dst, x, y, uniCellSize, uniCellSize, Premul(47, 133, 131, 220), false)
		vector.DrawFilledRect(dst, x+4, y+4, 3, 3, Premul(173, 241, 216, 170), false)
		return
	}
	marker := uniRouteMarkers[kind]
	vector.DrawFilledRect(dst, x, y, uniCellSize, uniCellSize, marker.fill, false)
	for sy, row := range marker.symbol {
		for sx, pixel := range row {
			if pixel == '#' {
				vector.DrawFilledRect(dst, x+2+float32(sx), y+3+float32(sy), 1, 1, colOutline, false)
			}
		}
	}
}
