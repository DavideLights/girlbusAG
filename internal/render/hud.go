package render

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"girlbusAG/assets"
	"girlbusAG/internal/game"
)

// HotbarSlotRect returns the virtual screen rectangle for archetype slot i (0..3).
func HotbarSlotRect(i int) game.Rect {
	const (
		cardW = float32(72)
		cardH = float32(38)
		gap   = float32(6)
	)
	totalCardsW := 4*cardW + 3*gap
	dockW := totalCardsW + 76
	dockX := (game.ScreenWidth - dockW) * 0.5
	dockY := float32(game.ScreenHeight) - cardH - 6
	return game.Rect{
		X: dockX + float32(i)*(cardW+gap),
		Y: dockY,
		W: cardW,
		H: cardH,
	}
}

// LevelUpCardRect returns the virtual screen rectangle for upgrade card i (0..2).
func LevelUpCardRect(i int) game.Rect {
	return game.Rect{
		X: float32(44 + i*188),
		Y: 86,
		W: 174,
		H: 204,
	}
}

// ShopChoiceRect returns the virtual screen rectangle for Vending Shop row i (0..3).
func ShopChoiceRect(i int) game.Rect {
	return game.Rect{
		X: 144,
		Y: 104 + float32(i)*36,
		W: 352,
		H: 30,
	}
}

// ShopCloseRect returns the close button rectangle for the Vending Shop modal.
func ShopCloseRect() game.Rect {
	return game.Rect{X: 256, Y: 274, W: 128, H: 24}
}

// SlotSpinRect returns the SPIN button rectangle for Rizz-Slots 777.
func SlotSpinRect() game.Rect {
	return game.Rect{X: 162, Y: 256, W: 196, H: 30}
}

// SlotCloseRect returns the EXIT button rectangle for Rizz-Slots 777.
func SlotCloseRect() game.Rect {
	return game.Rect{X: 372, Y: 256, W: 106, H: 30}
}

// TutorialGuideRect returns the compact [GUIDA] button rectangle in the tutorial sandbox bar.
func TutorialGuideRect() game.Rect {
	return game.Rect{X: 500, Y: 33, W: 60, H: 26}
}

// TutorialExitRect returns the compact [MENU] button rectangle in the tutorial sandbox bar.
func TutorialExitRect() game.Rect {
	return game.Rect{X: 566, Y: 33, W: 60, H: 26}
}

// drawHUD delegates to DrawHUDAndOverlays so both legacy and exported entry points stay in sync.
func (r *Renderer) drawHUD(screen *ebiten.Image, w *game.World) {
	r.DrawHUDAndOverlays(screen, w)
}

// DrawHUDAndOverlays renders the HUD, diegetic controls, and active modal.
func (r *Renderer) DrawHUDAndOverlays(screen *ebiten.Image, w *game.World) {
	if w.Trial != nil {
		r.campusTrial(screen, w.Trial)
		return
	}
	if w.Lab {
		r.campusLab(screen, w)
		return
	}
	if !w.TutorialMode {
		r.drawTopHUDBar(screen, w)
	}

	subBarY := float32(42)
	if w.TutorialMode {
		r.drawTutorialSandboxBar(screen, w)
		subBarY = 70
	} else {
		r.drawCenterStatusBanner(screen, w)
	}
	if notificationsVisible(w) {
		streakY := subBarY
		if r.drawBossKeyBadge(screen, w, subBarY) {
			streakY += 23
		}
		r.drawStreakBadge(screen, w, streakY)
		toastY := notificationTop(w, subBarY)
		if !r.drawChallengeToast(screen, toastY) {
			r.drawRelicToast(screen, w, toastY)
		}
		r.drawRelicTray(screen, w, subBarY)
	}

	r.drawBottomHotbarDock(screen, w)

	if r.playingActive && !w.PendingLevelUp && !w.ShopMenu.Active && !w.SlotModal.Active {
		r.drawDiegeticStopUI(screen, w, r.lastCamX, r.lastCamY)
		r.drawCriticalOffscreenArrows(screen, w)
		if w.QuipTimer > 0 && w.QuipText != "" && w.FocusedStop() == nil && !w.TutorialMode {
			r.drawArcadeQuipBanner(screen, w)
		}
	}

	if w.PendingLevelUp {
		r.drawLevelUpModal(screen, w)
	} else if w.ShopMenu.Active {
		r.drawShopModal(screen, w)
	} else if w.SlotModal.Active {
		r.drawSlotModal(screen, w)
	}
}

var (
	runCream = color.RGBA{255, 240, 216, 255}
	runMuted = color.RGBA{200, 181, 190, 255}
	runInk   = color.RGBA{28, 19, 34, 255}
	runPlum  = color.RGBA{40, 15, 48, 255}
	runFace  = color.RGBA{68, 32, 83, 255}
	runLine  = color.RGBA{120, 78, 129, 255}
	runTeal  = color.RGBA{105, 255, 215, 255}
	runCoral = color.RGBA{255, 136, 122, 255}
	runGold  = color.RGBA{255, 209, 133, 255}
	runLilac = color.RGBA{220, 147, 255, 255}
	runSky   = color.RGBA{136, 194, 237, 255}
	runPink  = color.RGBA{255, 153, 188, 255}
)

func drawRunPanel(screen *ebiten.Image, box game.Rect, face, border color.Color) {
	DrawPixelFrame(screen, box, face, border)
}

func drawRunMeter(screen *ebiten.Image, x, y, width, height, fraction float32, accent color.RGBA) {
	vector.DrawFilledRect(screen, x, y, width, height, runInk, false)
	vector.DrawFilledRect(screen, x, y+height-1, width, 1, runLine, false)
	fill := float32(math.Round(float64((width - 2) * clampF(fraction, 0, 1))))
	if fill > 0 {
		vector.DrawFilledRect(screen, x+1, y+1, fill, height-2, accent, false)
	}
}

func (r *Renderer) drawRunCentered(screen *ebiten.Image, label string, centerX float32, y int, tint color.Color) {
	r.drawTextColored(screen, label, int(centerX-float32(textPixelWidth(label, 1))*0.5), y, tint)
}

