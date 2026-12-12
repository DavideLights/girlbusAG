package render

import (
	"fmt"

	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"girlbusAG/assets"
	"girlbusAG/internal/game"
)

var (
	colOutline         = color.RGBA{28, 17, 36, 255}
	colEmo             = color.RGBA{157, 101, 194, 255}
	colStudent         = color.RGBA{75, 156, 226, 255}
	colKawaii          = color.RGBA{255, 42, 133, 255}
	colGyaru           = color.RGBA{0, 245, 212, 255}
	colGold            = color.RGBA{255, 230, 0, 255}
	colRedAlert        = color.RGBA{255, 45, 75, 255}
	colGreenNeon       = color.RGBA{46, 235, 130, 255}
	colHudBg           = color.RGBA{16, 10, 28, 224}
	colHoloBg          = color.RGBA{16, 10, 28, 200}
	colHoloTranslucent = Premul(16, 10, 32, 165)
)

type drawKind uint8

const (
	drawProp drawKind = iota
	drawHealPickup
	drawShop
	drawSlot
	drawChest
	drawStop
	drawGirl
	drawOfficer
	drawCruiser
	drawBoss
	drawPlayer
)

type renderItem struct {
	sortY float32
	kind  drawKind
	idx   int
}

// Renderer draws the stratified Pop-Urban district, Y-sorted entities, Golden-Hour shadows,
// dynamic additive lighting, ambient particles, contextual aim reticle, and intuitive Arcade HUD.
type Renderer struct {
	hall, grime                *ebiten.Image
	dirtPixels                 []byte
	stallSprites               [4]*ebiten.Image
	trees                      [2]*ebiten.Image
	paving                     *ebiten.Image
	Keys                       [10]string
	Calm, HitMarker, PadActive bool
	sprites                    *assets.SpriteBank
	aimX                       float32
	aimY                       float32
	mouseScreenX               float32
	mouseScreenY               float32
	mouseHoverDir              int
	tick                       float32
	textCache                  map[string]*ebiten.Image
	lightTex                   *ebiten.Image
	whitePixel                 *ebiten.Image
	particles                  [numAmbientParticles]ambientParticle
	fxParticles                [maxFXParticles]fxParticle
	fxParticleCount            int
	fxFlashes                  [maxFXFlashes]fxLightFlash
	fxFlashCount               int
	fxRain                     [numNeonRain]fxRainDrop
	fxRainInit                 bool
	rainIntensity              float32
	damageFlashTimer           float32
	footstepTimer              float32
	busEmitTimer               float32
	bossEmberTimer             float32
	fxRandState                uint32
	lightOp                    ebiten.DrawImageOptions
	fxOp                       ebiten.DrawImageOptions
	drawables                  []renderItem
	playerSkin                 int
	busSkin                    int
	aboveStopID                int
	sidePanel, panelLeft       bool
	screenShakeEnabled         bool
	showFPS                    bool
	playingActive              bool
	lastCamX, lastCamY         float32
	activeChallengeToast       string
	toastTimer                 float32
	relicToastKind             game.RelicKind
	relicToastName             string
	relicToastDesc             string
	relicToastTimer            float32
}

// NewRenderer constructs a Renderer backed by the embedded SpriteBank.
func NewRenderer(sprites *assets.SpriteBank) *Renderer {
	wp := ebiten.NewImage(1, 1)
	wp.Fill(color.White)
	r := &Renderer{
		sprites:            sprites,
		mouseHoverDir:      game.ActionNone,
		textCache:          make(map[string]*ebiten.Image, 160),
		lightTex:           buildRadialLightTexture(),
		whitePixel:         wp,
		drawables:          make([]renderItem, 0, 160),
		screenShakeEnabled: true,
		playingActive:      true,
	}
	r.initAmbientParticles()
	return r
}

// SetPlayingActive controls whether live-combat reticle, diegetic minigames, and edge indicators render.
func (r *Renderer) SetPlayingActive(active bool) {
	r.playingActive = active
}

// Sprites returns the underlying embedded SpriteBank.
func (r *Renderer) Sprites() *assets.SpriteBank {
	return r.sprites
}

// SetAim updates the current world-space aim cursor for rendering the tactical Bus Stop reticle.
func (r *Renderer) SetAim(worldX, worldY float32) {
	r.aimX = worldX
	r.aimY = worldY
}

// SetMouseScreen updates virtual screen cursor coordinates for HUD/modal hover states.
func (r *Renderer) SetMouseScreen(sx, sy float32) {
	r.mouseScreenX = sx
	r.mouseScreenY = sy
}

// SetMouseHoverDir updates the live 4-way quadrant hover direction (-1 none, 0..3) for Mouse-Only minigames & combos.
func (r *Renderer) SetMouseHoverDir(dir int) {
	r.mouseHoverDir = dir
}

// SetVisualPrefs updates cosmetic skins and visual preference flags from saved settings/profile.
func (r *Renderer) SetVisualPrefs(playerSkin, busSkin int, screenShake, showFPS bool) {
	r.playerSkin = playerSkin
	r.busSkin = busSkin
	r.screenShakeEnabled = screenShake
	r.showFPS = showFPS
}

// SetActionPanel only affects layout. Directional input stays relative to Alfredo.
func (r *Renderer) SetActionPanel(side, left bool) {
	r.sidePanel, r.panelLeft = side, left
}

// ResetNotices drops pending run-specific messages on a fresh start.
func (r *Renderer) ResetNotices() { r.toastTimer, r.relicToastTimer = 0, 0 }

// ShowChallengeToast triggers a temporary challenge unlock banner.
func (r *Renderer) ShowChallengeToast(title string) {
	r.activeChallengeToast = title
	r.toastTimer = 3.6
}

// ShowRelicToast triggers a clear 5s banner explaining a newly acquired passive Relic.
func (r *Renderer) ShowRelicToast(rk game.RelicKind) {
	spec := game.GetRelicSpec(rk)
	r.relicToastKind = rk
	r.relicToastName = spec.Name
	r.relicToastDesc = spec.Desc
	r.relicToastTimer = 5.0
}

// AdvanceVisuals runs ambient animation and notification timers at the update rate.
func (r *Renderer) AdvanceVisuals(dt float32, w *game.World) {
	r.tick += dt
	r.updateAmbientParticles(dt)
	r.updateFX(dt)
	if w == nil || !notificationsVisible(w) {
		return
	}
	if r.toastTimer > 0 {
		r.toastTimer = max(0, r.toastTimer-dt)
	} else {
		r.relicToastTimer = max(0, r.relicToastTimer-dt)
	}
}

// archetypeColor returns the signature neon color for a BusStop / Girl archetype.
func archetypeColor(a game.Archetype) color.RGBA {
	switch a {
	case game.ArchEmo:
		return colEmo
	case game.ArchStudent:
		return colStudent
	case game.ArchKawaii:
		return colKawaii
	case game.ArchGyaru:
		return colGyaru
	default:
		return colGyaru
	}
}

// Draw renders the full gameplay frame onto the 640x360 virtual screen.
func (r *Renderer) Draw(screen *ebiten.Image, w *game.World) {
	r.DrawWorldScene(screen, w, true)
}

// DrawWorldScene renders the full Pop-Urban world scene and optionally calls DrawHUDAndOverlays when showHUD is true.
func (r *Renderer) DrawWorldScene(screen *ebiten.Image, w *game.World, showHUD bool) {
	// Compute clamped camera + screen shake offset
	shakeX, shakeY := float32(0), float32(0)
	if r.screenShakeEnabled && w.ScreenShake > 0.05 {
		shakeX = float32(math.Sin(float64(r.tick*73.0))) * w.ScreenShake
		shakeY = float32(math.Cos(float64(r.tick*91.0))) * w.ScreenShake
	}
	camX := clampF(w.CameraX, 0, game.ArenaWidth-game.ScreenWidth) + shakeX
	camY := clampF(w.CameraY, game.CameraTop, game.CameraBottom) + shakeY
	r.lastCamX = camX
	r.lastCamY = camY

	// Clear backdrop
	screen.Fill(color.RGBA{26, 20, 38, 255})

	// Layer 0: Stratified Pop-Urban Street Arena, Parks, Bus Bays, ZTL, Boardwalk & Canal Water
	r.drawArenaTiles(screen, w, camX, camY)

	// Layer 0.5: Architectural Golden-Hour Drop Shadows
	if !w.IsCampus() {
		r.drawGroundShadows(screen, w, camX, camY)
		r.drawEvening(screen, w, camX, camY)
		r.drawGarlands(screen, w, camX, camY)
		r.drawDistrictLighting(screen, w, camX, camY)
	}

	// Lay markings and movement effects on the ground before sorting the world props.
	r.drawExpressLanes(screen, w, camX, camY)
	r.drawBusSlipstreams(screen, w, camX, camY)
	r.drawWaveRings(screen, w, camX, camY)
	r.drawStopCirclesAndTethers(screen, w, camX, camY)
	r.drawPoliceHazards(screen, w, camX, camY)
	if !w.IsCampus() {
		r.drawAmbientParticles(screen, camX, camY)
	}
	r.drawFXParticlesGround(screen, camX, camY)

	r.drawCats(screen, w, camX, camY)
	if w.IsCampus() {
		r.campusLife(screen, w, camX, camY)
	}
	r.drawYSortedWorld(screen, w, camX, camY)
	r.drawBlackoutOverlay(screen, w, camX, camY)
	r.drawLightingPass(screen, w, camX, camY)
	if !r.Calm {
		r.drawFXParticlesAdditive(screen, camX, camY)
	}
	if !r.Calm && !w.IsCampus() {
		r.drawNeonRain(screen, camX, camY)
	}
	r.drawBuses(screen, w, camX, camY)
	r.drawHeliSpotlight(screen, w, camX, camY)

	if r.playingActive && !w.Lab && w.Trial == nil && !w.PendingLevelUp && !w.ShopMenu.Active && !w.SlotModal.Active {
		r.drawAimAndRange(screen, w, camX, camY)
	}

	// Keep dangers legible over the scenery, light pools and targeting fills.
	r.drawTelegraphs(screen, w, camX, camY)
	r.drawBullets(screen, w, camX, camY)
	r.drawPlayerHealthBar(screen, w, camX, camY)
	if r.HitMarker && r.playingActive {
		x, y := w.Player.X-camX, w.Player.Y-camY
		vector.StrokeCircle(screen, x, y, game.PlayerHitboxRadius, 3, runInk, false)
		vector.StrokeCircle(screen, x, y, game.PlayerHitboxRadius, 1, runCream, false)
		vector.DrawFilledCircle(screen, x, y, 2, runTeal, false)
	}

	if r.playingActive && w.Trial == nil && !w.Lab {
		r.drawPopups(screen, w, camX, camY)
		r.drawOffscreenIndicators(screen, w, camX, camY)
	}

	// Layer 7: Chronos Vignette / Atmosphere
	r.drawAtmosphereOverlays(screen, w)

	// Layer 8: Crisp Arcade HUD & Modals (only when showHUD is true)
	if showHUD {
		r.DrawHUDAndOverlays(screen, w)
	}
}