func (r *Renderer) drawTopHUDBar(screen *ebiten.Image, w *game.World) {
	p := &w.Player
	// Hearts collapse to a counter when upgrades outgrow the row.
	n := min(p.MaxHP, 8)
	for i := 0; i < n; i++ {
		tint := color.RGBA{255, 68, 108, 255}
		if i*p.MaxHP >= p.HP*n {
			tint = runLine
		}
		emblem(screen, heartMark, 8+float32(i*17), 4, 1, tint)
	}
	hpX := 10 + 17*n
	if p.MaxHP > 8 {
		r.drawTextColored(screen, fmt.Sprintf("%d/%d", p.HP, p.MaxHP), hpX, 3, runCream)
	}
	chronos := float32(0)
	if p.ChronosMax > 0 {
		chronos = p.ChronosMeter / p.ChronosMax
	}
	tone := runTeal
	hint := r.controlHint(r.Keys[5], "LT")
	if p.ChronosActive {
		tone = runGold
		hint = "ON"
	}
	drawRunPanel(screen, game.Rect{X: 6, Y: 20, W: 122, H: 16}, runPlum, runLilac)
	r.drawTextColored(screen, "CHRONOS", 12, 20, runCream)
	hintWidth := max(20, textPixelWidth(hint, 1)+6)
	drawRunMeter(screen, 58, 24, 68-float32(hintWidth), 8, chronos, tone)
	r.drawRunCentered(screen, hint, 126-float32(hintWidth/2), 20, tone)

	// Leave clear gaps between information groups so the street shows through.
	drawRunPanel(screen, game.Rect{X: 201, Y: 3, W: 68, H: 20}, runPlum, runGold)
	r.DrawSpriteIcon(screen, assets.SpriteIconCoin, 206, 7, 1)
	r.drawRunCentered(screen, fmt.Sprintf("$%d", p.Cash), 242, 5, runGold)
	drawRunPanel(screen, game.Rect{X: 280, Y: 2, W: 80, H: 24}, runPlum, runPink)
	elapsed := int(w.RunTime)
	timeText := fmt.Sprintf("%02d:%02d", elapsed/60, elapsed%60)
	if len(timeText) == 5 {
		drawClock(screen, timeText)
	} else {
		r.drawRunCentered(screen, timeText, 320, 6, runCream)
	}
	drawRunPanel(screen, game.Rect{X: 371, Y: 3, W: 128, H: 20}, runPlum, runLilac)
	r.drawTextColored(screen, fmt.Sprintf("FASE %d", w.DifficultyTier), 378, 5, runSky)
	r.drawTextColored(screen, fmt.Sprintf("LV %d", p.Level), 423, 5, runCream)
	xp := float32(0)
	if p.NextLevelXP > 0 {
		xp = float32(p.XP) / float32(p.NextLevelXP)
	}
	drawRunMeter(screen, 461, 9, 32, 8, xp, runLilac)
	for i := 0; i < 5; i++ {
		tint := runLine
		if i < w.Police.Stars {
			tint = runGold
		}
		emblem(screen, starMark, 540+float32(i*19), 5, 1, tint)
	}
	if w.Police.Stars > 0 {
		mult, _ := w.Police.XPAndCashMultiplier()
		r.drawRunCentered(screen, fmt.Sprintf("%.1fx", mult), 520, 5, runGold)
	}
	if r.showFPS {
		r.drawRunCentered(screen, fmt.Sprintf("%.0f FPS", ebiten.ActualFPS()), 604, 23, runCream)
	}

}

func relicIconKey(rk game.RelicKind) string {
	switch rk {
	case game.RelicNoiseCancel:
		return assets.SpriteIconRelicHeadphones
	case game.RelicMonthlyPass:
		return assets.SpriteIconRelicPass
	case game.RelicArmoredGlass:
		return assets.SpriteIconRelicShield
	case game.RelicLuckySocks:
		return assets.SpriteIconRelicClover
	case game.RelicDoubleEspresso:
		return assets.SpriteIconRelicEspresso
	case game.RelicFakeVIPPass:
		return assets.SpriteIconRelicVIP
	default:
		return assets.SpriteIconRelicVIP
	}
}

func (r *Renderer) drawRelicTray(screen *ebiten.Image, w *game.World, y float32) {
	const badgeSize = float32(20)
	x := float32(8)
	hovered := -1
	hoveredX, hoveredY := float32(0), y

	for i, owned := range w.Player.Relics {
		if !owned {
			continue
		}
		if x+badgeSize > 128 {
			x = 8
			y += badgeSize + 3
		}
		box := game.Rect{X: x, Y: y, W: badgeSize, H: badgeSize}
		edge := runLine
		if box.Contains(r.mouseScreenX, r.mouseScreenY) {
			edge = runGold
			hovered, hoveredX, hoveredY = i, x, y
		}
		drawRunPanel(screen, box, runPlum, edge)
		r.DrawSpriteIcon(screen, relicIconKey(game.RelicKind(i)), x+2, y+2, 1)
		x += badgeSize + 3
	}

	if hovered >= 0 && r.toastTimer <= 0 && r.relicToastTimer <= 0 {
		spec := game.GetRelicSpec(game.RelicKind(hovered))
		width := float32(max(textPixelWidth(spec.Name, 1), textPixelWidth(spec.Desc, 1)) + 20)
		tipX := min(hoveredX, float32(game.ScreenWidth)-width-8)
		tip := game.Rect{X: tipX, Y: max(hoveredY+25, notificationTop(w, y)), W: width, H: 32}
		drawRunPanel(screen, tip, runPlum, runGold)
		r.drawTextColored(screen, spec.Name, int(tip.X+10), int(tip.Y+1), runGold)
		r.drawTextColored(screen, spec.Desc, int(tip.X+10), int(tip.Y+16), runCream)
	}
}

func (r *Renderer) drawRunNotice(screen *ebiten.Image, label string, centerX, y float32, edge color.RGBA) {
	width := float32(textPixelWidth(label, 1) + 24)
	x := float32(math.Floor(float64(centerX - width/2)))
	drawRunPanel(screen, game.Rect{X: x, Y: y, W: width, H: 18}, runPlum, runLine)
	vector.DrawFilledRect(screen, x+1, y+2, 3, 14, edge, false)
	r.drawRunCentered(screen, label, centerX+1, int(y+1), runCream)
}

func (r *Renderer) drawCenterStatusBanner(screen *ebiten.Image, w *game.World) {
	const centerX = float32(game.ScreenWidth / 2)
	if w.Boss.Active {
		r.drawBossTicket(screen, w)
		return
	}

	if w.DistrictEvent.Active != game.DistrictEventNone {
		accent := runGold
		switch w.DistrictEvent.Active {
		case game.DistrictEventFlashmob:
			accent = runPink
		case game.DistrictEventBlackout:
			accent = runTeal
		}
		title := game.DistrictEventTitle(w.DistrictEvent.Active, w.DistrictEvent.FlashmobArch)
		sub := game.DistrictEventSubtitle(w.DistrictEvent.Active, w.DistrictEvent.FlashmobArch, w.DistrictEvent.FreeSlotSpinAvailable)
		if w.IsCampus() && w.DistrictEvent.Active == game.DistrictEventZTLJam {
			title = "CAMBIO D'ORA"
			sub = "Aree bus riservate / Premi x4 e una stella"
		}
		if w.IsCampus() && w.DistrictEvent.Active == game.DistrictEventFlashmob {
			title = "FLASHMOB"
			sub = "In arrivo / " + game.CampusNames[w.DistrictEvent.FlashmobArch]
		}
		remSec := max(0, int(math.Ceil(float64(w.DistrictEvent.Timer))))
		timerLbl := fmt.Sprintf("%ds", remSec)
		frac := float32(0)
		if w.DistrictEvent.Duration > 0 {
			frac = clampF(w.DistrictEvent.Timer/w.DistrictEvent.Duration, 0, 1)
		}
		titleW := textPixelWidth(title, 1) + 14 + textPixelWidth(timerLbl, 1)
		subW := textPixelWidth(sub, 1)
		boxW := float32(max(max(titleW, subW)+24, 240))
		if boxW > game.ScreenWidth-16 {
			boxW = game.ScreenWidth - 16
		}
		box := game.Rect{
			X: float32(math.Floor(float64(centerX - boxW*0.5))),
			Y: 28,
			W: boxW,
			H: 28,
		}
		borderCol := accent
		if w.DistrictEvent.Active == game.DistrictEventFlashmob {
			borderCol = runLilac
		}
		drawRunPanel(screen, box, runPlum, borderCol)
		vector.DrawFilledRect(screen, box.X+1, box.Y+2, 3, box.H-4, accent, false)
		r.drawTextColored(screen, title, int(box.X+10), int(box.Y), accent)
		r.drawTextColored(screen, timerLbl, int(box.X+box.W)-textPixelWidth(timerLbl, 1)-8, int(box.Y), runCream)
		r.drawRunCentered(screen, sub, centerX+1, int(box.Y+10), runCream)
		drawRunMeter(screen, box.X+8, box.Y+23, box.W-16, 4, frac, accent)
		return
	}

	if w.BossRushMode && w.BossScheduleIdx < len(w.BossSchedule) {
		lbl := fmt.Sprintf("BOSS RUSH %d/6  /  TRA %.0fs", w.BossesDefeated+1, w.NextBossRushTimer)
		r.drawRunNotice(screen, lbl, centerX, 28, runGold)
		return
	}
	if w.Police.Heli.Active {
		r.drawRunNotice(screen, "5/5 WANTED  /  ELICOTTERO IN ZONA", centerX, 28, runCoral)
		return
	}
	if w.OverdriveActive {
		rem := max(0, int(math.Ceil(float64(w.NextOverdriveBossTimer))))
		label := fmt.Sprintf("OVERDRIVE ONDA %d  /  BOSS TRA %02d:%02d", w.OverdriveWave, rem/60, rem%60)
		r.drawRunNotice(screen, label, centerX, 28, runGold)
		return
	}

	if w.ExpressTime > 0 && w.ActiveStopCount() == 0 {
		r.drawRunNotice(screen, fmt.Sprintf("PASS %ds  /  Altra intesa, bus diretto", int(math.Ceil(float64(w.ExpressTime)))), centerX, 28, runTeal)
		return
	}
	if !w.FirstBoardingDone && w.ActiveStopCount() == 0 && w.RunTime < 25 {
		if w.IsCampus() {
			r.drawRunNotice(screen, r.controlHint("1-4  Scegli il ritratto  /  Clic sul bersaglio", "RB  Cambia ritratto  /  RT  Lancia"), centerX, 28, runGold)
			return
		}
		r.drawRunNotice(screen, r.controlHint("1-4  Scegli il ritratto  /  Clic o "+r.Keys[6], "RB  Cambia ritratto  /  RT  Lancia"), centerX, 28, runGold)
	}

}

func (r *Renderer) drawArcadeQuipBanner(screen *ebiten.Image, w *game.World) {
	if w.QuipTimer <= 0 || w.QuipText == "" {
		return
	}
	accent := runTeal
	switch w.QuipAccent {
	case 1:
		accent = runGold
	case 2:
		accent = runCoral
	}
	speakerTag := ""
	if w.QuipSpeaker != "" {
		speakerTag = "[" + w.QuipSpeaker + "] "
	}
	totalW := textPixelWidth(speakerTag+w.QuipText, 1)
	boxW := float32(totalW + 24)
	if boxW > game.ScreenWidth-16 {
		boxW = game.ScreenWidth - 16
	}
	box := game.Rect{
		X: float32(math.Floor(float64(game.ScreenWidth-boxW) * 0.5)),
		Y: 268,
		W: boxW,
		H: 20,
	}
	drawRunPanel(screen, box, runPlum, runLine)
	vector.DrawFilledRect(screen, box.X+1, box.Y+2, 3, box.H-4, accent, false)

	tx := int(box.X+(box.W-float32(totalW))*0.5) + 1
	ty := int(box.Y + 2)
	if speakerTag != "" {
		r.drawTextColored(screen, speakerTag, tx, ty, accent)
		tx += textPixelWidth(speakerTag, 1)
	}
	r.drawTextColored(screen, w.QuipText, tx, ty, runCream)
}

func (r *Renderer) drawBossKeyBadge(screen *ebiten.Image, w *game.World, y float32) bool {
	if w.Player.BossKeys <= 0 {
		return false
	}
	label := fmt.Sprintf("CHIAVE x%d", w.Player.BossKeys)
	if w.Player.BossKeys > 1 {
		label = fmt.Sprintf("CHIAVI x%d", w.Player.BossKeys)
	}
	width := float32(textPixelWidth(label, 1) + 32)
	box := game.Rect{X: game.ScreenWidth - width - 8, Y: y, W: width, H: 20}
	pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*6.5)))
	edge := runGold
	if pulse > 0.65 {
		edge = runTeal
	}
	drawRunPanel(screen, box, runPlum, edge)
	r.DrawSpriteIcon(screen, assets.SpriteIconBossKey, box.X+6, box.Y+2, 1)
	r.drawTextColored(screen, label, int(box.X+25), int(box.Y+2), runGold)

	if box.Contains(r.mouseScreenX, r.mouseScreenY) {
		tipText := "APRI UN BAULE NEON NELLA MAPPA!"
		tw := float32(textPixelWidth(tipText, 1) + 20)
		tip := game.Rect{X: game.ScreenWidth - tw - 8, Y: max(y+46, w.StopSafeTopY()+4), W: tw, H: 19}
		drawRunPanel(screen, tip, runPlum, runGold)
		r.drawTextColored(screen, tipText, int(tip.X+10), int(tip.Y+1), runCream)
	}
	return true
}

func (r *Renderer) drawStreakBadge(screen *ebiten.Image, w *game.World, y float32) {
	if w.StreakCount < 2 {
		return
	}
	label := fmt.Sprintf("STREAK x%d", w.StreakCount)
	accent := runTeal
	if w.StreakCount >= 5 {
		label = fmt.Sprintf("RUSH x%d", w.StreakCount)
		accent = runGold
	}
	width := float32(textPixelWidth(label, 1) + 20)
	box := game.Rect{X: game.ScreenWidth - width - 8, Y: y, W: width, H: 20}
	drawRunPanel(screen, box, runPlum, runLine)
	r.drawRunCentered(screen, label, box.X+box.W/2, int(box.Y), accent)
	drawRunMeter(screen, box.X+9, box.Y+14, box.W-18, 4, w.StreakTimer/game.StreakWindowDuration, accent)
}

func (r *Renderer) drawChallengeToast(screen *ebiten.Image, y float32) bool {
	if r.toastTimer <= 0 || r.activeChallengeToast == "" {
		return false
	}
	label := "SFIDA SBLOCCATA"
	width := max(textPixelWidth(label, 1), textPixelWidth(r.activeChallengeToast, 1))
	box := game.Rect{X: 8, Y: y, W: float32(width + 40), H: 33}
	drawRunPanel(screen, box, runPlum, runLine)
	vector.DrawFilledRect(screen, box.X+1, box.Y+1, 3, box.H-2, runGold, false)
	r.DrawSpriteIcon(screen, assets.SpriteIconStarWanted, box.X+11, box.Y+10, 1)
	r.drawTextColored(screen, label, int(box.X+30), int(y+1), runGold)
	r.drawTextColored(screen, r.activeChallengeToast, int(box.X+30), int(y+15), runCream)
	return true
}