func (r *Renderer) drawArenaTiles(screen *ebiten.Image, w *game.World, camX, camY float32) {
	if w.IsCampus() {
		r.atrium(screen, camX, camY)
	} else {
		if r.paving == nil {
			r.paving = ebiten.NewImageFromImage(paintNaviglio(w.Props))
			r.drawDistrictInlays(r.paving, 0, -56)
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-float64(camX), -float64(camY)-56)
		screen.DrawImage(r.paving, op)
	}

	// Do not leave a fragment of a street label sticking out of the action panel.
	if w.FocusedStop() == nil || !r.playingActive {
		r.aboveStopID = 0
	}
	areas := r.actionAreas(w)
	covered := func(x, y, width float32) bool {
		return x < 2 || x+width > game.ScreenWidth-2 || y < w.StopSafeTopY() || y+16 > 307 || areas.overlaps(image.Rect(int(x), int(y), int(x+width), int(y)+16))
	}
	// 5. Designated Yellow BUS Bays (or Golden ZTL 4x during DistrictEventZTLJam)
	bayPulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*4.5)))
	isZTLJam := w.DistrictEvent.Active == game.DistrictEventZTLJam
	for _, bay := range w.BusBays {
		bx, by := bay.X-camX, bay.Y-camY
		if bx+bay.W < -20 || bx > game.ScreenWidth+20 || by+bay.H < -20 || by > game.ScreenHeight+20 {
			continue
		}
		if isZTLJam {
			fillAlpha := uint8(56 + 28*bayPulse)
			vector.DrawFilledRect(screen, bx, by, bay.W, bay.H, Premul(215, 118, 52, fillAlpha), false)
			bayBorder := PremulColor(colGold, uint8(205+50*bayPulse))
			vector.StrokeRect(screen, bx, by, bay.W, bay.H, 2.0, bayBorder, false)
			for x := bx + 4; x < bx+bay.W-8; x += 10 {
				vector.StrokeLine(screen, x, by+5, x+4, by+1, 1, PremulColor(actionCoral, 175), false)
				vector.StrokeLine(screen, x, by+bay.H-2, x+4, by+bay.H-6, 1, PremulColor(actionCoral, 175), false)
			}
			vector.DrawFilledRect(screen, bx+2, by+2, 8, 3, actionCoral, false)
			vector.DrawFilledRect(screen, bx+bay.W-10, by+bay.H-5, 8, 3, actionCoral, false)
			badgeW := float32(98)
			badgeX := snapPixel(bx + (bay.W-badgeW)*0.5)
			badgeY := snapPixel(by + 10)
			if covered(badgeX, badgeY, badgeW) {
				continue
			}
			vector.DrawFilledRect(screen, badgeX, badgeY, badgeW, 15, Premul(38, 24, 43, 232), false)
			vector.StrokeRect(screen, badgeX+0.5, badgeY+0.5, badgeW-1, 14, 1, PremulColor(colGold, 220), false)
			msg := "ZTL 4x$+XP +1"
			if w.IsCampus() {
				msg = "AULA x4 +1"
			}
			r.drawTextColored(screen, msg, int(badgeX+4), int(badgeY), actionCream)
			r.DrawSpriteIcon(screen, assets.SpriteIconStarWanted, badgeX+84, badgeY+1, 1.0)
			continue
		}
		vector.DrawFilledRect(screen, bx, by, bay.W, bay.H, Premul(255, 210, 40, 38), false)
		bayBorder := Premul(
			uint8(46+195*bayPulse),
			uint8(230-20*bayPulse),
			uint8(130-90*bayPulse),
			230,
		)
		vector.StrokeRect(screen, bx, by, bay.W, bay.H, 2.0, bayBorder, false)
		// Corner chevrons
		vector.DrawFilledRect(screen, bx+2, by+2, 8, 3, colGold, false)
		vector.DrawFilledRect(screen, bx+bay.W-10, by+bay.H-5, 8, 3, colGold, false)
		if covered(bx+5, by+11, 80) {
			continue
		}
		area := "AREA BUS +40%"
		if w.IsCampus() {
			area = "AREA BUS +"
		}
		r.drawScaledText(screen, area, int(bx+5), int(by+11), 1.0, colGold, colOutline)
	}

	// Restricted bays use the same coral edge language as the police warnings.
	for zi, z := range w.ZTLZones {
		zx, zy := snapPixel(z.X-camX), snapPixel(z.Y-camY)
		if zx+z.W < 0 || zx >= game.ScreenWidth || zy+z.H < 0 || zy >= game.ScreenHeight {
			continue
		}
		vector.DrawFilledRect(screen, zx, zy, z.W, z.H, Premul(145, 43, 70, 72), false)
		vector.StrokeRect(screen, zx+0.5, zy+0.5, z.W-1, z.H-1, 1, PremulColor(actionCoral, 205), false)
		for x := zx + 3; x < zx+z.W-6; x += 10 {
			vector.StrokeLine(screen, x, zy+5, x+4, zy+1, 1, PremulColor(actionCoral, 155), false)
			vector.StrokeLine(screen, x, zy+z.H-2, x+4, zy+z.H-6, 1, PremulColor(actionCoral, 155), false)
		}
		if covered(zx+5, zy+9, 98) {
			continue
		}
		vector.DrawFilledRect(screen, zx+5, zy+9, 98, 15, Premul(38, 24, 43, 220), false)
		zone := "ZTL 3x$+XP +1"
		if w.IsCampus() {
			zone = []string{"SILENZIO +1", "ESAMI +1", "DOCENTI +1"}[zi%3]
		}
		r.drawTextColored(screen, zone, int(zx)+9, int(zy)+9, actionCream)
		r.DrawSpriteIcon(screen, assets.SpriteIconStarWanted, zx+89, zy+10, 1.0)
	}

	// La Rettrice Martial ZTL Half-Arena Overlay
	if w.Boss.Active && w.Boss.MartialZTLActive {
		mz := w.Boss.MartialZTLRect
		zx, zy := mz.X-camX, mz.Y-camY
		vector.DrawFilledRect(screen, zx, zy, mz.W, mz.H, Premul(255, 35, 85, 32), false)
		vector.StrokeRect(screen, zx, zy, mz.W, mz.H, 2.5, Premul(255, 45, 95, 220), false)
		msg := "ZTL MARZIALE (NO PERFECT = +1"
		if w.IsCampus() {
			msg = "ESAME (NO PERFECT = +1"
		}
		r.drawScaledText(screen, msg, int(zx+14), int(zy+10), 1.0, colRedAlert, colOutline)
		r.DrawSpriteIcon(screen, assets.SpriteIconStarWanted, zx+190, zy+11, 1.0)
		r.drawScaledText(screen, ")", int(zx+203), int(zy+10), 1.0, colRedAlert, colOutline)
	}

}

func (r *Renderer) drawExpressLanes(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for _, e := range w.Express {
		x1, y1 := e.X1-camX, e.Y1-camY
		x2, y2 := e.X2-camX, e.Y2-camY
		vector.StrokeLine(screen, x1, y1, x2, y2, 10, Premul(0, 245, 212, 42), true)
		vector.StrokeLine(screen, x1, y1, x2, y2, 2.5, Premul(0, 245, 212, 200), true)
		for k := 0; k < 4; k++ {
			phase := r.tick*0.9 + float32(k)*0.25
			phase -= float32(math.Floor(float64(phase)))
			px := snapPixel(x1 + (x2-x1)*phase)
			py := snapPixel(y1 + (y2-y1)*phase)
			vector.DrawFilledRect(screen, px-1.5, py-1.5, 3, 3, actionCream, false)
		}
	}
}

func (r *Renderer) drawWaveRings(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for _, wr := range w.WaveRings {
		if wr.MaxLife <= 0 || wr.Radius <= 0 {
			continue
		}
		alpha := clampF(wr.Life/wr.MaxLife, 0, 1)
		var c color.RGBA
		var impact bool
		switch wr.Kind {
		case 0:
			c = color.RGBA{100, 230, 198, 255}
		case 1:
			c = color.RGBA{255, 211, 131, 255}
			impact = wr.MaxRadius >= 120
		case 2:
			c = color.RGBA{255, 132, 160, 255}
			impact = true
		case 3:
			c = color.RGBA{108, 185, 250, 255}
		case game.WaveBossBreak:
			c = color.RGBA{255, 137, 115, 255}
			impact = true
		default:
			c = color.RGBA{247, 221, 121, 255}
		}
		x, y := wr.X-camX, wr.Y-camY
		vector.StrokeCircle(screen, x, y, wr.Radius, 1.5, PremulColor(c, uint8(190*alpha)), true)
		if impact {
			drawImpactSparks(screen, x, y, wr.Radius, alpha, c, wr.Kind == game.WaveBossBreak)
		}
	}
}

func (r *Renderer) drawStopCirclesAndTethers(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for i := range w.Stops {
		st := &w.Stops[i]
		if !st.Active {
			continue
		}
		sx, sy := st.X-camX, st.Y-camY
		ac := archetypeColor(st.Arch)

		fillAlpha := uint8(13)
		if st.PlayerInside {
			fillAlpha = 26
		}
		vector.DrawFilledCircle(screen, sx, sy, st.CaptureRadius, PremulColor(ac, fillAlpha), true)

		ringC := PremulColor(ac, 184)
		if st.SynergyActive {
			ringC = colGold
		}
		vector.StrokeCircle(screen, sx, sy, st.CaptureRadius, 1.5, ringC, true)
		for notch := 0; notch < 4; notch++ {
			ang := float64(r.tick*0.85) + float64(notch)*(math.Pi*0.5)
			nx := sx + float32(math.Cos(ang))*(st.CaptureRadius-2)
			ny := sy + float32(math.Sin(ang))*(st.CaptureRadius-2)
			vector.DrawFilledRect(screen, snapPixel(nx)-1, snapPixel(ny)-1, 3, 3, ringC, false)
		}

		// Kawaii Tear-Graze ring around Alfredo
		if !w.IsCampus() && st.Arch == game.ArchKawaii && st.PlayerInside {
			px, py := w.Player.X-camX, w.Player.Y-camY
			vector.StrokeCircle(screen, px, py, st.GrazeRadius(), 1.5, Premul(255, 160, 210, 190), true)
		}

		// Tether lines to hooked Girls
		for _, gid := range st.HookedGirlIDs {
			for g := range w.Girls {
				if w.Girls[g].ID == gid {
					gx, gy := w.Girls[g].X-camX, w.Girls[g].Y-camY
					drawTether(screen, sx, sy, gx, gy, r.tick, ac)
					break
				}
			}
		}

		// Tether line to hooked Boss
		if st.HookedBoss && w.Boss.Active {
			bx, by := w.Boss.X-camX, w.Boss.Y-camY
			drawTether(screen, sx, sy, bx, by, r.tick, colGold)
		}
	}
}

func (r *Renderer) drawTelegraphs(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for _, t := range w.Telegraphs {
		x1, y1 := t.X1-camX, t.Y1-camY
		x2, y2 := t.X2-camX, t.Y2-camY
		progress := 1 - clampF(t.Timer/max(t.MaxTimer, 0.01), 0, 1)
		drawHazardWarning(screen, x1, y1, x2, y2, progress, t.Kind == 0)
	}
}

func (r *Renderer) drawPoliceHazards(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for _, h := range w.Police.Hazards {
		if !h.Active {
			continue
		}
		x1, y1 := h.X1-camX, h.Y1-camY
		x2, y2 := h.X2-camX, h.Y2-camY
		if x2 < -32 || x1 > game.ScreenWidth+32 || y1 < -32 || y1 > game.ScreenHeight+32 {
			continue
		}

		if h.TelegraphTimer > 0 {
			pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*22.0)))
			bandA := uint8(55 + 65*pulse)
			vector.StrokeLine(screen, x1, y1, x2, y2, 14, Premul(255, 55, 45, bandA), false)
			segLen := float32(8)
			gapLen := float32(6)
			for sx := x1; sx < x2; sx += segLen + gapLen {
				ex := sx + segLen
				if ex > x2 {
					ex = x2
				}
				c := colGold
				if int((sx+r.tick*60)/12)%2 == 0 {
					c = colRedAlert
				}
				vector.StrokeLine(screen, sx, y1, ex, y2, 2.2, c, false)
			}
			continue
		}

		// Active electrified red/yellow laser-spike strip
		flicker := int(r.tick*26)%2 == 0
		vector.StrokeLine(screen, x1, y1, x2, y2, 10, Premul(255, 35, 65, 95), false)
		vector.StrokeLine(screen, x1, y1, x2, y2, 4.5, Premul(255, 45, 75, 225), false)
		coreCol := colGold
		if flicker {
			coreCol = color.RGBA{255, 250, 195, 255}
		}
		vector.StrokeLine(screen, x1, y1, x2, y2, 1.8, coreCol, false)

		// Electrified spikes along the barrier strip
		for sx := x1 + 6; sx < x2-4; sx += 11 {
			spikeCol := colGold
			if int(sx)%2 == 0 {
				spikeCol = colRedAlert
			}
			vector.StrokeLine(screen, sx-3, y1+2, sx, y1-5, 1.4, spikeCol, true)
			vector.StrokeLine(screen, sx+3, y1+2, sx, y1-5, 1.4, spikeCol, true)
		}

		// Heavy metallic road anchor pylons at endpoints
		for _, ax := range [2]float32{x1, x2} {
			vector.DrawFilledRect(screen, ax-3, y1-6, 6, 12, color.RGBA{28, 22, 42, 245}, false)
			vector.StrokeRect(screen, ax-3, y1-6, 6, 12, 1.0, colRedAlert, false)
			vector.DrawFilledRect(screen, ax-1.5, y1-4, 3, 3, colGold, false)
		}

		// Tiny "DASH!" prompt when Alfredo is nearby
		nearX := clampF(w.Player.X, h.X1, h.X2)
		dx := w.Player.X - nearX
		dy := w.Player.Y - h.Y1
		if dx*dx+dy*dy <= 68*68 {
			midX := (x1 + x2) * 0.5
			lbl := "DASH!"
			pw := float32(textPixelWidth(lbl, 1.0) + 10)
			px := clampF(midX-pw*0.5, 4, game.ScreenWidth-pw-4)
			py := clampF(y1-22, 28, game.ScreenHeight-36)
			drawPillBadge(screen, px, py, pw, 14, Premul(48, 10, 22, 230), colGold)
			r.drawScaledText(screen, lbl, int(px+5), int(py-1), 1.0, colGold, colOutline)
		}
	}
}

func (r *Renderer) drawYSortedWorld(screen *ebiten.Image, w *game.World, camX, camY float32) {
	r.drawables = r.drawables[:0]

	for i := range w.Props {
		pr := &w.Props[i]
		if pr.Kind == game.PropCatsClutter && w.ExploreDistrict() {
			continue
		}
		px, py := pr.X-camX, pr.Y-camY
		if px+pr.W < -48 || px > game.ScreenWidth+48 || py+pr.H < -48 || py > game.ScreenHeight+48 {
			continue
		}
		r.drawables = append(r.drawables, renderItem{sortY: pr.SortY, kind: drawProp, idx: i})
	}
	for i := range w.HealPickups {
		hp := &w.HealPickups[i]
		hx, hy := float32(hp.X)-camX, float32(hp.Y)-camY
		if hx >= -32 && hx <= game.ScreenWidth+32 && hy >= -32 && hy <= game.ScreenHeight+32 {
			r.drawables = append(r.drawables, renderItem{sortY: float32(hp.Y) + 8, kind: drawHealPickup, idx: i})
		}
	}
	for i := range w.Shops {
		r.drawables = append(r.drawables, renderItem{sortY: w.Shops[i].Y + 14, kind: drawShop, idx: i})
	}
	for i := range w.SlotMachines {
		r.drawables = append(r.drawables, renderItem{sortY: w.SlotMachines[i].Y + 14, kind: drawSlot, idx: i})
	}
	for i := range w.Chests {
		r.drawables = append(r.drawables, renderItem{sortY: w.Chests[i].Y + 14, kind: drawChest, idx: i})
	}
	for i := range w.Stops {
		if w.Stops[i].Active {
			r.drawables = append(r.drawables, renderItem{sortY: w.Stops[i].Y + 16, kind: drawStop, idx: i})
		}
	}
	for i := range w.Girls {
		gx, gy := w.Girls[i].X-camX, w.Girls[i].Y-camY
		if gx >= -40 && gx <= game.ScreenWidth+40 && gy >= -40 && gy <= game.ScreenHeight+40 {
			r.drawables = append(r.drawables, renderItem{sortY: w.Girls[i].Y + 12, kind: drawGirl, idx: i})
		}
	}
	for i := range w.Police.Officers {
		if w.Police.Officers[i].Active {
			r.drawables = append(r.drawables, renderItem{sortY: w.Police.Officers[i].Y + 12, kind: drawOfficer, idx: i})
		}
	}
	for i := range w.Police.Cruisers {
		if w.Police.Cruisers[i].Active && w.Police.Cruisers[i].Dashing {
			r.drawables = append(r.drawables, renderItem{sortY: w.Police.Cruisers[i].Y + 14, kind: drawCruiser, idx: i})
		}
	}
	if w.Boss.Active {
		r.drawables = append(r.drawables, renderItem{sortY: w.Boss.Y + 15, kind: drawBoss, idx: 0})
	}
	r.drawables = append(r.drawables, renderItem{sortY: w.Player.Y + 12, kind: drawPlayer, idx: 0})

	sort.SliceStable(r.drawables, func(i, j int) bool {
		return r.drawables[i].sortY < r.drawables[j].sortY
	})

	for _, item := range r.drawables {
		switch item.kind {
		case drawProp:
			prop := &w.Props[item.idx]
			if w.IsCampus() {
				r.campusProp(screen, prop, camX, camY)
			} else if prop.Kind >= game.PropFlorist && prop.Kind <= game.PropBooks {
				r.drawStall(screen, prop, camX, camY, w)
			} else {
				r.drawSingleProp(screen, prop, camX, camY)
			}
		case drawHealPickup:
			r.drawSingleHealPickup(screen, &w.HealPickups[item.idx], camX, camY)
		case drawShop:
			r.drawSingleShop(screen, w, &w.Shops[item.idx], camX, camY)
		case drawSlot:
			r.drawSingleSlotMachine(screen, w, &w.SlotMachines[item.idx], camX, camY)
		case drawChest:
			r.drawSingleChest(screen, w, &w.Chests[item.idx], camX, camY)
		case drawStop:
			r.drawSingleStop(screen, &w.Stops[item.idx], camX, camY, w.IsCampus())
		case drawGirl:
			r.drawSingleGirl(screen, &w.Girls[item.idx], camX, camY, w.IsCampus())
		case drawOfficer:
			r.drawSingleOfficer(screen, &w.Police.Officers[item.idx], camX, camY)
		case drawCruiser:
			r.drawSingleCruiser(screen, &w.Police.Cruisers[item.idx], camX, camY)
		case drawBoss:
			r.drawBossEntity(screen, w, camX, camY)
		case drawPlayer:
			r.drawPlayerEntity(screen, w, camX, camY)
		}
	}
}

func propSpriteKey(kind game.PropKind) string {
	switch kind {
	case game.PropBuildingKonbini:
		return assets.SpriteBuildingKonbini
	case game.PropBuildingCoffee:
		return assets.SpriteBuildingCoffee
	case game.PropBuildingArcade:
		return assets.SpriteBuildingArcade
	case game.PropBuildingRamen:
		return assets.SpriteBuildingRamen
	case game.PropBuildingBookstore:
		return assets.SpriteBuildingBookstore
	case game.PropBuildingMetro:
		return assets.SpriteBuildingMetro
	case game.PropBuildingNewsstand:
		return assets.SpriteBuildingNewsstand
	case game.PropBuildingPizzeria:
		return assets.SpriteBuildingPizzeria
	case game.PropBuildingVinylBar:
		return assets.SpriteBuildingVinylBar
	case game.PropBuildingGelateria:
		return assets.SpriteBuildingGelateria
	case game.PropFountain:
		return assets.SpritePropFountain
	case game.PropArchGate:
		return assets.SpritePropArchGate
	case game.PropTreeLush:
		return assets.SpritePropTreeLush
	case game.PropStreetlamp:
		return assets.SpritePropStreetlamp
	case game.PropBenchPlants:
		return assets.SpritePropBenchPlants
	case game.PropCatsClutter:
		return assets.SpritePropCatsClutter
	case game.PropScooter:
		return assets.SpritePropScooter
	case game.PropBikeRack:
		return assets.SpritePropBikeRack
	case game.PropHydrantBin:
		return assets.SpritePropHydrantBin
	case game.PropZTLSign:
		return assets.SpritePropZTLSign
	case game.PropCanalBoat:
		return assets.SpritePropCanalBoat
	case game.PropSlotMachine:
		return assets.SpritePropSlotMachine
	case game.PropManhole:
		return assets.SpritePropManhole
	case game.PropAsphaltCrack:
		return assets.SpritePropAsphaltCrack
	case game.PropFlowerBox:
		return assets.SpritePropFlowerBox
	case game.PropNeonBillboard:
		return assets.SpritePropNeonBillboard
	case game.PropPhoneBooth:
		return assets.SpritePropPhoneBooth
	case game.PropFoodCart:
		return assets.SpritePropFoodCart
	case game.PropKioskUmbrella:
		return assets.SpritePropKioskUmbrella
	case game.PropTrafficLight:
		return assets.SpritePropTrafficLight
	case game.PropBollardGlow:
		return assets.SpritePropBollardGlow
	case game.PropPlanterNeon:
		return assets.SpritePropPlanterNeon
	case game.PropVendingDrink:
		return assets.SpritePropVendingDrink
	case game.PropBusShelterDeco:
		return assets.SpritePropBusShelterDeco
	case game.PropCarRed:
		return assets.SpriteCarRed
	case game.PropCarYellow:
		return assets.SpriteCarYellow
	case game.PropCarMint:
		return assets.SpriteCarMint
	case game.PropCarVanCyber:
		return assets.SpriteCarVanCyber
	default:
		return ""
	}
}

func (r *Renderer) drawSingleProp(screen *ebiten.Image, pr *game.MapProp, camX, camY float32) {

	key := propSpriteKey(pr.Kind)
	if key == "" {
		return
	}

	img := r.sprites.Get(key)
	if pr.Kind == game.PropTreeLush {
		variation := 0
		if pr.X > 640 {
			variation = 1
		}
		if r.trees[variation] == nil {
			r.trees[variation] = ebiten.NewImageFromImage(floweringTree(variation))
		}
		img = r.trees[variation]
	}
	iw := float32(img.Bounds().Dx())
	ih := float32(img.Bounds().Dy())

	cx := pr.X + pr.W*0.5 - camX
	by := pr.SortY - camY
	dx := cx - iw*0.5
	dy := by - ih
	switch pr.Kind {
	case game.PropBuildingKonbini, game.PropBuildingCoffee, game.PropBuildingArcade,
		game.PropBuildingRamen, game.PropBuildingBookstore, game.PropBuildingMetro,
		game.PropBuildingPizzeria, game.PropBuildingVinylBar, game.PropBuildingGelateria,
		game.PropManhole, game.PropAsphaltCrack, game.PropCanalBoat:
		dx = pr.X - camX
		dy = pr.Y - camY
	}

	op := &ebiten.DrawImageOptions{}
	if pr.Kind == game.PropCanalBoat {
		bob := math.Sin(float64(r.tick*2.1+pr.X*0.03)) * 1.5
		dy += float32(bob)
	}
	op.GeoM.Translate(float64(dx), float64(dy))
	screen.DrawImage(img, op)

	// Subtle animated water-jet sparkle pixels above the Central Plaza Fountain
	if pr.Kind == game.PropFountain {
		jetX := dx + iw*0.5
		jetY := dy + 14
		for d := 0; d < 6; d++ {
			phase := frac32(r.tick*1.8 + float32(d)*0.17)
			side := float32(-1)
			if d%2 == 1 {
				side = 1
			}
			spread := float32(4+d%3*3) * side * phase
			arcY := -11.0*phase*(1.0-phase)*4.0 + phase*9.0
			alpha := uint8(230 * math.Sin(float64(phase)*math.Pi))
			vector.DrawFilledRect(screen, jetX+spread-0.75, jetY+arcY-0.75, 1.8, 1.8, Premul(215, 252, 255, alpha), false)
		}
		// Shimmering basin ripple glints
		rip := float32(math.Sin(float64(r.tick * 4.6)))
		vector.DrawFilledRect(screen, jetX-12+rip*3, dy+28, 5, 1.2, Premul(185, 248, 255, 185), false)
		vector.DrawFilledRect(screen, jetX+7-rip*3, dy+31, 6, 1.2, Premul(220, 255, 255, 165), false)
	}
}

func (r *Renderer) drawSingleHealPickup(screen *ebiten.Image, hp *game.HealPickup, camX, camY float32) {
	hx, hy := float32(hp.X)-camX, float32(hp.Y)-camY
	if hp.LifeTimer > 0 && hp.LifeTimer < 3.0 && int(r.tick*14)%2 == 0 {
		// Gentle rapid blink warning when about to despawn
		return
	}

	pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*5.5)+hp.BobPhase))
	bob := float32(math.Sin(float64(r.tick*4.4)+hp.BobPhase)) * 2.5

	scale := 1.0
	shadowR := float32(7.0)
	ringR := float32(10.0 + 2.2*pulse)
	if hp.Big {
		scale = 1.2
		shadowR = 9.0
		ringR = 13.0 + 2.8*pulse
	}

	// Ground contact shadow + soft pulsing ground ring
	vector.DrawFilledCircle(screen, hx, hy+7, shadowR, Premul(20, 12, 32, 115), true)
	if hp.BlackHeart {
		vector.StrokeCircle(screen, hx, hy+6, ringR, 1.8, Premul(160, 38, 210, uint8(155+90*pulse)), true)
		vector.StrokeCircle(screen, hx, hy+6, ringR*0.68, 1.3, Premul(245, 42, 108, uint8(165+85*pulse)), true)

		// Pulsing dark-violet/crimson heart with white sheen highlight
		hScale := float32(scale) * (1.15 + 0.12*pulse)
		hyHeart := hy - 3 + bob
		vector.DrawFilledCircle(screen, hx, hyHeart, 8.5+1.5*pulse, Premul(110, 16, 145, uint8(85+55*pulse)), true)
		heartImg := r.sprites.Get(assets.SpriteIconHeartFull)
		hbw := float64(heartImg.Bounds().Dx())
		hbh := float64(heartImg.Bounds().Dy())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-hbw*0.5, -hbh*0.5)
		op.GeoM.Scale(float64(hScale), float64(hScale))
		op.GeoM.Translate(float64(hx), float64(hyHeart))
		op.ColorScale.Scale(0.62, 0.14, 0.72, 1.0)
		screen.DrawImage(heartImg, op)
		// Crisp inner dark-violet core & white specular sheen
		drawHeartIcon(screen, hx, hyHeart, Premul(140, 24, 175, 215), true)
		vector.DrawFilledRect(screen, hx-3.6, hyHeart-2.8, 2.2, 1.3, Premul(255, 240, 255, 245), false)
		vector.DrawFilledRect(screen, hx-4.0, hyHeart-1.6, 1.2, 1.4, Premul(255, 240, 255, 220), false)

		lbl := "CUORE +1"
		lw := textPixelWidth(lbl, 1.0)
		r.drawScaledText(screen, lbl, int(hx)-lw/2, int(hyHeart-18), 1.0, colKawaii, colOutline)
	} else {
		vector.StrokeCircle(screen, hx, hy+6, ringR, 1.6, Premul(92, 255, 196, uint8(135+85*pulse)), true)
		vector.StrokeCircle(screen, hx, hy+6, ringR*0.68, 1.2, Premul(255, 232, 108, uint8(150+90*pulse)), true)

		// Gently bobbing pickup sprite
		img := r.sprites.Get(assets.SpriteIconPickupHeal)
		bw := float64(img.Bounds().Dx())
		bh := float64(img.Bounds().Dy())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-bw*0.5, -bh*0.5)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(hx), float64(hy-2+bob))
		screen.DrawImage(img, op)
	}

	// Crisp white sparkle orbiting the cure pickup
	ang := float64(r.tick*3.4) + hp.BobPhase
	spX := hx + float32(math.Cos(ang))*(ringR*0.75)
	spY := hy - 3 + bob + float32(math.Sin(ang))*4.0
	spA := uint8(165 + 90*pulse)
	vector.DrawFilledRect(screen, spX-2.0, spY-0.5, 4.0, 1.1, Premul(255, 255, 255, spA), false)
	vector.DrawFilledRect(screen, spX-0.5, spY-2.0, 1.1, 4.0, Premul(255, 252, 210, spA), false)
}

func (r *Renderer) interactionLabel(name string) string {
	return "[" + r.controlHint(r.Keys[8], "X") + "] " + name
}

func (r *Renderer) drawMouseLMBIcon(dst *ebiten.Image, x, y float32, scale float64) {
	if r.PadActive {
		return
	}
	img := r.sprites.Get(assets.SpriteIconMouseLMB)
	op := &ebiten.DrawImageOptions{}
	if scale > 0 && scale != 1.0 {
		op.GeoM.Scale(scale, scale)
	}
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(img, op)
}

func (r *Renderer) drawSingleShop(screen *ebiten.Image, w *game.World, sh *game.VendingShop, camX, camY float32) {
	img := r.sprites.Get(assets.SpriteShopVending)
	op := &ebiten.DrawImageOptions{}
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())
	sx, sy := sh.X-camX, sh.Y-camY

	vector.DrawFilledCircle(screen, sx, sy+12, 12, color.RGBA{20, 12, 32, 110}, true)
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	op.GeoM.Translate(float64(sx), float64(sy))
	screen.DrawImage(img, op)

	dx := w.Player.X - sh.X
	dy := w.Player.Y - sh.Y
	if dx*dx+dy*dy <= sh.Radius*sh.Radius {
		lbl := r.interactionLabel("DISTRIBUTORE")
		if w.IsCampus() {
			lbl = r.interactionLabel("CAFFÈ")
		}
		pw := float32(textPixelWidth(lbl, 1.0) + 26)
		px := clampF(sx-pw*0.5, 4, game.ScreenWidth-pw-4)
		py := clampF(sy-40, w.StopSafeTopY(), 288)
		drawPillBadge(screen, px, py, pw, 20, colHudBg, colGyaru)
		r.drawMouseLMBIcon(screen, px+3, py+3, 0.88)
		r.drawTextColored(screen, lbl, int(px+20), int(py+2), colGyaru)
	}
}