func (r *Renderer) drawRelicToast(screen *ebiten.Image, w *game.World, y float32) {
	if r.relicToastTimer <= 0 || r.relicToastName == "" || w.PendingLevelUp || w.ShopMenu.Active || w.SlotModal.Active {
		return
	}
	label := "RELIQUIA / " + r.relicToastName
	width := max(textPixelWidth(label, 1), textPixelWidth(r.relicToastDesc, 1))
	box := game.Rect{X: 8, Y: y, W: float32(width + 42), H: 33}
	drawRunPanel(screen, box, runPlum, runLine)
	vector.DrawFilledRect(screen, box.X+1, box.Y+1, 3, box.H-2, runTeal, false)
	r.DrawSpriteIcon(screen, relicIconKey(r.relicToastKind), box.X+10, box.Y+8, 1)
	r.drawTextColored(screen, label, int(box.X+31), int(y+1), runTeal)
	r.drawTextColored(screen, r.relicToastDesc, int(box.X+31), int(y+15), runCream)
}

func (r *Renderer) drawRunButton(screen *ebiten.Image, box game.Rect, label string, accent color.RGBA, enabled, primary bool) {
	face, edge, tint := runFace, runLine, runCream
	hovered := box.Contains(r.mouseScreenX, r.mouseScreenY)
	if !enabled {
		face, tint = runPlum, runMuted
	} else if primary || hovered {
		face, edge, tint = accent, accent, runInk
	}
	drawRunPanel(screen, box, face, edge)
	x := int(box.X + (box.W-float32(textPixelWidth(label, 1)))/2)
	y := int(box.Y + (box.H-16)/2)
	if tint == runInk {
		vector.DrawFilledRect(screen, box.X+1, box.Y+box.H-3, box.W-2, 2, Premul(28, 19, 34, 48), false)
		if hovered {
			vector.DrawFilledRect(screen, box.X+1, box.Y+1, box.W-2, 1, PremulColor(runCream, 140), false)
		}
		r.drawScaledText(screen, label, x, y, 1, tint, color.Transparent)
		return
	}
	r.drawTextColored(screen, label, x, y, tint)
}

func (r *Renderer) drawCriticalOffscreenArrows(screen *ebiten.Image, w *game.World) {
	safeTop := w.StopSafeTopY() + 4
	markers := edgeMarkers{areas: r.actionAreas(w)}
	if w.Boss.Active {
		r.drawOffscreenEdgeArrow(screen, &markers, w.Boss.X, w.Boss.Y, safeTop, "BOSS", runCoral)
	}
	if w.Player.BossKeys > 0 && len(w.Chests) > 0 && w.FocusedStop() == nil {
		bestIdx := -1
		bestD2 := float32(1e12)
		for i := range w.Chests {
			if w.Chests[i].Opened {
				continue
			}
			cx, cy := w.Chests[i].X, w.Chests[i].Y
			d2 := (cx-w.Player.X)*(cx-w.Player.X) + (cy-w.Player.Y)*(cy-w.Player.Y)
			if d2 < bestD2 {
				bestD2 = d2
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			ch := &w.Chests[bestIdx]
			r.drawOffscreenEdgeArrow(screen, &markers, ch.X, ch.Y, safeTop, "BAULE", runGold)
		}
	}
	if w.Player.HP <= 2 && len(w.HealPickups) > 0 {
		bestIdx := -1
		bestD2 := float32(1e12)
		for i := range w.HealPickups {
			hx, hy := float32(w.HealPickups[i].X), float32(w.HealPickups[i].Y)
			d2 := (hx-w.Player.X)*(hx-w.Player.X) + (hy-w.Player.Y)*(hy-w.Player.Y)
			if d2 < bestD2 {
				bestD2 = d2
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			hp := &w.HealPickups[bestIdx]
			r.drawOffscreenEdgeArrow(screen, &markers, float32(hp.X), float32(hp.Y), safeTop, "CURA", runTeal)
		}
	}
}

func (r *Renderer) drawOffscreenEdgeArrow(screen *ebiten.Image, markers *edgeMarkers, wx, wy, safeTop float32, label string, accent color.RGBA) {
	if wx >= r.lastCamX+12 && wx <= r.lastCamX+game.ScreenWidth-12 &&
		wy >= r.lastCamY+26 && wy <= r.lastCamY+game.ScreenHeight-48 {
		return
	}

	sx := wx - r.lastCamX
	sy := wy - r.lastCamY
	cx := float32(game.ScreenWidth * 0.5)
	cy := float32(game.ScreenHeight * 0.5)
	dx := sx - cx
	dy := sy - cy
	if dx == 0 && dy == 0 {
		return
	}

	const marginX = float32(18)
	minY := safeTop + 11
	const maxY = float32(game.ScreenHeight - 65)

	tX := float32(1e9)
	if dx > 0 {
		tX = (game.ScreenWidth - marginX - cx) / dx
	} else if dx < 0 {
		tX = (marginX - cx) / dx
	}
	tY := float32(1e9)
	if dy > 0 {
		tY = (maxY - cy) / dy
	} else if dy < 0 {
		tY = (minY - cy) / dy
	}
	t := tX
	if tY < t {
		t = tY
	}
	if t > 1 {
		t = 1
	}

	mx := clampF(cx+dx*t, marginX, game.ScreenWidth-marginX)
	my := clampF(cy+dy*t, minY, maxY)
	var ok bool
	mx, my, ok = markers.place(mx, my, minY, maxY)
	if !ok {
		return
	}
	ang := math.Atan2(float64(dy), float64(dx))

	pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*10.0)))
	scale := float32(1.0 + 0.16*pulse)

	tipX := mx + float32(math.Cos(ang))*9*scale
	tipY := my + float32(math.Sin(ang))*9*scale
	leftX := mx + float32(math.Cos(ang+2.45))*7*scale
	leftY := my + float32(math.Sin(ang+2.45))*7*scale
	rightX := mx + float32(math.Cos(ang-2.45))*7*scale
	rightY := my + float32(math.Sin(ang-2.45))*7*scale

	r.drawFilledTriangle(screen, tipX, tipY, leftX, leftY, rightX, rightY, accent)
	vector.StrokeLine(screen, leftX, leftY, tipX, tipY, 1.4, runInk, true)
	vector.StrokeLine(screen, rightX, rightY, tipX, tipY, 1.4, runInk, true)
	vector.StrokeLine(screen, leftX, leftY, rightX, rightY, 1.4, runInk, true)

	bw := float32(textPixelWidth(label, 1.0) + 10)
	px := clampF(mx-float32(math.Cos(ang))*16-bw*0.5, 4, game.ScreenWidth-bw-4)
	py := clampF(my-float32(math.Sin(ang))*14-7, safeTop, game.ScreenHeight-68)
	box := game.Rect{X: float32(math.Round(float64(px))), Y: float32(math.Round(float64(py))), W: bw, H: 14}
	drawRunPanel(screen, box, runPlum, accent)
	r.drawTextColored(screen, label, int(box.X+5), int(box.Y-1), runCream)
}