func (r *Renderer) drawSingleSlotMachine(screen *ebiten.Image, w *game.World, sm *game.SlotMachine, camX, camY float32) {
	img := r.sprites.Get(assets.SpritePropSlotMachine)
	op := &ebiten.DrawImageOptions{}
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())
	sx, sy := sm.X-camX, sm.Y-camY

	vector.DrawFilledCircle(screen, sx, sy+12, 13, color.RGBA{20, 12, 32, 115}, true)
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	op.GeoM.Translate(float64(sx), float64(sy))
	screen.DrawImage(img, op)

	if int(r.tick*6)%2 == 0 {
		vector.DrawFilledCircle(screen, sx, sy-16, 2.5, colGold, true)
	}

	dx := w.Player.X - sm.X
	dy := w.Player.Y - sm.Y
	if dx*dx+dy*dy <= sm.Radius*sm.Radius {
		lbl := r.interactionLabel(fmt.Sprintf("SLOT 777 ($%d)", sm.SpinCost))
		pw := float32(textPixelWidth(lbl, 1.0) + 26)
		px := clampF(sx-pw*0.5, 4, game.ScreenWidth-pw-4)
		py := clampF(sy-42, w.StopSafeTopY(), 288)
		drawPillBadge(screen, px, py, pw, 20, colHudBg, colGold)
		r.drawMouseLMBIcon(screen, px+3, py+3, 0.88)
		r.drawTextColored(screen, lbl, int(px+20), int(py+2), colGold)
	}
}

func (r *Renderer) drawSingleChest(screen *ebiten.Image, w *game.World, ch *game.NeonChest, camX, camY float32) {
	sx, sy := snapPixel(ch.X-camX), snapPixel(ch.Y-camY)
	vector.DrawFilledCircle(screen, sx, sy+11, 13, Premul(20, 12, 32, 118), true)

	spriteKey := assets.SpriteChestClosed
	if ch.Opened {
		spriteKey = assets.SpriteChestOpen
	}
	img := r.sprites.Get(spriteKey)
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())

	bob := float32(0)
	if !ch.Opened && w.Player.BossKeys > 0 {
		pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*6.0+ch.BobPhase)))
		ringR := float32(18.0 + 3.0*pulse)
		vector.StrokeCircle(screen, sx, sy+6, ringR, 1.8, PremulColor(colGold, uint8(165+80*pulse)), true)
		vector.StrokeCircle(screen, sx, sy+6, ringR*0.72, 1.2, PremulColor(colGyaru, uint8(150+75*pulse)), true)
		bob = float32(math.Round(math.Sin(float64(r.tick*5.2+ch.BobPhase)) * 1.5))
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	op.GeoM.Translate(float64(sx), float64(sy+bob))
	screen.DrawImage(img, op)

	if ch.Opened {
		if ch.OpenAnimTimer > 0 {
			frac := clampF(ch.OpenAnimTimer/0.65, 0, 1)
			beamW := 18 * (0.65 + 0.35*frac)
			beamH := 38 + 20*(1-frac)
			vector.DrawFilledRect(screen, sx-beamW*0.5, sy-beamH, beamW, beamH, PremulColor(colGold, uint8(135*frac)), false)
			vector.DrawFilledRect(screen, sx-beamW*0.25, sy-beamH*0.85, beamW*0.5, beamH*0.85, Premul(255, 250, 215, uint8(170*frac)), false)
			for p := 0; p < 4; p++ {
				ang := float64(r.tick*8.0) + float64(p)*math.Pi*0.5
				dist := 10.0 + float64(1-frac)*22.0
				px := sx + float32(math.Cos(ang)*dist)
				py := sy - 8 - float32(1-frac)*18.0 + float32(math.Sin(ang)*4.0)
				vector.DrawFilledRect(screen, px-1.5, py-1.5, 3, 3, PremulColor(colGold, uint8(230*frac)), false)
			}
		}
		return
	}

	d2 := (w.Player.X-ch.X)*(w.Player.X-ch.X) + (w.Player.Y-ch.Y)*(w.Player.Y-ch.Y)
	if w.Player.BossKeys > 0 {
		keyBob := float32(math.Round(math.Sin(float64(r.tick*5.5+ch.BobPhase)) * 2.5))
		keyImg := r.sprites.Get(assets.SpriteIconBossKey)
		kw := float64(keyImg.Bounds().Dx())
		kh := float64(keyImg.Bounds().Dy())
		kop := &ebiten.DrawImageOptions{}
		kop.GeoM.Translate(-kw*0.5, -kh*0.5)
		kop.GeoM.Translate(float64(sx), float64(sy-24+keyBob))
		screen.DrawImage(keyImg, kop)

		if d2 <= 90*90 {
			lbl := r.interactionLabel("APRI BAULE (1 CHIAVE)")
			pw := float32(textPixelWidth(lbl, 1.0) + 26)
			px := clampF(sx-pw*0.5, 4, game.ScreenWidth-pw-4)
			py := clampF(sy-48, w.StopSafeTopY(), game.ScreenHeight-24)
			drawPillBadge(screen, px, py, pw, 20, colHudBg, colGold)
			r.DrawSpriteIcon(screen, assets.SpriteIconBossKey, px+4, py+2, 1)
			r.drawTextColored(screen, lbl, int(px+22), int(py+2), colGold)
		}
	} else if d2 <= 66*66 {
		lbl := "BAULE BLOCCATO - SERVE 1 CHIAVE BOSS"
		pw := float32(textPixelWidth(lbl, 1.0) + 16)
		px := clampF(sx-pw*0.5, 4, game.ScreenWidth-pw-4)
		py := clampF(sy-38, w.StopSafeTopY(), game.ScreenHeight-24)
		drawPillBadge(screen, px, py, pw, 18, colHudBg, actionCream)
		r.drawTextColored(screen, lbl, int(px+8), int(py+1), actionCream)
	}
}

func (r *Renderer) drawSingleStop(screen *ebiten.Image, st *game.BusStop, camX, camY float32, campus bool) {
	var key string
	switch st.Arch {
	case game.ArchEmo:
		key = assets.SpriteStopEmo
	case game.ArchStudent:
		key = assets.SpriteStopStudent
	case game.ArchKawaii:
		key = assets.SpriteStopKawaii
	default:
		key = assets.SpriteStopGyaru
	}
	img := r.sprites.Get(key)
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())
	sx, sy := snapPixel(st.X-camX), snapPixel(st.Y-camY)
	drop := 1 - clampF(st.DeployAge/0.16, 0, 1)
	dropHeight := snapPixel(12 * drop * drop)
	accent := archetypeColor(st.Arch)
	if st.PerfectDrop {
		accent = colGold
	}

	drawContactShadow(screen, sx, sy+16, 36)
	drawStopDeployment(screen, sx, sy, dropHeight, st.DeployAge, accent)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	op.GeoM.Translate(float64(sx), float64(sy-dropHeight))
	if campus {
		r.campusShelter(screen, sx, sy-dropHeight, st.Arch)
	} else {
		screen.DrawImage(img, op)
	}

	// Back-glass shield pips above shelter
	sy -= dropHeight
	if st.MaxShieldHP > 0 {
		pipW := float32(6)
		totalW := float32(st.MaxShieldHP)*(pipW+2) - 2
		startX := sx - totalW*0.5
		for p := 0; p < st.MaxShieldHP; p++ {
			px := startX + float32(p)*(pipW+2)
			c := Premul(24, 28, 48, 210)
			if p < st.ShieldHP {
				c = colGyaru
				if st.ShieldFlashTimer > 0 {
					c = color.RGBA{215, 255, 255, 255}
				}
			}
			vector.DrawFilledRect(screen, px, sy-28, pipW, 4.0, c, false)
			if p < st.ShieldHP {
				vector.DrawFilledRect(screen, px+1, sy-27.5, pipW-2, 1.2, Premul(230, 255, 255, 225), false)
			}
			vector.StrokeRect(screen, px, sy-28, pipW, 4.0, 0.8, colOutline, false)
		}
	}

	// Crisp cyan-white parry flash arc across top shelter edge on shield hit
	if st.ShieldFlashTimer > 0 {
		flashA := clampF(st.ShieldFlashTimer/0.30, 0, 1)
		cyanCol := Premul(0, 245, 212, uint8(220*flashA))
		whiteCol := Premul(240, 255, 255, uint8(250*flashA))
		const segs = 10
		const arcR = float32(22)
		for s := 0; s < segs; s++ {
			a1 := -math.Pi*0.85 + float64(s)*(math.Pi*0.70/segs)
			a2 := -math.Pi*0.85 + float64(s+1)*(math.Pi*0.70/segs)
			ax1 := sx + float32(math.Cos(a1))*arcR
			ay1 := sy - 6 + float32(math.Sin(a1))*(arcR*0.65)
			ax2 := sx + float32(math.Cos(a2))*arcR
			ay2 := sy - 6 + float32(math.Sin(a2))*(arcR*0.65)
			vector.StrokeLine(screen, ax1, ay1, ax2, ay2, 3.2, cyanCol, true)
			vector.StrokeLine(screen, ax1, ay1, ax2, ay2, 1.4, whiteCol, true)
		}
	}

	// Life timer bar under shelter if minigame is active
	if !st.Combo.Active && st.MaxLifeTimer > 0 {
		frac := clampF(st.LifeTimer/st.MaxLifeTimer, 0, 1)
		vector.DrawFilledRect(screen, sx-18, sy+24, 36, 4, color.RGBA{20, 10, 30, 210}, false)
		vector.DrawFilledRect(screen, sx-18, sy+24, 36*frac, 4, archetypeColor(st.Arch), false)
	}
}

func (r *Renderer) drawSingleGirl(screen *ebiten.Image, g *game.Girl, camX, camY float32, campus bool) {
	gx, gy := g.X-camX, g.Y-camY
	op := &ebiten.DrawImageOptions{}

	// Ground shadow
	drawContactShadow(screen, gx, gy+13, 22)

	if g.IsVIP {
		vipAura := r.sprites.Get(assets.SpriteVIPAura)
		pulse := 1.28 + 0.12*float64(math.Sin(float64(r.tick*7.0)))
		aw := float64(vipAura.Bounds().Dx())
		ah := float64(vipAura.Bounds().Dy())
		op.GeoM.Reset()
		op.GeoM.Translate(-aw*0.5, -ah*0.5)
		op.GeoM.Scale(pulse, pulse)
		op.GeoM.Translate(float64(gx), float64(gy))
		screen.DrawImage(vipAura, op)
	}

	name := StopCast(campus, int(g.Arch))
	frame := idlePose(g.AnimTimer + float32(g.ID))
	if g.VX*g.VX+g.VY*g.VY > 64 {
		frame = 3 + int(g.AnimTimer*12)%6
	}
	img := r.sprites.Cast(name, frame)
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())

	op.GeoM.Reset()
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	if g.VX < -4 {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Translate(float64(snapPixel(gx)), float64(snapPixel(gy)-3))
	if g.EnragedTimer > 0 {
		op.ColorScale.Scale(1.3, 0.6, 0.6, 1.0)
	}
	screen.DrawImage(img, op)

	if g.StunTimer > 0 {
		orbit := float32(math.Sin(float64(g.AnimTimer*8))) * 5
		vector.DrawFilledRect(screen, snapPixel(gx-orbit)-1, gy-18, 2, 2, colGold, false)
		vector.DrawFilledRect(screen, snapPixel(gx+orbit)-1, gy-21, 2, 2, actionCream, false)
	}
}