func (r *Renderer) drawFilledTriangle(screen *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, clr color.RGBA) {
	if r.whitePixel == nil {
		return
	}
	rf := float32(clr.R) / 255.0
	gf := float32(clr.G) / 255.0
	bf := float32(clr.B) / 255.0
	af := float32(clr.A) / 255.0
	verts := [3]ebiten.Vertex{
		{DstX: x1, DstY: y1, SrcX: 0, SrcY: 0, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
		{DstX: x2, DstY: y2, SrcX: 0, SrcY: 0, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
		{DstX: x3, DstY: y3, SrcX: 0, SrcY: 0, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
	}
	screen.DrawTriangles(verts[:], []uint16{0, 1, 2}, r.whitePixel, nil)
}

func (r *Renderer) drawOffscreenIndicators(screen *ebiten.Image, w *game.World, camX, camY float32) {
	if st := w.FocusedStop(); st != nil {
		if !st.PlayerInside {
			r.drawEdgeMarker(screen, st.X, st.Y, camX, camY, "FERMATA", archetypeColor(st.Arch))
		}
		return
	}
	// Nearest VendingShop offscreen marker when player has cash >= Espresso cost
	if w.Player.Cash >= game.EspressoHealCost && len(w.Shops) > 0 {
		bestIdx := -1
		bestD2 := float32(1e12)
		for i, sh := range w.Shops {
			d2 := (sh.X-w.Player.X)*(sh.X-w.Player.X) + (sh.Y-w.Player.Y)*(sh.Y-w.Player.Y)
			if d2 < bestD2 {
				bestD2 = d2
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			r.drawEdgeMarker(screen, w.Shops[bestIdx].X, w.Shops[bestIdx].Y, camX, camY, "$ SHOP", colGyaru)
		}
	}
	// Nearest SlotMachine offscreen marker when player has cash >= spin cost
	if len(w.SlotMachines) > 0 && w.Player.Cash >= w.SlotMachines[0].SpinCost {
		bestIdx := -1
		bestD2 := float32(1e12)
		for i, sm := range w.SlotMachines {
			d2 := (sm.X-w.Player.X)*(sm.X-w.Player.X) + (sm.Y-w.Player.Y)*(sm.Y-w.Player.Y)
			if d2 < bestD2 {
				bestD2 = d2
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			r.drawEdgeMarker(screen, w.SlotMachines[bestIdx].X, w.SlotMachines[bestIdx].Y, camX, camY, "777", colGold)
		}
	}
}

func (r *Renderer) drawEdgeMarker(screen *ebiten.Image, wx, wy, camX, camY float32, label string, col color.RGBA) {
	sx := wx - camX
	sy := wy - camY
	if sx >= 8 && sx <= game.ScreenWidth-8 && sy >= 28 && sy <= game.ScreenHeight-48 {
		return
	}

	cx := float32(game.ScreenWidth * 0.5)
	cy := float32(game.ScreenHeight * 0.5)
	dx := sx - cx
	dy := sy - cy
	if dx == 0 && dy == 0 {
		return
	}

	const marginX = float32(28)
	const minY = float32(40)
	const maxY = float32(game.ScreenHeight - 60)

	// Clamp ray onto screen safe border box
	tX := float32(1e9)
	if dx > 0 {
		tX = (game.ScreenWidth - marginX - cx) / dx
	} else if dx < 0 {
		tX = (marginX - cx) / dx
	}
	tY := float32(1e9)
	if dy > 0 {
		tY = (maxY - cy) / dy
	} else if dy < 0 {
		tY = (minY - cy) / dy
	}
	t := tX
	if tY < t {
		t = tY
	}
	if t > 1 {
		t = 1
	}

	mx := cx + dx*t
	my := cy + dy*t
	ang := math.Atan2(float64(dy), float64(dx))

	tipX := mx + float32(math.Cos(ang))*9
	tipY := my + float32(math.Sin(ang))*9
	leftX := mx + float32(math.Cos(ang+2.4))*6
	leftY := my + float32(math.Sin(ang+2.4))*6
	rightX := mx + float32(math.Cos(ang-2.4))*6
	rightY := my + float32(math.Sin(ang-2.4))*6

	vector.StrokeLine(screen, leftX, leftY, tipX, tipY, 2.2, col, true)
	vector.StrokeLine(screen, rightX, rightY, tipX, tipY, 2.2, col, true)

	bw := float32(textPixelWidth(label, 1.0) + 8)
	bx := clampF(mx-bw*0.5, 4, game.ScreenWidth-bw-4)
	by := clampF(my-7, 30, game.ScreenHeight-64)
	drawPillBadge(screen, bx, by, bw, 13, colHudBg, col)
	r.drawTextColored(screen, label, int(bx+4), int(by-1), col)
}

// The space beside the route selector stays clear of the active play area.
func (r *Renderer) drawJourney(d *ebiten.Image, w *game.World, dock game.Rect) {
	y := dock.Y
	for _, x := range [...]float32{4, 550} {
		drawRunPanel(d, game.Rect{X: x, Y: y, W: 86, H: dock.H}, runPlum, runLine)
	}
	r.drawRunCentered(d, "PUNTI", 47, int(y+2), runGold)
	score := fmt.Sprint(w.Score)
	if textPixelWidth(score, 2) <= 78 {
		r.drawScaledText(d, score, 47-textPixelWidth(score, 2)/2, int(y+14), 2, runCream, runInk)
	} else {
		r.drawRunCentered(d, score, 47, int(y+20), runCream)
	}
	total := len(w.BossSchedule)
	label := fmt.Sprintf("BOSS  %d/%d", w.BossesDefeated, total)
	remaining := "IN CORSO"
	if w.OverdriveActive {
		label = "ONDA"
		remaining = fmt.Sprint(w.OverdriveWave)
	} else if !w.Boss.Active {
		if w.BossRushMode {
			remaining = fmt.Sprintf("tra %ds", max(0, int(math.Ceil(float64(w.NextBossRushTimer)))))
		} else if w.BossScheduleIdx < len(w.BossScheduleTimes) {
			sec := max(0, int(math.Ceil(float64(w.BossScheduleTimes[w.BossScheduleIdx]-w.RunTime))))
			remaining = fmt.Sprintf("tra %02d:%02d", sec/60, sec%60)
		} else {
			remaining = "FATTO!"
		}
	}
	r.drawRunCentered(d, label, 593, int(y+2), runCoral)
	if total > 0 && !w.OverdriveActive {
		for i := 0; i < total; i++ {
			c := runLine
			if i < w.BossesDefeated {
				c = runTeal
			} else if i == w.BossesDefeated && w.Boss.Active {
				c = runCoral
			}
			vector.DrawFilledRect(d, 557+float32(i*72/total), y+19, float32(72/total-2), 3, c, false)
		}
	}
	r.drawRunCentered(d, remaining, 593, int(y+24), runCream)
}

func (r *Renderer) drawBottomHotbarDock(screen *ebiten.Image, w *game.World) {
	first := HotbarSlotRect(0)
	last := HotbarSlotRect(int(game.ArchCount) - 1)
	dock := game.Rect{X: 94, Y: first.Y - 4, W: 452, H: first.H + 8}
	drawRunPanel(screen, dock, runPlum, runPink)
	vector.DrawFilledRect(screen, dock.X+7, dock.Y+dock.H-2, dock.W-14, 1, runInk, false)

	if !w.TutorialMode {
		r.drawJourney(screen, w, dock)
	}
	if r.PadActive {
		r.drawTextColored(screen, "RB", int(first.X-24), int(first.Y+11), runCream)
	} else {
		r.DrawSpriteIcon(screen, assets.SpriteIconMouseWheel, first.X-26, first.Y+2, 1)
		r.drawTextColored(screen, "1-4", int(first.X-27), int(first.Y+19), runMuted)
	}

	for i, tint := range campusInk {
		box := HotbarSlotRect(i)
		x, y := box.X, box.Y
		selected := w.Player.SelectedStopArch == game.Archetype(i)
		face := color.RGBA{tint.R / 3, tint.G / 4, tint.B / 3, 255}
		edge := tint
		if selected {
			edge = runCream
			face = color.RGBA{tint.R / 2, tint.G / 2, tint.B / 2, 255}
		}
		if box.Contains(r.mouseScreenX, r.mouseScreenY) {
			edge = runCream
		}
		drawRunPanel(screen, box, face, edge)
		r.DrawStopFace(screen, w.IsCampus(), i, x+36, y+12, 1)
		r.drawRunCentered(screen, StopLabel(w.IsCampus(), i), x+36, int(y+21), runCream)
		r.drawTextColored(screen, fmt.Sprint(i+1), int(x+6), int(y+2), runCream)
		if selected {
			for j := float32(0); j < 4; j++ {
				vector.DrawFilledRect(screen, x+31+j, y-4+j, 10-j*2, 1, runGold, false)
			}
			vector.DrawFilledRect(screen, x+15, y+36, 42, 2, runGold, false)
		}
	}

	active, capacity := w.ActiveStopCount(), w.Player.EffectiveMaxStops()
	canThrow := w.Player.CanThrowStop(active)
	statusX := last.X + last.W + 10
	label, accent := "LANCIA", runTeal
	cooldown := w.Player.EffectiveStopCooldown()
	ready := float32(1)
	if cooldown > 0 && w.Player.StopCooldownTimer > 0 {
		ready -= clampF(w.Player.StopCooldownTimer/cooldown, 0, 1)
	}
	if active >= capacity {
		label, accent = "IN USO", runGold
	} else if !canThrow {
		label, accent = fmt.Sprintf("%.1f s", w.Player.StopCooldownTimer), runGold
	} else if capacity >= 2 {
		charges := w.Player.StopCharges
		if charges <= 0 && w.Player.StopCooldownTimer <= 0 {
			charges = 1
		}
		label = fmt.Sprintf("CARICHE %d/%d", charges, capacity)
	}

	if r.PadActive {
		r.drawTextColored(screen, "RT", int(statusX), int(first.Y), runCream)
	} else {
		r.DrawSpriteIcon(screen, assets.SpriteIconMouseLMB, statusX, first.Y+1, 1)
	}
	r.drawTextColored(screen, label, int(statusX+18), int(first.Y), accent)
	usage := fmt.Sprintf("%d/%d", active, capacity)
	r.drawTextColored(screen, usage, int(statusX+2), int(first.Y+19), runCream)
	meterX := statusX + float32(textPixelWidth(usage, 1)) + 9
	drawRunMeter(screen, meterX, first.Y+24, dock.X+dock.W-meterX-12, 7, ready, accent)

	if w.Player.GroundedTimer > 0 {
		label := fmt.Sprintf("PUNIZIONE  /  %.0fs", w.Player.GroundedTimer)
		r.drawRunNotice(screen, label, game.ScreenWidth/2, first.Y-24, runCoral)
	} else if capacity >= 2 && canThrow && active > 0 {
		r.drawRunNotice(screen, r.controlHint("Seconda fermata pronta  /  "+r.Keys[6]+" o clic", "Seconda fermata pronta  /  RT"), game.ScreenWidth/2, first.Y-24, runTeal)
	}
}

func upgradeTheme(kind game.UpgradeKind) (iconKey string, accent color.RGBA) {
	switch kind {
	case game.UpgradeCooldown:
		return assets.SpriteIconUpgCooldown, runTeal
	case game.UpgradeMultiHook:
		return assets.SpriteIconUpgMultiHook, runPink
	case game.UpgradeMaxStops:
		return assets.SpriteIconUpgMaxStops, runGold
	case game.UpgradeRange:
		return assets.SpriteIconUpgRange, runSky
	case game.UpgradeChronos:
		return assets.SpriteIconUpgChronos, runLilac
	case game.UpgradeVitality:
		return assets.SpriteIconUpgVitality, runCoral
	case game.UpgradeDashKatana:
		return assets.SpriteIconUpgDash, runTeal
	case game.UpgradeGlassFortress:
		return assets.SpriteIconUpgShield, runSky
	case game.UpgradeMinigameTurbo:
		return assets.SpriteIconUpgRhythm, runPink
	case game.UpgradeBasslineShock:
		return assets.SpriteIconUpgBass, runLilac
	case game.UpgradePerfectNova:
		return assets.SpriteIconUpgPerfect, runGold
	case game.UpgradeRizzMagnet:
		return assets.SpriteIconUpgMagnet, runGold
	default:
		return assets.SpriteIconUpgCooldown, runTeal
	}
}

func drawRunScrim(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, Premul(23, 15, 30, 194), false)
}

func (r *Renderer) drawLevelUpModal(screen *ebiten.Image, w *game.World) {
	drawRunScrim(screen)
	marquee := game.Rect{X: 44, Y: 33, W: 550, H: 40}
	drawRunPanel(screen, marquee, runPlum, runLine)
	vector.DrawFilledRect(screen, marquee.X+1, marquee.Y+1, 4, marquee.H-2, runTeal, false)
	r.drawScaledText(screen, "SCEGLI UN UPGRADE", 60, 37, 2, runCream, runInk)

	level := fmt.Sprintf("LIVELLO %02d", w.Player.Level)
	r.drawTextColored(screen, level, 579-textPixelWidth(level, 1), 45, runTeal)
	r.drawRunCentered(screen, r.controlHint("CLICK SX O TASTI 1-3", "CROCE + A  /  SCEGLI"), game.ScreenWidth/2, 75, runCream)

	for i, card := range w.UpgradeChoices {
		ticket := LevelUpCardRect(i)
		hovered := ticket.Contains(r.mouseScreenX, r.mouseScreenY)
		icon, accent := upgradeTheme(card.Kind)
		face, edge := runPlum, runLine
		if hovered {
			face, edge = runFace, accent
		}
		drawRunPanel(screen, ticket, face, edge)
		x, y := ticket.X, ticket.Y
		center := x + ticket.W/2
		vector.DrawFilledRect(screen, x+1, y+1, ticket.W-2, 3, accent, false)

		art := game.Rect{X: x + 12, Y: y + 13, W: ticket.W - 24, H: 61}
		drawRunPanel(screen, art, runInk, runLine)
		rail := PremulColor(accent, 96)
		vector.DrawFilledRect(screen, art.X+11, art.Y+40, art.W-22, 1, rail, false)
		for _, sx := range [...]float32{art.X + 20, art.X + 40, art.X + art.W - 44, art.X + art.W - 24} {
			vector.DrawFilledRect(screen, sx, art.Y+38, 5, 5, rail, false)
			vector.DrawFilledRect(screen, sx+1, art.Y+39, 3, 3, runInk, false)
		}
		drawRunPanel(screen, game.Rect{X: center - 24, Y: art.Y + 6, W: 48, H: 48}, runFace, accent)
		r.DrawSpriteIcon(screen, icon, center-20, art.Y+10, 2)

		rank := w.Player.UpgradeRanks[card.Kind]
		var badgeLabel string
		badgeTint := accent
		if rank == 0 {
			badgeLabel = "NUOVO!"
			badgeTint = runGold
		} else if card.MaxRank > 0 {
			badgeLabel = fmt.Sprintf("LV %d/%d", rank+1, card.MaxRank)
		} else {
			badgeLabel = fmt.Sprintf("LV %d", rank+1)
		}
		bw := float32(textPixelWidth(badgeLabel, 1) + 8)
		badgeBox := game.Rect{X: art.X + art.W - bw - 3, Y: art.Y + 4, W: bw, H: 14}
		drawRunPanel(screen, badgeBox, runPlum, badgeTint)
		r.drawRunCentered(screen, badgeLabel, badgeBox.X+badgeBox.W*0.5, int(badgeBox.Y-1), badgeTint)

		r.drawRunCentered(screen, card.Title, center, int(y+76), accent)
		drawRunWrappedText(r, screen, card.Desc, center, int(y+94), 25, runCream)
		for dash := x + 9; dash < x+ticket.W-9; dash += 6 {
			vector.DrawFilledRect(screen, dash, y+167, 3, 1, runLine, false)
		}
		action := game.Rect{X: x + 12, Y: y + 174, W: ticket.W - 24, H: 22}
		r.drawRunButton(screen, action, fmt.Sprintf("[%d] SCEGLI", i+1), accent, true, hovered)
	}
}

func (r *Renderer) drawRunCounter(screen *ebiten.Image, box game.Rect, sprite, label string, tint color.RGBA) {
	drawRunPanel(screen, box, runInk, runLine)
	r.DrawSpriteIcon(screen, sprite, box.X+5, box.Y+(box.H-12)/2, 1)
	r.drawTextColored(screen, label, int(box.X+20), int(box.Y+(box.H-16)/2), tint)
}

func (r *Renderer) drawShopModal(screen *ebiten.Image, w *game.World) {
	drawRunScrim(screen)
	box := game.Rect{X: 124, Y: 38, W: 392, H: 270}
	drawRunPanel(screen, box, runPlum, runTeal)
	vector.DrawFilledRect(screen, box.X+1, box.Y+1, box.W-2, 2, runTeal, false)

	r.drawTextColored(screen, "DISTRIBUTORE", 144, 45, runCream)
	r.drawScaledText(screen, "NEON", 224, 39, 2, runTeal, runInk)
	if w.DistrictEvent.Active == game.DistrictEventHappyHour {
		const chipLabel = "HAPPY HOUR -35%"
		chipW := float32(textPixelWidth(chipLabel, 1) + 14)
		chip := game.Rect{X: 144, Y: 26, W: chipW, H: 14}
		drawRunPanel(screen, chip, runGold, runInk)
		r.drawScaledText(screen, chipLabel, int(chip.X+7), int(chip.Y-1), 1, runInk, color.Transparent)
	}
	r.drawRunCounter(screen, game.Rect{X: 282, Y: 44, W: 64, H: 18}, assets.SpriteIconHeartFull, fmt.Sprintf("%d/%d", w.Player.HP, w.Player.MaxHP), runCream)
	r.drawRunCounter(screen, game.Rect{X: 352, Y: 44, W: 98, H: 18}, assets.SpriteIconCoin, fmt.Sprintf("$%d", w.Player.Cash), runGold)
	r.drawRunCounter(screen, game.Rect{X: 456, Y: 44, W: 40, H: 18}, assets.SpriteIconStarWanted, fmt.Sprint(w.Police.Stars), runCoral)

	message := game.Rect{X: 144, Y: 69, W: 352, H: 29}
	drawRunPanel(screen, message, runInk, runLine)
	msg := w.ShopMenu.Message
	if textPixelWidth(msg, 1) <= 332 {
		r.drawRunCentered(screen, msg, 320, 76, runCream)
	} else if title, desc, ok := strings.Cut(msg, ": "); ok && textPixelWidth(desc, 1) <= 332 {
		r.drawRunCentered(screen, title, 320, 69, runTeal)
		r.drawRunCentered(screen, desc, 320, 82, runCream)
	} else {
		drawRunWrappedText(r, screen, msg, 320, 69, 55, runCream)
	}

	var shop *game.VendingShop
	if w.ShopMenu.ShopIndex >= 0 && w.ShopMenu.ShopIndex < len(w.Shops) {
		shop = &w.Shops[w.ShopMenu.ShopIndex]
	}

	healEffect := "+2 HP e +65 Chronos"
	healReady := w.TutorialMode || w.Player.HP < w.Player.MaxHP
	if !healReady {
		healEffect = "SALUTE MAX"
	} else if shop != nil && shop.HealCooldown > 0 {
		healReady = false
		healEffect = fmt.Sprintf("ATTENDI %.0fs", math.Ceil(float64(shop.HealCooldown)))
	}

	relicEffect := fmt.Sprintf("%d/%d raccolte", w.Player.RelicCountOwned(), game.RelicCount)
	relicReady := w.Player.RelicCountOwned() < int(game.RelicCount)
	if !relicReady {
		relicEffect = "ESAURITO (6/6)"
	}

	upgradeEffect := "Scegli fra 3 carte"
	upgradeReady := true
	if shop != nil && shop.UpgradeCooldown > 0 {
		upgradeReady = false
		upgradeEffect = fmt.Sprintf("ATTENDI %.0fs", math.Ceil(float64(shop.UpgradeCooldown)))
	}

	stock := [...]struct {
		sprite, label, effect string
		price                 int
		accent                color.RGBA
		extraReady            bool
	}{
		{assets.SpriteIconShopEspresso, "Caffè Espresso", healEffect, w.CurrentHealCost(), runCoral, healReady},
		{assets.SpriteIconShopBribe, "Tangente Polizia", "-2 stelle Wanted", w.CurrentBribeCost(), runGold, w.Police.Stars > 0},
		{assets.SpriteIconShopRelic, "Reliquia Casuale", relicEffect, w.CurrentRelicCost(), runTeal, relicReady},
		{assets.SpriteIconShopCrate, "Cassa Upgrade", upgradeEffect, w.CurrentUpgradeCost(), runTeal, upgradeReady},
	}
	for i, item := range stock {
		row := ShopChoiceRect(i)
		x, y := row.X, row.Y
		hasCash := w.Player.Cash >= item.price
		available := hasCash && item.extraReady
		hovered := row.Contains(r.mouseScreenX, r.mouseScreenY)
		face, edge, title := runPlum, runLine, runMuted
		if available {
			face, title = runFace, runCream
		}
		if available && hovered {
			edge = item.accent
		}
		drawRunPanel(screen, row, face, edge)
		vector.DrawFilledRect(screen, x+4, y+4, 14, 22, runInk, false)
		r.drawTextColored(screen, fmt.Sprint(i+1), int(x+8), int(y+7), item.accent)
		if available {
			r.DrawSpriteIcon(screen, item.sprite, x+25, y+7, 1)
		} else {
			r.drawSpriteIconTinted(screen, item.sprite, x+25, y+7, 1, Premul(228, 210, 228, 153))
		}
		r.drawTextColored(screen, item.label, int(x+48), int(y+7), title)
		r.drawTextColored(screen, item.effect, int(x+162), int(y+7), runMuted)

		priceBox := game.Rect{X: x + row.W - 58, Y: y + 5, W: 52, H: 20}
		priceAccent := runMuted
		if available {
			priceAccent = runTeal
		} else if !hasCash {
			priceAccent = runCoral
		}
		drawRunPanel(screen, priceBox, runInk, runLine)
		r.drawRunCentered(screen, fmt.Sprintf("$%d", item.price), priceBox.X+priceBox.W/2, int(y+7), priceAccent)
	}

	r.drawRunCentered(screen, r.controlHint("CLICK SX O TASTI 1-4 PER ACQUISTARE", "CROCE + A  /  ACQUISTA     B  /  ESCI"), 320, 252, runMuted)
	r.drawRunButton(screen, ShopCloseRect(), r.controlHint("[ESC] CHIUDI", "[B] CHIUDI"), runCoral, true, false)
}

func slotSymbolMeta(sym int) (iconKey string, label string, clr color.RGBA) {
	switch sym % game.SymCount {
	case game.SymCherry:
		return assets.SpriteIconSlotCherry, "CILIEGIA", runPink
	case game.SymCash:
		return assets.SpriteIconSlotCash, "CASH", runTeal
	case game.SymXP:
		return assets.SpriteIconSlotXP, "XP+", runSky
	case game.SymHeart:
		return assets.SpriteIconSlotHeart, "CUORE", runPink
	case game.SymGoldBus:
		return assets.SpriteIconSlot777, "777", runGold
	case game.SymSiren:
		return assets.SpriteIconSlotSiren, "SIRENA", runCoral
	default:
		return assets.SpriteIconSlot777, "777", runGold
	}
}

func (r *Renderer) drawSlotModal(screen *ebiten.Image, w *game.World) {
	const cabinetTitle = "RIZZ-SLOTS 777"
	drawRunScrim(screen)
	cabinet := game.Rect{X: 132, Y: 31, W: 376, H: 270}
	drawRunPanel(screen, cabinet, runPlum, runGold)
	vector.DrawFilledRect(screen, cabinet.X+1, cabinet.Y+1, cabinet.W-2, 2, runGold, false)
	r.drawScaledText(screen, cabinetTitle, 151, 34, 2, runCream, runInk)
	r.drawRunCounter(screen, game.Rect{X: 394, Y: 40, W: 95, H: 19}, assets.SpriteIconCoin, fmt.Sprintf("$%d", w.Player.Cash), runGold)

	lockTimes := [...]float32{0.40, 0.75, 1.10}
	for i, symbol := range w.SlotModal.Reels {
		icon, label, tint := slotSymbolMeta(symbol)
		reel := game.Rect{X: 153 + float32(i)*114, Y: 66, W: 106, H: 76}
		rolling := w.SlotModal.Spinning && w.SlotModal.SpinTimer < lockTimes[i]
		edge := runLine
		if rolling || w.SlotModal.ResultKind == 2 {
			edge = runGold
		}
		drawRunPanel(screen, reel, runInk, edge)

		// The light insert sits inside a recessed cabinet opening.
		vector.DrawFilledRect(screen, reel.X+4, reel.Y+4, reel.W-8, 46, runFace, false)
		vector.DrawFilledRect(screen, reel.X+4, reel.Y+4, reel.W-8, 1, runLine, false)
		vector.DrawFilledRect(screen, reel.X+4, reel.Y+49, reel.W-8, 1, tint, false)

		jitter := float32(0)
		if rolling {
			jitter = float32(math.Round(math.Sin(float64(r.tick*40+float32(i)*2.1)) * 2))
		}
		r.DrawSpriteIcon(screen, icon, reel.X+(reel.W-40)/2, reel.Y+7+jitter, 2)
		r.drawRunCentered(screen, label, reel.X+reel.W/2, int(reel.Y+54), runCream)
	}

	payouts := [...]struct {
		symbol int
		text   string
	}{
		{game.SymGoldBus, "$250 + XP"},
		{game.SymCash, "$140"},
		{game.SymHeart, "+3 HP"},
		{game.SymCherry, "$90"},
		{game.SymXP, "+110 XP"},
		{game.SymSiren, "$110 +1*"},
	}
	legend := game.Rect{X: 151, Y: 148, W: 338, H: 43}
	drawRunPanel(screen, legend, runInk, runLine)
	vector.DrawFilledRect(screen, legend.X+36, legend.Y+6, 1, legend.H-12, runLine, false)
	r.drawTextColored(screen, "TRIS", int(legend.X+6), int(legend.Y+14), runGold)
	for i, payout := range payouts {
		x, y := legend.X+43+float32(i%3)*97, legend.Y+2+float32(i/3)*19
		icon, _, _ := slotSymbolMeta(payout.symbol)
		r.DrawSpriteIcon(screen, icon, x, y, 1)
		r.drawTextColored(screen, payout.text, int(x+23), int(y+2), runMuted)
	}

	accent := runTeal
	switch w.SlotModal.ResultKind {
	case 2:
		accent = runGold
	case 3:
		accent = runCoral
	}
	result := game.Rect{X: 151, Y: 197, W: 338, H: 50}
	drawRunPanel(screen, result, runFace, runLine)
	vector.DrawFilledRect(screen, result.X+1, result.Y+1, 3, result.H-2, accent, false)
	title, description := w.SlotModal.ResultTitle, w.SlotModal.ResultDesc
	if title == cabinetTitle {
		title, description = "COMBINA I SIMBOLI", "VINCI CON UNA COPPIA O UN TRIS"
	}
	r.drawRunCentered(screen, title, result.X+result.W/2, int(result.Y+5), accent)
	drawRunWrappedText(r, screen, description, result.X+result.W/2, int(result.Y+21), 51, runCream)

	cost := w.CurrentSlotCost()
	spinning := w.SlotModal.Spinning
	label := fmt.Sprintf("[%s] GIRA  $%d", r.controlHint("SPAZIO", "A"), cost)
	canSpin := !spinning && w.Player.Cash >= cost
	if cost == 0 {
		label = r.controlHint("[SPAZIO] GIRA GRATIS!", "[A] GIRA GRATIS!")
		canSpin = !spinning
	}
	if spinning {
		label = "GIRANDO..."
	}
	r.drawRunButton(screen, SlotSpinRect(), label, runGold, canSpin, true)
	r.drawRunButton(screen, SlotCloseRect(), r.controlHint("[ESC] ESCI", "[B] ESCI"), runCoral, !spinning, false)
}

func drawRunWrappedText(r *Renderer, screen *ebiten.Image, text string, centerX float32, y, columns int, tint color.Color) {
	line := ""
	limit := columns * textPixelWidth(" ", 1)
	for _, word := range strings.Fields(text) {
		if line == "" {
			line = word
			continue
		}
		next := line + " " + word
		if textPixelWidth(next, 1) > limit {
			r.drawRunCentered(screen, line, centerX, y, tint)
			y += 13
			line = word
		} else {
			line = next
		}
	}
	if line != "" {
		r.drawRunCentered(screen, line, centerX, y, tint)
	}
}

func (r *Renderer) controlHint(normal, pad string) string {
	if r.PadActive {
		return pad
	}
	return normal
}

func (r *Renderer) MovementKeys() string {
	label := ""
	for _, k := range r.Keys[:4] {
		if len(k) > 1 {
			return "TASTI"
		}
		label += k
	}
	return label
}