func (r *Renderer) drawSingleOfficer(screen *ebiten.Image, o *game.PoliceOfficer, camX, camY float32) {
	officerImg := r.sprites.Get(assets.SpritePoliceOfficer)
	ox, oy := o.X-camX, o.Y-camY
	vector.DrawFilledCircle(screen, ox, oy+12, 7, color.RGBA{26, 16, 37, 115}, true)

	bw := float64(officerImg.Bounds().Dx())
	bh := float64(officerImg.Bounds().Dy())
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	if o.VX < -4 {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Translate(float64(ox), float64(oy))
	if o.IsSWAT {
		op.ColorScale.Scale(0.75, 0.85, 1.35, 1.0)
	}
	screen.DrawImage(officerImg, op)
}

func (r *Renderer) drawSingleCruiser(screen *ebiten.Image, c *game.PoliceCruiser, camX, camY float32) {
	carImg := r.sprites.Get(assets.SpritePoliceCar)
	cx, cy := c.X-camX, c.Y-camY
	bw := float64(carImg.Bounds().Dx())
	bh := float64(carImg.Bounds().Dy())

	vector.DrawFilledRect(screen, cx-22, cy+4, 48, 16, colGoldenHourShadow, false)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	if c.VX < 0 {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Translate(float64(cx), float64(cy))
	screen.DrawImage(carImg, op)

	sirenCol := colRedAlert
	if int(r.tick*14)%2 == 0 {
		sirenCol = color.RGBA{60, 150, 255, 255}
	}
	vector.DrawFilledCircle(screen, cx, cy-10, 4, sirenCol, true)
}

func (r *Renderer) drawBossEntity(screen *ebiten.Image, w *game.World, camX, camY float32) {
	pose := idlePose(w.Boss.PhaseTimer)
	if w.Boss.ShootTimer < .25 || w.Boss.EnrageFlashTimer > .35 {
		pose = 3
	}
	img := r.sprites.BossFrame(int(w.Boss.Kind), pose)
	bw := float64(img.Bounds().Dx())
	bh := float64(img.Bounds().Dy())
	bx, by := w.Boss.X-camX, w.Boss.Y-camY

	// L'Amante holographic clones
	if w.Boss.Kind == game.BossLover {
		opClone := &ebiten.DrawImageOptions{}
		for _, cl := range w.Boss.Clones {
			if !cl.Active {
				continue
			}
			cx, cy := cl.X-camX, cl.Y-camY
			vector.StrokeCircle(screen, cx, cy, 20, 1.2, color.RGBA{0, 245, 212, 160}, true)
			opClone.GeoM.Reset()
			opClone.GeoM.Translate(-bw*0.5, -bh*0.5)
			opClone.GeoM.Translate(float64(cx), float64(cy))
			opClone.ColorScale.Reset()
			opClone.ColorScale.Scale(0.70, 0.95, 1.35, 0.72)
			screen.DrawImage(img, opClone)
			if int(r.tick*4)%2 == 0 {
				lbl := "ESCA?"
				lw := textPixelWidth(lbl, 1.0)
				r.drawScaledText(screen, lbl, int(cx)-lw/2, int(cy-37), 1.0, colGyaru, colOutline)
			}
		}
		vector.StrokeCircle(screen, bx, by, 26, 1.4, PremulColor(colGold, 210), true)
	}

	// La Dirigente Aziendale orbiting intern escorts
	if w.Boss.Kind == game.BossExecutive {
		escImg := r.sprites.Get(assets.SpriteGirlStudent0)
		ew := float64(escImg.Bounds().Dx())
		eh := float64(escImg.Bounds().Dy())
		opEsc := &ebiten.DrawImageOptions{}
		for _, es := range w.Boss.Escorts {
			if !es.Active {
				continue
			}
			ex, ey := es.X-camX, es.Y-camY
			vector.StrokeLine(screen, bx, by, ex, ey, 1.5, color.RGBA{255, 220, 60, 180}, true)
			vector.DrawFilledCircle(screen, ex, ey+10, 6, color.RGBA{26, 16, 37, 110}, true)
			opEsc.GeoM.Reset()
			opEsc.GeoM.Translate(-ew*0.5, -eh*0.5)
			opEsc.GeoM.Scale(0.85, 0.85)
			opEsc.GeoM.Translate(float64(ex), float64(ey))
			opEsc.ColorScale.Reset()
			opEsc.ColorScale.Scale(1.0, 0.95, 0.80, 1.0)
			screen.DrawImage(escImg, opEsc)
			vector.StrokeCircle(screen, ex, ey, 12, 1.2, colGold, true)
		}
		if escCnt := w.Boss.ActiveEscortCount(); escCnt > 0 {
			lbl := fmt.Sprintf("SCORTA x%d", escCnt)
			lw := textPixelWidth(lbl, 1.0)
			r.drawScaledText(screen, lbl, int(bx)-lw/2, int(by-47), 1.0, colGold, colOutline)
		}
	}
	if w.Boss.Kind == game.BossRector && w.Boss.MartialZTLActive {
		lbl := "SOLO PERFECT!"
		lw := textPixelWidth(lbl, 1.0)
		r.drawScaledText(screen, lbl, int(bx)-lw/2, int(by-47), 1.0, colRedAlert, colOutline)
	}

	drawContactShadow(screen, bx, by+15, 25)
	phaseGlow := clampF(w.Boss.EnrageFlashTimer/0.8, 0, 1)
	vector.StrokeCircle(screen, bx, by, 22, 1.5+phaseGlow, PremulColor(actionCoral, uint8(182+68*phaseGlow)), true)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-bw*0.5, -bh*0.5)
	lift := float32(math.Round(1 + math.Sin(float64(w.Boss.PhaseTimer*8))))
	op.GeoM.Translate(float64(snapPixel(bx)), float64(snapPixel(by)-lift))
	if phaseGlow > 0 {
		op.ColorScale.Scale(1+0.25*phaseGlow, 1-0.22*phaseGlow, 1-0.12*phaseGlow, 1)
	}
	screen.DrawImage(img, op)

	// 3-Shield Authority bar above Boss head
	segW := float32(12)
	totalW := float32(w.Boss.MaxShields)*(segW+2) - 2
	sx := bx - totalW*0.5
	sy := by - 31
	for i := 0; i < w.Boss.MaxShields; i++ {
		c := color.RGBA{45, 30, 60, 210}
		if i < w.Boss.Shields {
			c = colKawaii
		}
		vector.DrawFilledRect(screen, sx+float32(i)*(segW+2), sy, segW, 5, c, false)
		vector.StrokeRect(screen, sx+float32(i)*(segW+2), sy, segW, 5, 1, colOutline, false)
	}
}

func (r *Renderer) drawPlayerEntity(screen *ebiten.Image, w *game.World, camX, camY float32) {
	p := &w.Player
	dashImg := r.sprites.PlayerFrame(r.playerSkin, 9)
	op := &ebiten.DrawImageOptions{}
	bw := float64(dashImg.Bounds().Dx())
	bh := float64(dashImg.Bounds().Dy())
	trailColor := [...]color.RGBA{actionTeal, {255, 132, 198, 255}, {255, 216, 115, 255}, {243, 174, 103, 255}, actionCoral}
	trail := trailColor[0]
	if r.playerSkin > 0 && r.playerSkin < len(trailColor) {
		trail = trailColor[r.playerSkin]
	}
	for i := len(p.Afterimages) - 1; i >= 0; i-- {
		af := p.Afterimages[i]
		if af.Alpha <= 0.02 {
			continue
		}
		op.GeoM.Reset()
		op.GeoM.Translate(-bw*0.5, -bh*0.5)
		if af.FacingX < 0 {
			op.GeoM.Scale(-1, 1)
		}
		op.GeoM.Translate(float64(snapPixel(af.X-camX)), float64(snapPixel(af.Y-camY)-3))
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(PremulColor(trail, uint8(168*af.Alpha)))
		screen.DrawImage(dashImg, op)
	}
	op.ColorScale.Reset()

	px, py := p.X-camX, p.Y-camY
	facing := p.FacingX
	frame := idlePose(p.AnimTimer)
	switch {
	case p.DashTimer > 0 || p.AnimState == game.AnimDash:
		if p.DashTimer > 0 {
			drawDashStreak(screen, px, py, p.DashDirX, p.DashDirY, clampF(p.DashTimer/0.16, 0, 1), trail)
		}
		if p.DashDirX != 0 {
			facing = p.DashDirX
		}
		frame = 9
	case p.ThrowAnimTimer > 0 || p.AnimState == game.AnimThrow:
		if p.ThrowFacingX != 0 {
			facing = p.ThrowFacingX
		}
		frame = 10
	case p.AnimState == game.AnimRun:
		frame = 3 + int(p.AnimTimer*16)%6
	}
	img := r.sprites.PlayerFrame(r.playerSkin, frame)
	drawContactShadow(screen, px, py+13, 21)

	op.GeoM.Reset()
	op.GeoM.Translate(-float64(img.Bounds().Dx())*0.5, -float64(img.Bounds().Dy())*0.5)
	if facing < 0 {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Translate(float64(snapPixel(px)), float64(snapPixel(py)-3))
	op.ColorScale.Reset()
	if p.InvulnTimer > 0 && p.DashTimer <= 0 {
		pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*35)))
		op.ColorScale.ScaleAlpha(0.55 + 0.45*pulse)
	}
	screen.DrawImage(img, op)

	// Tiny honest hitbox dot in bullet-hell center
	vector.DrawFilledCircle(screen, px, py+2, 2.2, colGyaru, true)
}

func (r *Renderer) drawBusSlipstreams(screen *ebiten.Image, w *game.World, camX, camY float32) {
	for _, sl := range w.Slipstreams {
		if sl.Life <= 0 || sl.MaxLife <= 0 {
			continue
		}
		alpha := clampF(sl.Life/sl.MaxLife, 0, 1)
		x1, x2 := max(0, sl.X1-camX), min(game.ScreenWidth, sl.X2-camX)
		y := snapPixel(sl.Y - camY)
		if x2-x1 <= 2 || y < -20 || y > game.ScreenHeight+20 {
			continue
		}
		vector.DrawFilledRect(screen, x1, y-16, x2-x1, 32, PremulColor(actionTeal, uint8(31*alpha)), false)
		for _, edge := range [...]float32{y - 16, y + 15} {
			vector.DrawFilledRect(screen, x1, edge, x2-x1, 1, PremulColor(actionTeal, uint8(114*alpha)), false)
		}
		// Advance the lane dashes in world space so they remain stable as the camera moves.
		phase := float32(math.Mod(float64(r.tick*140-camX), 48))
		for x := x1 + phase - 48; x < x2; x += 48 {
			start, end := max(x1, snapPixel(x)), min(x2, snapPixel(x)+13)
			if end > start {
				vector.DrawFilledRect(screen, start, y, end-start, 1, PremulColor(actionCream, uint8(103*alpha)), false)
			}
		}
	}
}

func (r *Renderer) drawBuses(screen *ebiten.Image, w *game.World, camX, camY float32) {
	busKey := assets.SpriteBusNeon
	trail, tail := actionTeal, actionCoral
	if r.busSkin == 1 {
		busKey = assets.SpriteBusGold
		trail = color.RGBA{255, 210, 133, 255}
		tail = color.RGBA{244, 130, 60, 255}
	}
	busImg := r.sprites.Get(busKey)
	bw := float64(busImg.Bounds().Dx())
	bh := float64(busImg.Bounds().Dy())
	op := &ebiten.DrawImageOptions{}

	for _, b := range w.Buses {
		if !b.Active {
			continue
		}
		bx, by := snapPixel(b.X-camX), snapPixel(b.Y-camY)
		if b.PortalOut > 0 {
			r.portalBus(screen, busImg, b, camX, by)
			continue
		}
		if bx < -115 || bx > game.ScreenWidth+188 || by < -27 || by > game.ScreenHeight+27 {
			continue
		}
		drawContactShadow(screen, bx, by+17, 81)

		r.drawAdditiveBeam(screen, bx+55, by+8, 64, 12, actionCream, 0.24)
		r.drawAdditiveBeam(screen, bx-59, by+11, 75, 10, tail, 0.17)
		for i := 0; i < 5; i++ {
			y := by - 10 + float32(i)*5
			phase := float32(math.Mod(float64(b.X*0.8+float32(i*23)), 50))
			end := bx - 42 - snapPixel(phase)*0.7
			vector.DrawFilledRect(screen, end-18-float32(i)*3, y, 18+float32(i)*3, 1, PremulColor(trail, uint8(70+i*23)), false)
		}

		op.GeoM.Reset()
		op.GeoM.Translate(-bw*0.5, -bh*0.5)
		lift := math.Round(0.5 + math.Sin(float64(b.X*0.06))*0.5)
		for g := 2; g >= 1; g-- {
			op.GeoM.Reset()
			op.GeoM.Translate(-bw*0.5, -bh*0.5)
			op.GeoM.Translate(float64(bx)-float64(g*14), float64(by)-lift)
			op.ColorScale.Reset()
			op.ColorScale.Scale(float32(trail.R)/255.0, float32(trail.G)/255.0, float32(trail.B)/255.0, 0.24/float32(g))
			screen.DrawImage(busImg, op)
		}
		op.GeoM.Reset()
		op.GeoM.Translate(-bw*0.5, -bh*0.5)
		op.GeoM.Translate(float64(bx), float64(by)-lift)
		op.ColorScale.Reset()
		if w.Player.Y-b.Y < 24 && w.Player.Y-b.Y > -24 && w.Player.X-b.X < 58 && w.Player.X-b.X > -58 {
			op.ColorScale.ScaleAlpha(.6)
		}
		screen.DrawImage(busImg, op)
	}
}

func (r *Renderer) drawBullets(screen *ebiten.Image, w *game.World, camX, camY float32) {
	op := &ebiten.DrawImageOptions{}
	for i := 0; i < w.Bullets.Count; i++ {
		b := &w.Bullets.Items[i]
		bx, by := b.X-camX, b.Y-camY
		if bx < -20 || bx > game.ScreenWidth+20 || by < -20 || by > game.ScreenHeight+20 {
			continue
		}

		var key string
		var trailCol color.RGBA
		if w.IsCampus() {
			switch b.Kind {
			case game.BulletRazor:
				vector.DrawFilledCircle(screen, bx, by, 7.5, runInk, false)
				emblem(screen, campusMarks[0], bx-6, by-6, 1, runLilac)
				continue
			case game.BulletProtractor:
				campusBall(screen, bx, by, 6)
				continue
			case game.BulletTear:
				vector.DrawFilledCircle(screen, bx, by, 7.5, runInk, false)
				emblem(screen, campusMarks[2], bx-6, by-6, 1, runPink)
				continue
			case game.BulletFlash:
				vector.DrawFilledCircle(screen, bx, by, 6.5, runInk, false)
				vector.DrawFilledCircle(screen, bx, by, 5, runTeal, false)
				vector.DrawFilledCircle(screen, bx, by, 3, pigment(0x4470a4), false)
				vector.DrawFilledCircle(screen, bx-2, by-2, 2, runCream, false)
				continue
			}
		}
		hasTrail := false
		switch b.Kind {
		case game.BulletRazor:
			key = assets.SpriteBulletRazor
			trailCol, hasTrail = color.RGBA{224, 82, 180, 255}, true
		case game.BulletProtractor:
			key = assets.SpriteBulletProtractor
			trailCol, hasTrail = color.RGBA{255, 225, 70, 255}, true
		case game.BulletTear:
			key = assets.SpriteBulletTear
		case game.BulletFlash:
			key = assets.SpriteBulletFlash
		case game.BulletPolice:
			key = assets.SpriteBulletPolice
			trailCol, hasTrail = color.RGBA{255, 70, 95, 255}, true
		case game.BulletCiabatta:
			key = assets.SpriteBulletCiabatta
			trailCol, hasTrail = color.RGBA{255, 145, 75, 255}, true
		case game.BulletLipstick:
			key = assets.SpriteBulletLipstick
			trailCol, hasTrail = color.RGBA{255, 52, 148, 255}, true
		case game.BulletContract:
			key = assets.SpriteBulletContract
		case game.BulletSeal:
			key = assets.SpriteBulletSeal
			trailCol, hasTrail = color.RGBA{255, 215, 70, 255}, true
		default:
			key = assets.SpriteBulletPolice
		}
		if hasTrail {
			spdSq := b.VX*b.VX + b.VY*b.VY
			if spdSq > 1600 {
				inv := float32(1.0 / math.Sqrt(float64(spdSq)))
				tx, ty := -b.VX*inv, -b.VY*inv
				vector.StrokeLine(screen, bx, by, bx+tx*7, by+ty*7, 2.0, PremulColor(trailCol, 130), true)
				vector.StrokeLine(screen, bx+tx*6, by+ty*6, bx+tx*12, by+ty*12, 1.0, PremulColor(actionCream, 85), true)
			}
		}
		img := r.sprites.Get(key)
		bw := float64(img.Bounds().Dx())
		bh := float64(img.Bounds().Dy())

		op.GeoM.Reset()
		op.GeoM.Translate(-bw*0.5, -bh*0.5)
		if b.Kind == game.BulletCiabatta || b.Kind == game.BulletRazor || b.Kind == game.BulletLipstick || b.Kind == game.BulletContract {
			op.GeoM.Rotate(float64(b.Age * 9.0))
		}
		if b.Kind == game.BulletCiabatta {
			op.GeoM.Scale(1.25, 1.25)
		}
		op.GeoM.Translate(float64(bx), float64(by))
		screen.DrawImage(img, op)
	}
}

func (r *Renderer) drawHeliSpotlight(screen *ebiten.Image, w *game.World, camX, camY float32) {
	if w.Police.Stars < 5 || !w.Police.Heli.Active {
		return
	}
	hx, hy := w.Police.Heli.X-camX, w.Police.Heli.Y-camY
	if w.IsCampus() {
		for i := -3; i <= 3; i++ {
			u := float32(i) * 25
			vector.StrokeLine(screen, hx+u+118, -30, hx+u, hy, 21, Premul(255, 244, 183, 45), false)
		}
	}
	vector.DrawFilledCircle(screen, hx, hy, w.Police.Heli.Radius, Premul(255, 250, 180, 48), true)
	vector.StrokeCircle(screen, hx, hy, w.Police.Heli.Radius, 2.0, Premul(255, 50, 80, 210), true)
	r.drawScaledText(screen, "ELICOTTERO 5*", int(hx)-38, int(hy)-int(w.Police.Heli.Radius)-14, 1.0, colRedAlert, colOutline)
}

// drawPlayerHealthBar renders a sleek diegetic HP capsule (heart badge + segmented pips)
// and contextual cyan Chronos micro-bar right beneath Alfredo's feet.
func (r *Renderer) drawPlayerHealthBar(screen *ebiten.Image, w *game.World, camX, camY float32) {
	p := &w.Player
	// Skip when Alfredo is offscreen (e.g., Title screen backdrop where Player.X < 0)
	if p.X < 0 || p.Y < 0 || p.MaxHP <= 0 {
		return
	}
	px, py := p.X-camX, p.Y-camY
	if px < -40 || px > game.ScreenWidth+40 || py < -40 || py > game.ScreenHeight+40 {
		return
	}

	maxHP := p.MaxHP
	if maxHP > 12 {
		maxHP = 12
	}
	pipsAreaW := float32(34)
	if maxHP > 6 {
		pipsAreaW = float32(34 + (maxHP-6)*4)
		if pipsAreaW > 46 {
			pipsAreaW = 46
		}
	}
	const (
		leftPad  = float32(11)
		rightPad = float32(3)
		capH     = float32(7)
		pipGap   = float32(1.2)
	)
	capW := leftPad + pipsAreaW + rightPad
	barX, barY := meterPosition(w, px, py, capW)

	hitFlash := p.InvulnTimer > 0.85
	healFlash := p.HealFlashTimer > 0
	lowHP := p.HP <= 2
	urgentPulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*12.0)))
	healPulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*16.0)))

	// Sleek dark-glass capsule backdrop & status-reactive border
	borderCol := Premul(145, 130, 185, 200)
	if hitFlash {
		borderCol = color.RGBA{255, 255, 255, 255}
	} else if healFlash {
		borderCol = color.RGBA{78, 255, 186, 255}
	} else if lowHP {
		borderCol = Premul(255, 45, 75, uint8(180+75*urgentPulse))
	}

	vector.DrawFilledRect(screen, barX+1, barY+1, capW, capH, Premul(8, 4, 16, 175), false)
	vector.DrawFilledRect(screen, barX, barY, capW, capH, Premul(14, 10, 26, 220), false)
	vector.StrokeRect(screen, barX, barY, capW, capH, 1.0, borderCol, false)

	// Tiny heart badge on left edge (icon_heart_full.png scaled 0.75x -> 9x9)
	heartImg := r.sprites.Get(assets.SpriteIconHeartFull)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(0.75, 0.75)
	op.GeoM.Translate(float64(barX+1), float64(barY-1))
	if healFlash {
		op.ColorScale.Scale(0.75, 1.35, 1.0, 1.0)
	} else if hitFlash {
		op.ColorScale.Scale(1.4, 1.4, 1.4, 1.0)
	}
	screen.DrawImage(heartImg, op)

	// Segmented health pips
	totalGap := pipGap * float32(maxHP-1)
	pipW := (pipsAreaW - totalGap) / float32(maxHP)
	if pipW < 2.2 {
		pipW = 2.2
	}
	pipH := float32(4.2)
	pipY := barY + 1.4
	for i := 0; i < maxHP; i++ {
		x0 := barX + leftPad + float32(i)*(pipW+pipGap)
		if i*p.MaxHP < p.HP*maxHP {
			pipCol := color.RGBA{255, 64, 108, 255} // Glowing ruby/coral
			if hitFlash {
				pipCol = color.RGBA{255, 255, 255, 255}
			} else if healFlash {
				pipCol = color.RGBA{
					R: uint8(72 + 55*healPulse),
					G: 255,
					B: uint8(176 + 45*healPulse),
					A: 255,
				}
			} else if lowHP {
				pipCol = color.RGBA{
					R: 255,
					G: uint8(28 + 56*urgentPulse),
					B: uint8(52 + 34*urgentPulse),
					A: 255,
				}
			}
			vector.DrawFilledRect(screen, x0, pipY, pipW, pipH, pipCol, false)
			// Crisp glossy top highlight on active pip
			vector.DrawFilledRect(screen, x0, pipY, pipW, 1.1, Premul(255, 224, 236, 145), false)
		} else {
			// Dim plum for lost HP
			vector.DrawFilledRect(screen, x0, pipY, pipW, pipH, Premul(52, 32, 66, 205), false)
		}
	}

	// Sleek 2px cyan Chronos micro-bar right beneath HP capsule ONLY when active or recharging
	if p.ChronosActive || p.ChronosMeter < p.ChronosMax-1.0 {
		chrFrac := clampF(p.ChronosMeter/p.ChronosMax, 0, 1)
		cX := barX + 2
		cY := barY + capH + 1.5
		cW := capW - 4
		vector.DrawFilledRect(screen, cX, cY, cW, 2.2, Premul(14, 20, 38, 205), false)
		chrCol := colGyaru
		if p.ChronosActive {
			chrCol = color.RGBA{135, 255, 240, 255}
		}
		vector.DrawFilledRect(screen, cX, cY, cW*chrFrac, 2.2, chrCol, false)
	}

	r.drawPlayerStatusIndicators(screen, w, px, py)
}

func (r *Renderer) drawPlayerStatusIndicators(screen *ebiten.Image, w *game.World, px, py float32) {
	p := &w.Player
	pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*14.0)))

	// 3 small spinning gold stars orbiting Alfredo's head when stunned
	if p.StunTimer > 0 {
		orbitY := py - 18
		for k := 0; k < 3; k++ {
			ang := float64(r.tick*7.0) + float64(k)*(2.0*math.Pi/3.0)
			sx := px + float32(math.Cos(ang))*11.0
			sy := orbitY + float32(math.Sin(ang))*3.5
			drawStarIcon(screen, sx, sy, 2.6, colGold)
		}
	}

	type statusBadge struct {
		label     string
		bgCol     color.RGBA
		borderCol color.RGBA
		txtCol    color.RGBA
	}
	var badges [4]statusBadge
	n := 0

	if p.StunTimer > 0 {
		bdr := colGold
		if int(r.tick*10)%2 == 0 {
			bdr = colRedAlert
		}
		badges[n] = statusBadge{
			label:     "STORDITO!",
			bgCol:     Premul(56, 16, 24, 232),
			borderCol: bdr,
			txtCol:    colGold,
		}
		n++
	}
	if p.GroundedTimer > 0 {
		remSec := math.Ceil(float64(p.GroundedTimer))
		if remSec < 1 {
			remSec = 1
		}
		badges[n] = statusBadge{
			label:     fmt.Sprintf("PUNIZIONE -1 STOP %.0fs", remSec),
			bgCol:     Premul(64, 10, 24, 236),
			borderCol: Premul(255, 45, 75, uint8(190+65*pulse)),
			txtCol:    color.RGBA{255, 200, 212, 255},
		}
		n++
	}
	if p.SlowTimer > 0 {
		bdr := colStudent
		if int(r.tick*8)%2 == 0 {
			bdr = colRedAlert
		}
		badges[n] = statusBadge{
			label:     "RALLENTATO",
			bgCol:     Premul(18, 28, 62, 232),
			borderCol: bdr,
			txtCol:    color.RGBA{165, 218, 255, 255},
		}
		n++
	}
	if p.SlipstreamTimer > 0 {
		bdr := colGyaru
		if int(r.tick*10)%2 == 0 {
			bdr = colGold
		}
		badges[n] = statusBadge{
			label:     "SCIA +45%",
			bgCol:     Premul(10, 44, 54, 232),
			borderCol: bdr,
			txtCol:    colGold,
		}
		n++
	}

	if n == 0 {
		return
	}

	areas := r.actionAreas(w)
	by := py - 34
	if p.StunTimer > 0 {
		by = py - 38
	}
	for i := 0; i < n; i++ {
		b := badges[i]
		bw := float32(textPixelWidth(b.label, 1.0) + 10)
		bx := clampF(px-bw*0.5, 4, game.ScreenWidth-bw-4)
		ry := min(by, game.ScreenHeight-65)
		for ry >= w.StopSafeTopY() && areas.overlaps(image.Rect(int(bx), int(ry), int(bx+bw), int(ry)+14)) {
			ry -= 15
		}
		if ry < w.StopSafeTopY() {
			break
		}
		by = ry
		drawPillBadge(screen, bx, ry, bw, 13, b.bgCol, b.borderCol)
		r.drawTextColored(screen, b.label, int(bx+5), int(ry-1), b.txtCol)
		by -= 15
	}
}

func (r *Renderer) drawAimAndRange(screen *ebiten.Image, w *game.World, camX, camY float32) {
	if st := w.FocusedStop(); st != nil && st.PlayerInside && actionPanelHeight(st) > 0 {
		return // Mouse clicks act on the active minigame or boarding combo here.
	}
	fb := w.EvaluateAim(r.aimX, r.aimY)
	spec := game.GetArchetypeSpec(w.Player.SelectedStopArch)
	maxRange := spec.ThrowRange * w.Player.EffectiveRangeMult()
	px, py := w.Player.X-camX, w.Player.Y-camY
	sx, sy := fb.ClampedX-camX, fb.ClampedY-camY
	ac := archetypeColor(w.Player.SelectedStopArch)

	// When out of stop charges or at max active stops, draw a clear blocked/loading indicator directly
	// on the crosshair (radial recharge ring + countdown, or padlock + MAX indicator when slots are full),
	// while still showing the Mouse-LMB recall pill if hovering over an active stop for Stop Recall.
	if !w.Player.CanThrowStop(w.ActiveStopCount()) {
		showingRecall := false
		for i := range w.Stops {
			st := &w.Stops[i]
			if r.PadActive || !st.Active || st.BusRushTriggered || st.Combo.Active {
				continue
			}
			dx := fb.ClampedX - st.X
			dy := fb.ClampedY - st.Y
			if dx*dx+dy*dy <= 44.0*44.0 {
				lbl := "CLIC PER RICHIAMO"
				bw := float32(len(lbl)*6 + 22)
				badgeX, badgeY := aimBadgePosition(w, sx, sy, camX, camY, bw)
				if badgeY < 0 {
					break
				}
				drawPillBadge(screen, badgeX, badgeY, bw, 17, Premul(18, 42, 54, 225), colGyaru)
				r.drawMouseLMBIcon(screen, badgeX+3, badgeY+2, 0.80)
				r.drawScaledText(screen, lbl, int(badgeX+18), int(badgeY+1), 1.0, colGyaru, colOutline)
				showingRecall = true
				break
			}
		}

		// Inner precision dot/cross so aiming stays legible even while blocked
		muted := PremulColor(ac, 150)
		vector.StrokeLine(screen, sx-4, sy, sx+4, sy, 1.1, muted, false)
		vector.StrokeLine(screen, sx, sy-4, sx, sy+4, 1.1, muted, false)

		if w.Player.StopCooldownTimer > 0 {
			effCD := w.Player.EffectiveStopCooldown()
			if effCD < 0.5 {
				effCD = 0.5
			}
			readyFrac := clampF(1.0-w.Player.StopCooldownTimer/effCD, 0, 1)
			const ringR = float32(11.5)
			const arcSteps = 24

			// Backdrop & dark track circle
			vector.StrokeCircle(screen, sx, sy, ringR, 3.0, Premul(14, 10, 24, 195), true)
			vector.StrokeCircle(screen, sx, sy, ringR, 1.6, Premul(95, 90, 130, 185), true)

			// Clockwise recharge progress arc
			arcCol := colGold
			if readyFrac >= 0.80 {
				arcCol = colGyaru
			}
			filledSteps := int(float32(arcSteps) * readyFrac)
			if filledSteps < 1 && readyFrac > 0.02 {
				filledSteps = 1
			}
			startAng := float32(-math.Pi / 2)
			stepAng := float32(2*math.Pi) / float32(arcSteps)
			for s := 0; s < filledSteps; s++ {
				a0 := startAng + float32(s)*stepAng
				a1 := startAng + float32(s+1)*stepAng
				if s == filledSteps-1 {
					endAng := startAng + float32(2*math.Pi)*readyFrac
					if endAng > a0 {
						a1 = endAng
					}
				}
				x0 := sx + float32(math.Cos(float64(a0)))*ringR
				y0 := sy + float32(math.Sin(float64(a0)))*ringR
				x1 := sx + float32(math.Cos(float64(a1)))*ringR
				y1 := sy + float32(math.Sin(float64(a1)))*ringR
				vector.StrokeLine(screen, x0, y0, x1, y1, 2.2, arcCol, true)
			}
			if readyFrac > 0.01 {
				tipAng := startAng + float32(2*math.Pi)*readyFrac
				tx := sx + float32(math.Cos(float64(tipAng)))*ringR
				ty := sy + float32(math.Sin(float64(tipAng)))*ringR
				vector.DrawFilledCircle(screen, tx, ty, 1.8, color.RGBA{255, 255, 255, 245}, true)
			}

			if !showingRecall {
				cdText := fmt.Sprintf("%.1fs", w.Player.StopCooldownTimer)
				bw := float32(len(cdText)*6 + 8)
				bx, by := aimBadgePosition(w, sx, sy, camX, camY, bw)
				if by < 0 {
					return
				}
				drawPillBadge(screen, bx, by, bw, 15, Premul(20, 14, 34, 215), arcCol)
				r.drawTextColored(screen, cdText, int(bx+4), int(by+1), arcCol)
			}
		} else {
			// Max active stops reached: draw locked ring + mini padlock + MAX X/Y badge
			lockCol := colRedAlert
			vector.StrokeCircle(screen, sx, sy, 10.5, 1.6, PremulColor(lockCol, 210), true)

			// Mini padlock at upper-right of crosshair
			lx, ly := sx+7, sy-11
			vector.StrokeLine(screen, lx+1.5, ly-3, lx+1.5, ly, 1.2, lockCol, false)
			vector.StrokeLine(screen, lx+1.5, ly-3, lx+4.5, ly-3, 1.2, lockCol, false)
			vector.StrokeLine(screen, lx+4.5, ly-3, lx+4.5, ly, 1.2, lockCol, false)
			vector.DrawFilledRect(screen, lx, ly, 6, 5, Premul(34, 12, 24, 235), false)
			vector.StrokeRect(screen, lx, ly, 6, 5, 1.1, lockCol, false)

			if !showingRecall {
				maxText := fmt.Sprintf("MAX %d/%d", w.ActiveStopCount(), w.Player.EffectiveMaxStops())
				bw := float32(len(maxText)*6 + 8)
				bx, by := aimBadgePosition(w, sx, sy, camX, camY, bw)
				if by < 0 {
					return
				}
				drawPillBadge(screen, bx, by, bw, 15, Premul(36, 12, 24, 220), lockCol)
				r.drawTextColored(screen, maxText, int(bx+4), int(by+1), lockCol)
			}
		}
		return
	}

	pulse := float32(0.5 + 0.5*math.Sin(float64(r.tick*8.0)))

	vector.StrokeCircle(screen, px, py, maxRange, 1.0, PremulColor(ac, 65), true)
	vector.StrokeLine(screen, px, py, sx, sy, 1.0, PremulColor(ac, 75), true)

	if r.Calm {
		pulse = .5
	}
	for _, idx := range fb.Targets[:fb.Seats] {
		g := &w.Girls[idx]
		x, y := g.X-camX, g.Y-camY
		ink := runCream
		if g.Arch == w.Player.SelectedStopArch {
			ink = runGold
			drawHeartIcon(screen, x, y-22-pulse*2, runPink, true)
		}
		vector.StrokeLine(screen, sx, sy, x, y, 1, PremulColor(ink, 140), false)
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				bx, by := x+dx*15, y+dy*15
				for _, width := range []float32{4, 2} {
					c := ink
					if width == 4 {
						c = runInk
					}
					vector.StrokeLine(screen, bx, by, bx-dx*6, by, width, c, false)
					vector.StrokeLine(screen, bx, by, bx, by-dy*6, width, c, false)
				}
			}
		}
	}
	if fb.IncludesBoss {
		bx, by := w.Boss.X-camX, w.Boss.Y-camY
		vector.StrokeLine(screen, sx, sy, bx, by, 2, colKawaii, true)
		vector.StrokeCircle(screen, bx, by, 22+2*pulse, 2, colGold, true)
	}

	retCol := ac
	ringAlpha := uint8(148)
	fillAlpha := uint8(10)
	if fb.InBusBay {
		retCol = colGreenNeon
		fillAlpha = 14
	}
	if fb.InZTL {
		retCol = actionCoral
		ringAlpha = 184
		fillAlpha = 16
	}
	if fb.IsPerfectDrop {
		retCol = color.RGBA{255, 211, 131, 255}
		ringAlpha = 198
		fillAlpha = 14
	}

	strokeCol := PremulColor(retCol, ringAlpha)
	vector.DrawFilledCircle(screen, sx, sy, fb.PreviewRadius, PremulColor(retCol, fillAlpha), true)
	vector.StrokeCircle(screen, sx, sy, fb.PreviewRadius, 1.25, strokeCol, true)
	vector.StrokeCircle(screen, sx, sy, 8+1.5*pulse, 1.5, strokeCol, true)
	vector.StrokeLine(screen, sx-12, sy, sx+12, sy, 1.2, strokeCol, false)
	vector.StrokeLine(screen, sx, sy-12, sx, sy+12, 1.2, strokeCol, false)
	if fb.IsPerfectDrop {
		const cb = float32(16)
		const ct = float32(5)
		vector.StrokeLine(screen, sx-cb, sy-cb, sx-cb+ct, sy-cb, 1.8, colGold, false)
		vector.StrokeLine(screen, sx-cb, sy-cb, sx-cb, sy-cb+ct, 1.8, colGold, false)
		vector.StrokeLine(screen, sx+cb, sy-cb, sx+cb-ct, sy-cb, 1.8, colGold, false)
		vector.StrokeLine(screen, sx+cb, sy-cb, sx+cb, sy-cb+ct, 1.8, colGold, false)
		vector.StrokeLine(screen, sx-cb, sy+cb, sx-cb+ct, sy+cb, 1.8, colGold, false)
		vector.StrokeLine(screen, sx-cb, sy+cb, sx-cb, sy+cb-ct, 1.8, colGold, false)
		vector.StrokeLine(screen, sx+cb, sy+cb, sx+cb-ct, sy+cb, 1.8, colGold, false)
		vector.StrokeLine(screen, sx+cb, sy+cb, sx+cb, sy+cb-ct, 1.8, colGold, false)
	}

	if w.TutorialMode && !w.TutThrewStop && !fb.IsPerfectDrop {
		return
	}
	label := ""
	ink := runCream
	n := fb.Seats
	if fb.IncludesBoss {
		n++
	}
	switch {
	case fb.Decoy:
		label = "COPIA!"
		ink = runCoral
	case w.CanDirect(w.Player.SelectedStopArch, fb.Matches > 0, fb.IncludesBoss):
		label = "DIRETTO"
		ink = runTeal
	case fb.IsPerfectDrop:
		label = "PERFECT"
		ink = runGold
	case fb.Matches > 0:
		label = "INTESA"
		ink = runTeal
	case fb.InZTL:
		label = "ZTL 3x"
		ink = runCoral
		if w.IsCampus() {
			label = "AULA 3x"
		}
		if fb.InBusBay {
			label = "4x"
		}
	case fb.InBusBay:
		label = "AREA BUS"
		ink = runTeal
	case n > 0:
		label = "PRESA"
	default:
		return
	}
	if n > 0 {
		label += fmt.Sprintf(" x%d", n)
	}
	risk := !w.TutorialMode && !fb.Decoy && (fb.InZTL || fb.RidersVIP > 0 || w.Boss.Active && w.Boss.Kind == game.BossRector && !fb.IsPerfectDrop)
	bw := float32(textPixelWidth(label, 1) + 12)
	if risk {
		bw += 17
	}
	bx, by := aimBadgePosition(w, sx, sy, camX, camY, bw)
	if by < 0 {
		return
	}
	drawPillBadge(screen, bx, by, bw, 16, Premul(28, 13, 39, 236), ink)
	r.drawTextColored(screen, label, int(bx+6), int(by+1), ink)
	if risk {
		r.DrawSpriteIcon(screen, assets.SpriteIconStarWanted, bx+bw-18, by+1, 1)
	}

}

// Keep the aim label clear of actors even when pointing at a crowd.
func aimBadgePosition(w *game.World, sx, sy, cx, cy, width float32) (float32, float32) {
	// Reserve space for the largest HP capsule (60px), Chronos and a 5px gutter.
	px, py := w.Player.X-cx, w.Player.Y-cy
	top := w.StopSafeTopY()
	for _, delta := range [...][2]float32{{23, -12}, {-width - 23, -12}, {-width / 2, -48}, {-width / 2, 32}, {23, -48}, {-width - 23, -48}} {
		x, y := sx+delta[0], sy+delta[1]
		if x < 3 || x+width > game.ScreenWidth-4 || y < top || y > 290 {
			continue
		}
		if px > x-35 && px < x+width+35 && py > y-30 && py < y+43 {
			continue
		}
		covered := func(a, b float32) bool { return a-cx > x-22 && a-cx < x+width+22 && b-cy > y-21 && b-cy < y+43 }
		if w.Boss.Active && covered(w.Boss.X, w.Boss.Y) {
			continue
		}
		free := true
		for i := range w.Girls {
			if covered(w.Girls[i].X, w.Girls[i].Y) {
				free = false
				break
			}
		}
		if free {
			return x, y
		}
	}
	return -1, -1
}

func (r *Renderer) drawMouseCompass(screen *ebiten.Image, w *game.World, activeDir, targetDir int) {
	cx, cy := w.DirectionOrigin()
	keys := compassKeys(w)
	if cx == w.Player.X-w.CameraX && cy == w.Player.Y-w.CameraY {
		// Short diagonal notches mark sector boundaries without covering Alfredo.
		for _, dx := range []float32{-1, 1} {
			for _, dy := range []float32{-1, 1} {
				vector.StrokeLine(screen, cx+dx*24, cy+dy*24, cx+dx*31, cy+dy*31, 2, Premul(34, 12, 54, 190), false)
				vector.StrokeLine(screen, cx+dx*24, cy+dy*24, cx+dx*31, cy+dy*31, 1, PremulColor(runCream, 195), false)
			}
		}
	}
	for dir, key := range keys {
		ax, ay := key.x, key.y
		isHover, isTarget := dir == activeDir, dir == targetDir
		bg := Premul(22, 18, 42, 238)
		bdr := Premul(110, 125, 165, 160)
		fg := color.RGBA{187, 195, 222, 255}
		boxR := min(key.r, 10)

		if isTarget {
			bg = runGold
			bdr = runCream
			fg = runInk
			boxR = key.r
		}
		if isHover {
			// Electric gold-cyan live hover highlight!
			bg = color.RGBA{0, 85, 94, 255}
			bdr = runTeal
			fg = runCream
			if isTarget {
				bg, fg = runTeal, runInk
			}
			boxR = key.r
		}

		vector.DrawFilledRect(screen, ax-boxR, ay-boxR, boxR*2, boxR*2, bg, false)
		vector.StrokeRect(screen, ax-boxR, ay-boxR, boxR*2, boxR*2, 1.3, bdr, false)
		drawArrowIcon(screen, ax, ay, dir, fg)
	}
}

func actionPanelHeight(st *game.BusStop) float32 {
	switch {
	case st.Minigame.Completed && st.Combo.Active && !st.Combo.Completed:
		return 44
	case st.Minigame.Completed:
		return 0
	case st.Arch == game.ArchStudent:
		return 60
	case st.Arch == game.ArchEmo:
		return 70
	default:
		return 78
	}
}

// Use the same screen-space origin for the sequence, arrows and popup exclusion.
// A wider gap in directional phases leaves the entire lower arrow visible.
func (r *Renderer) placedStopPanel(w *game.World, st *game.BusStop) game.Rect {
	h := actionPanelHeight(st)
	if h == 0 {
		return game.Rect{}
	}
	cx, cy := w.DirectionOrigin()
	cx, cy = snapPixel(cx), snapPixel(cy)
	gap := float32(32)
	if st.Combo.Active || st.Arch == game.ArchStudent {
		gap = 60
	}
	const width = float32(148)
	top, bottom := w.StopSafeTopY()+5, float32(game.ScreenHeight-54)
	box := game.Rect{W: width, H: h}
	if !r.sidePanel {
		box.X = clampF(cx-width/2, 8, game.ScreenWidth-width-8)
		below, above := cy+gap, cy-gap-h
		// Once the panel flips, avoid jumping back and forth during the same catch.
		if above >= top && (below+h > bottom || (st.ID != 0 && r.aboveStopID == st.ID)) {
			r.aboveStopID = st.ID
			box.Y = above
			return box
		}
		if below+h <= bottom {
			r.aboveStopID = 0
			box.Y = below
			return box
		}
	}
	// At a narrow vertical clearance, keep the panel beside the compass.
	left := r.panelLeft
	if cx < width+gap+8 {
		left = false
	}
	if cx > game.ScreenWidth-width-gap-8 {
		left = true
	}
	box.Y = clampF(cy-h/2, top, bottom-h)
	if left {
		box.X = cx - gap - width
		if r.sidePanel {
			box.X = min(24, box.X)
		}
	} else {
		box.X = cx + gap
		if r.sidePanel {
			box.X = max(game.ScreenWidth-width-28, box.X)
		}
	}
	return box
}

func (r *Renderer) drawDiegeticStopUI(screen *ebiten.Image, w *game.World, camX, camY float32) {
	st := w.FocusedStop()
	if st == nil {
		return
	}
	ac := archetypeColor(st.Arch)
	panel := r.placedStopPanel(w, st)
	px, py, panelW, panelH := panel.X, panel.Y, panel.W, panel.H
	if !st.PlayerInside {
		// No directions are accepted outside. Use that space for the way back,
		// keeping the active countdown in the same place.
		angle := math.Atan2(float64(st.Y-w.Player.Y), float64(st.X-w.Player.X))
		dx, dy := float32(math.Cos(angle)), float32(math.Sin(angle))
		x, y := w.Player.X-camX, w.Player.Y-camY
		for _, sign := range []float32{-1, 1} {
			x1, y1 := x+dx*21+sign*dy*8, y+dy*21-sign*dx*8
			vector.StrokeLine(screen, x1, y1, x+32*dx, y+32*dy, 6, runInk, false)
			vector.StrokeLine(screen, x1, y1, x+32*dx, y+32*dy, 3, runCoral, false)
		}
		panel.Y += (panel.H - 38) / 2
		panel.H = 38
		drawRunPanel(screen, panel, runPlum, runCoral)
		drawWarningIcon(screen, px+15, panel.Y+13, runCoral)
		r.drawTextColored(screen, "TORNA NEL CERCHIO!", int(px+29), int(panel.Y+5), runCream)
		left, total := st.LifeTimer, st.MaxLifeTimer
		if st.Combo.Active {
			left, total = st.Combo.Timer, st.Combo.MaxTimer
		}
		drawRunMeter(screen, px+8, panel.Y+24, panelW-16, 7, left/max(.01, total), runCoral)
		return
	}
	// Only mark incoming danger on the rim, leaving the glyphs clear.
	defer r.drawIncomingMarks(screen, w, panel, camX, camY)
	if st.Minigame.Completed && st.Combo.Active && !st.Combo.Completed {
		hoverDir := r.mouseHoverDir
		targetDir := game.ActionNone
		if st.Combo.ComboIndex >= 0 && st.Combo.ComboIndex < len(st.Combo.Sequence) {
			targetDir = st.Combo.Sequence[st.Combo.ComboIndex]
		}

		drawBoardingSequence(screen, panel, &st.Combo, hoverDir)
		r.drawMouseCompass(screen, w, hoverDir, targetDir)
		return
	}

	// One-button minigames and the directional university route.
	if !st.Minigame.Completed {
		if st.Arch == game.ArchStudent {
			hoverDir := r.mouseHoverDir
			DrawPixelFrame(screen, panel, runPlum, ac)
			r.drawUniRoute(screen, px, py, &st.Minigame)
			r.drawMouseCompass(screen, w, hoverDir, game.ActionNone)
			return
		}

		drawStopPanel(screen, px, py, panelW, panelH, ac)

		switch st.Arch {
		case game.ArchEmo:
			r.drawMouseLMBIcon(screen, px+8, py+3, 1.0)
			label, tint := r.controlHint("CLIC A TEMPO", "[A] SUL VERDE"), actionCream
			if st.Minigame.CueTime > 0 {
				label = st.Minigame.Cue
				tint = runCoral
				if label == "A TEMPO!" {
					tint = runTeal
				}
			}
			r.drawTextColored(screen, label, int(px+28), int(py+4), tint)

			barX, barY, barW, barH := px+10, py+26, panelW-20, float32(15)
			innerX, innerY, innerW, innerH := barX+1, barY+1, barW-2, barH-2
			vector.DrawFilledRect(screen, innerX, innerY, innerW, innerH, Premul(24, 14, 42, 190), false)
			swW := float32(math.Round(float64(innerW * st.Minigame.BeatWindow * 2)))
			swLeft := float32(math.Round(float64(innerX + (innerW-swW)*0.5)))
			vector.DrawFilledRect(screen, swLeft, innerY, swW, innerH, Premul(45, 238, 170, 190), false)
			vector.StrokeRect(screen, barX+0.5, barY+0.5, barW-1, barH-1, 1.0, PremulColor(ac, 180), false)
			nx := float32(math.Round(float64(clampF(innerX+st.Minigame.BeatCursor*innerW-1.5, innerX, innerX+innerW-3))))
			vector.DrawFilledRect(screen, nx-2, barY-2, 7, barH+4, Premul(255, 87, 144, 115), false)
			vector.DrawFilledRect(screen, nx, barY-2, 3, barH+4, actionCream, false)

			inSweet := math.Abs(float64(st.Minigame.BeatCursor-0.5)) <= float64(st.Minigame.BeatWindow)
			progX, progY, progW, progH := px+10, py+52, panelW-20, float32(10)
			vector.DrawFilledRect(screen, progX+1, progY+1, progW-2, progH-2, Premul(20, 14, 34, 180), false)
			pW := float32(math.Round(float64((progW - 2) * clampF(st.Minigame.Progress, 0, 1))))
			vector.DrawFilledRect(screen, progX+1, progY+1, pW, progH-2, colGreenNeon, false)
			bdr := ac
			if inSweet {
				bdr = colGold
			}
			vector.StrokeRect(screen, progX+0.5, progY+0.5, progW-1, progH-1, 1.2, bdr, false)

		case game.ArchKawaii:
			r.drawMouseLMBIcon(screen, px+7, py+3, 1.0)
			label, tint := r.controlHint("TIENI PREMUTO", "TIENI PREMUTO A"), actionCream
			if st.Minigame.CueTime > 0 {
				label = st.Minigame.Cue
				tint = runGold
			}
			r.drawTextColored(screen, label, int(px+26), int(py+4), tint)

			cx, cy := px+panelW*0.5, py+48
			vector.StrokeCircle(screen, cx, cy, 17, 3.5, Premul(60, 28, 52, 195), true)
			steps := int(st.Minigame.Progress * 20)
			for s := 0; s < steps; s++ {
				a1 := -math.Pi/2 + float64(s)*(2*math.Pi/20)
				a2 := -math.Pi/2 + float64(s+1)*(2*math.Pi/20)
				vector.StrokeLine(
					screen,
					cx+float32(math.Cos(a1)*17), cy+float32(math.Sin(a1)*17),
					cx+float32(math.Cos(a2)*17), cy+float32(math.Sin(a2)*17),
					3.5, colKawaii, true,
				)
			}
			for _, side := range []float32{-1, 1} {
				bob := float32(0)
				if !r.Calm {
					bob = float32(math.Sin(float64(r.tick*12))) * 3 * side
				}
				drawHeartIcon(screen, cx+side*40, cy+bob, runPink, st.Minigame.DanceCooldown > 0)
				if st.Minigame.CueTime > 0 {
					drawStarIcon(screen, cx+side*30, cy-11, 4, runGold)
				}
			}
			value := fmt.Sprintf("%d%%", int(st.Minigame.Progress*100))
			r.drawTextColored(screen, value, int(cx)-textPixelWidth(value, 1)/2, int(cy)-7, actionCream)

		case game.ArchGyaru:
			r.drawMouseLMBIcon(screen, px+10, py+3, 1.0)
			r.drawTextColored(screen, r.controlHint("PREMI E RILASCIA", "PREMI E RILASCIA A"), int(px+30), int(py+4), actionCream)

			barX, barY, barW, barH := px+18, py+24, float32(16), float32(46)
			innerX, innerY, innerW, innerH := barX+1, barY+1, barW-2, barH-2
			vector.DrawFilledRect(screen, innerX, innerY, innerW, innerH, Premul(22, 28, 44, 195), false)
			swH := float32(math.Round(float64(innerH * st.Minigame.SweetSpotSize)))
			swCenterY := innerY + (1.0-st.Minigame.SweetSpotPos)*innerH
			swTop := float32(math.Round(float64(clampF(swCenterY-swH*0.5, innerY, innerY+innerH-swH))))
			vector.DrawFilledRect(screen, innerX, swTop, innerW, swH, Premul(46, 235, 130, 210), false)
			vector.StrokeRect(screen, barX+0.5, barY+0.5, barW-1, barH-1, 1.0, PremulColor(ac, 200), false)
			curTop := float32(math.Round(float64(clampF(innerY+(1.0-st.Minigame.BarCursor)*innerH-2, innerY, innerY+innerH-4))))
			vector.DrawFilledRect(screen, barX-2, curTop, barW+4, 4, colGold, false)

			progX, progW := px+46, float32(10)
			vector.DrawFilledRect(screen, progX+1, innerY, progW-2, innerH, Premul(18, 24, 38, 185), false)
			pH := float32(math.Round(float64(innerH * clampF(st.Minigame.Progress, 0, 1))))
			vector.DrawFilledRect(screen, progX+1, innerY+innerH-pH, progW-2, pH, colGyaru, false)
			vector.StrokeRect(screen, progX+0.5, barY+0.5, progW-1, barH-1, 1.0, ac, false)

			hint, dir := "PREMI", game.ActionUp
			if st.Minigame.BarCursor+st.Minigame.BarVel*.21 >= st.Minigame.SweetSpotPos {
				hint = "LASCIA"
				dir = game.ActionDown
			}
			r.drawTextColored(screen, hint, int(px+70), int(py+31), actionTeal)
			drawArrowIcon(screen, px+119, py+38, dir, runCream)
			r.drawScaledText(screen, fmt.Sprintf("%d%%", int(st.Minigame.Progress*100)), int(px+73), int(py+46), 1.5, actionCream, color.Transparent)
		}
	}
}

func (r *Renderer) drawIncomingMarks(d *ebiten.Image, w *game.World, box game.Rect, camX, camY float32) {
	for i := 0; i < w.Bullets.Count; i++ {
		b := &w.Bullets.Items[i]
		dx, dy := w.Player.X-b.X, w.Player.Y-b.Y
		if dx*b.VX+dy*b.VY <= 0 {
			continue
		}
		cross := dx*b.VY - dy*b.VX
		margin := b.Radius + 16
		if cross*cross > margin*margin*(b.VX*b.VX+b.VY*b.VY) {
			continue
		}
		if x, y, ok := panelExit(box, b.X-camX, b.Y-camY, b.VX, b.VY); ok {
			vector.DrawFilledRect(d, x-3, y-3, 6, 6, runInk, false)
			vector.DrawFilledRect(d, x-2, y-2, 4, 4, runCoral, false)
			vector.DrawFilledRect(d, x-1, y-1, 2, 2, runCream, false)
		}
	}
}

func (r *Renderer) drawPopups(screen *ebiten.Image, w *game.World, camX, camY float32) {
	var shown [10]image.Rectangle
	areas := r.actionAreas(w)
	shown[0], shown[1] = areas.panel, areas.focus
	count := 2
	// Keep popups off the player even when the compass is clamped near an edge.
	x, y := int(w.Player.X-camX), int(w.Player.Y-camY)
	shown[count] = image.Rect(x-20, y-25, x+20, y+24)
	count++
	limit := len(shown)
	if !areas.panel.Empty() {
		limit = count + 2
	}
	top := int(w.StopSafeTopY()) + 3
	for i := len(w.Popups) - 1; i >= 0 && count < limit; i-- {
		p := w.Popups[i]
		if !areas.panel.Empty() && (p.Kind == 3 || p.Text == "PERFECT DROP!") {
			continue
		}
		x, y := int(p.X-camX), int(p.Y-camY)
		if x < -16 || x > game.ScreenWidth+16 || y < top-12 || y >= game.ScreenHeight-53 {
			continue
		}
		var c color.RGBA
		switch p.Kind {
		case 1:
			c = actionTeal
			if p.Text == "PERFECT DROP!" {
				c = color.RGBA{255, 211, 131, 255}
			}
		case 2:
			c = actionCoral
		case 3:
			c = color.RGBA{172, 238, 145, 255}
		case 4:
			c = color.RGBA{255, 173, 195, 255}
		default:
			c = actionCream
		}
		txt := sanitizePopupText(p.Text)
		width := textPixelWidth(txt, 1)
		x = min(max(x-width/2, 5), game.ScreenWidth-width-5)
		y = min(max(y, top), game.ScreenHeight-66)
		var rect image.Rectangle
		for y >= top {
			rect = image.Rect(x-4, y, x+width+4, y+15)
			nextY := y
			for _, previous := range shown[:count] {
				if rect.Overlaps(previous) {
					nextY = min(nextY, previous.Min.Y-16)
				}
			}
			if nextY == y {
				break
			}
			y = nextY
		}
		if y < top {
			continue
		}
		shown[count] = rect
		count++
		fade := uint8(255 * clampF(p.Life/0.22, 0, 1))
		vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y+1), float32(rect.Dx()), 14, PremulColor(runInk, uint8(int(fade)*4/5)), false)
		r.drawScaledText(screen, txt, x, rect.Min.Y, 1, PremulColor(c, fade), PremulColor(colOutline, fade))
	}
}

func sanitizePopupText(s string) string {
	s = strings.ReplaceAll(s, "★", "*")
	s = strings.ReplaceAll(s, "🚏 ", "")
	s = strings.ReplaceAll(s, "🚏", "")
	return s
}

func (r *Renderer) drawAtmosphereOverlays(screen *ebiten.Image, w *game.World) {
	if w.Boss.Active {
		// Subtle top/bottom/side theatrical bars framing the Boss Arena Spotlight without darkening center.
		rim := Premul(20, 8, 32, 72)
		vector.DrawFilledRect(screen, 0, 0, game.ScreenWidth, 10, rim, false)
		vector.DrawFilledRect(screen, 0, game.ScreenHeight-10, game.ScreenWidth, 10, rim, false)
		vector.StrokeRect(screen, 1, 1, game.ScreenWidth-2, game.ScreenHeight-2, 2, Premul(255, 42, 133, 85), false)
	}
	if w.StreakCount >= 5 {
		pulse := float32(0.55 + 0.45*math.Sin(float64(r.tick*10.0)))
		vector.StrokeRect(screen, 1.5, 1.5, game.ScreenWidth-3, game.ScreenHeight-3, 3, Premul(255, 220, 90, uint8(95*pulse)), false)
	}
	if w.Police.Stars >= 3 {
		siren := float32(0.5 + 0.5*math.Sin(float64(r.tick*11.0)))
		strength := float32(0.35)
		if w.Police.Stars >= 5 {
			strength = 0.72
		}
		redA := uint8(60 * strength * siren)
		blueA := uint8(60 * strength * (1.0 - siren))
		vector.DrawFilledRect(screen, 0, 0, 12, game.ScreenHeight, Premul(255, 45, 75, redA), false)
		vector.DrawFilledRect(screen, game.ScreenWidth-12, 0, 12, game.ScreenHeight, Premul(65, 165, 255, blueA), false)
	}
	if w.Player.ChronosActive || w.BulletFreezeTimer > 0 {
		vector.StrokeRect(screen, 2, 2, game.ScreenWidth-4, game.ScreenHeight-4, 4, Premul(0, 245, 212, 150), false)
		vector.DrawFilledRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, Premul(45, 20, 105, 40), false)
	}
	if !r.Calm && r.damageFlashTimer > 0 {
		df := clampF(r.damageFlashTimer/0.28, 0, 1)
		vector.StrokeRect(screen, 2, 2, game.ScreenWidth-4, game.ScreenHeight-4, 6, Premul(255, 45, 75, uint8(170*df)), false)
	}
}

func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func idlePose(t float32) int {
	if int(t*12)%43 == 42 {
		return 2
	}
	return int(t*2) % 2
}
