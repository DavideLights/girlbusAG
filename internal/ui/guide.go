package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"girlbusAG/assets"
	"girlbusAG/internal/game"
	"girlbusAG/internal/render"
)

var (
	guideLilac = color.RGBA{216, 172, 246, 255}
	guideSky   = color.RGBA{144, 199, 245, 255}
)

func (m *Manager) drawTutorial(dst *ebiten.Image, r *render.Renderer, mx, my float32, campus bool) {
	screenShade(dst, 186)
	menuBoard(dst, 24, 14, 592, 330, menuGold)
	m.icon(dst, homeGuide, 51, 30, .75)
	menuHeading(dst, r, "Tutorial", 75, 16)
	if m.ReturnScene == SceneTitle {
		key := "[P]"
		if r.PadActive {
			key = "[Y]"
		}
		r.DrawTextColored(dst, "CAMBIA "+key, 242, 23, menuGold)
		for i := 0; i < 2; i++ {
			b := guideLineRect(i)
			active := m.guideLine == i
			bg, fg := menuSurface, menuCream
			if active {
				bg, fg = mapCards[i].accent, menuInk
			} else if m.usingPointer && b.Contains(mx, my) {
				bg = menuRaised
			}
			fill(dst, b.X, b.Y, b.W, b.H, bg)
			label := fmt.Sprintf("%02d  %s", i+1, mapCards[i].name)
			r.DrawScaledText(dst, label, int(b.X+b.W/2)-render.TextPixelWidth(label, 1)/2, int(b.Y+3), 1, fg, color.Transparent)
		}
	} else {
		i := 0
		if campus {
			i = 1
		}
		menuChip(dst, r, fmt.Sprintf("%02d  %s", i+1, mapCards[i].name), 392, 22, 130, mapCards[i].accent)
		menuChip(dst, r, fmt.Sprintf("%d / 4", m.TutorialTab+1), 543, 22, 59, menuGold)
	}
	tabs := [...]string{"FERMATE E BASI", "MINIGIOCHI", "SLOT E SHOP", "CURE E BOSS"}
	tabAccents := [...]color.RGBA{menuTeal, guideLilac, menuGold, menuCoral}
	for i, label := range tabs {
		rect := tutorialTabRect(i)
		bg, fg := menuSurface, menuMuted
		accent := tabAccents[i]
		if m.TutorialTab == i {
			bg, fg = accent, menuInk
		} else if m.usingPointer && rect.Contains(mx, my) {
			bg, fg = menuRaised, accent
		}
		fill(dst, rect.X, rect.Y, rect.W, rect.H, bg)
		if m.TutorialTab == i && m.SelectedIdx == 0 {
			fill(dst, rect.X, rect.Y+rect.H-2, rect.W, 2, menuCream)
		} else if m.TutorialTab != i {
			fill(dst, rect.X, rect.Y+rect.H-2, rect.W, 1, render.PremulColor(accent, 130))
		}
		if fg == menuInk {
			x := int(rect.X + (rect.W-float32(render.TextPixelWidth(label, 1)))/2)
			r.DrawScaledText(dst, label, x, int(rect.Y+3), 1, fg, color.Transparent)
		} else {
			centerText(dst, r, label, rect.X, rect.Y+3, rect.W, fg)
		}
	}

	switch m.TutorialTab {
	case 0:
		m.drawTutorialTabStops(dst, r, campus)
	case 1:
		m.drawTutorialTabMinigames(dst, r, campus)
	case 2:
		m.drawTutorialTabSlotsShop(dst, r)
	case 3:
		m.drawTutorialTabSurvivalBoss(dst, r, campus)
	}
	practice, back := "PROVA SUL CAMPO", "HOME [ESC]"
	if campus {
		practice = "PROVE LIBERE"
	}
	if m.ReturnScene != SceneTitle {
		practice = "RIPRENDI"
	}
	if m.ReturnScene == ScenePaused {
		back = "PAUSA [ESC]"
	}
	if m.ReturnScene == ScenePlaying {
		back = "CHIUDI [ESC]"
	}
	type guideButton struct {
		rect  game.Rect
		label string
		focus int
	}
	for _, b := range [...]guideButton{
		{tutorialPrevRect(), "< PREC", -1},
		{tutorialNextRect(), "SUCC >", -1},
		{tutorialPracticeRect(), practice, 1},
		{tutorialBackRect(), back, 2},
	} {
		style := m.buttonStyle(b.focus, b.rect, mx, my)
		style.primary = b.focus == 1
		drawMenuButton(dst, r, b.rect, b.label, style)
		if b.focus == 1 {
			m.icon(dst, homePlay, b.rect.X+14, b.rect.Y+14, .5)
		}
	}
	pageHint := "A / D pagina"
	if r.PadActive {
		pageHint = "DX / SX pagina"
	}
	r.DrawTextColored(dst, pageHint, 220, 305, menuMuted)
}

func guideCard(dst *ebiten.Image, x, y, w, h float32, accent color.RGBA) {
	fill(dst, x+2, y+2, w, h, menuInk)
	fill(dst, x, y, w, h, menuSurface)
	fill(dst, x, y+1, w, min(h-1, 23), render.PremulColor(accent, 22))
	fill(dst, x, y, w, 1, menuRule)
	fill(dst, x, y, 26, 2, accent)
}

func guideLineRect(i int) game.Rect { return game.Rect{X: 318 + float32(i)*144, Y: 19, W: 139, H: 23} }
func (m *Manager) drawTutorialTabStops(dst *ebiten.Image, r *render.Renderer, campus bool) {
	guideCard(dst, 38, 80, 564, 40, menuGold)
	for i := 0; i < 4; i++ {
		r.DrawStopFace(dst, campus, i, 60+float32(i*34), 99, 1)
	}
	r.DrawTextColored(dst, "Scegli il ritratto con 1-4 o RB e mira al personaggio.", 191, 84, menuGold)
	r.DrawTextColored(dst, "Se combaciano ottieni un bonus. Ogni linea ha 4 boss.", 191, 100, menuCream)
	guideCard(dst, 38, 127, 245, 165, menuTeal)
	r.DrawTextColored(dst, "COMANDI", 50, 130, menuTeal)
	controls := [...]struct{ key, pad, label string }{
		{r.MovementKeys(), "Stick SX", "Muoviti"},
		{"Clic SX", "RT", "Lancia la fermata"},
		{r.Keys[4], "A", "Scatta"},
		{"1 - 4", "RB", "Cambia fermata"},
		{"Shift", "LT", "Rallenta il tempo"},
		{r.Keys[8], "X", "Interagisci"},
	}
	for i, control := range controls {
		key := control.key
		if r.PadActive {
			key = control.pad
		}
		y := float32(151 + i*23)
		r.DrawKeycap(dst, key, 49, y, 61, 19, menuPanel, menuTeal, false)
		r.DrawTextColored(dst, control.label, 121, int(y+2), menuCream)
	}
	steps := [3][2]string{{"1   Lancia la fermata", "Clic sul bersaglio o stick DX e RT."}, {"2   Entra nel cerchio", "Completa il minigioco del ritratto."}, {"3   Chiama il bus", "Ripeti le quattro frecce in ordine."}}
	if campus {
		steps[1][1] = "Il tempo si ferma durante la prova."
		steps[2] = [2]string{"3   Apri i portali", "60%, con Esaminatrice 75%."}
	}
	for i, step := range steps {
		y := float32(127 + i*57)
		tint := []color.RGBA{guideLilac, menuTeal, menuGold}[i]
		guideCard(dst, 291, y, 311, 51, tint)
		fill(dst, 296, y+4, 48, 43, menuInk)
		switch i {
		case 0:
			drawPortrait(dst, r.Sprites().Cast(render.StopCast(campus, 0), 0), 320, float64(y+25), 1)
		case 1:
			drawPortrait(dst, r.Sprites().PlayerFrame(0, 0), 320, float64(y+25), 1)
		case 2:
			drawSpriteIconCentered(dst, r, assets.SpriteBusNeon, 320, y+26, .5)
		}
		r.DrawTextColored(dst, step[0], 353, int(y+5), tint)
		r.DrawTextColored(dst, step[1], 353, int(y+27), menuCream)
	}
}

func guideCardRect(i int) game.Rect {
	return game.Rect{X: float32(38 + i%2*286), Y: float32(80 + i/2*80), W: 278, H: 74}
}
func (m *Manager) drawTutorialTabMinigames(dst *ebiten.Image, r *render.Renderer, campus bool) {
	cards := [4][3]string{
		{"Emo", "Premi quando la linea bianca", "attraversa il verde."},
		{"Studentessa", "Segui le caselle fino alla", "bandiera verde nella griglia."},
		{"Kawaii", "Resta nel cerchio e tieni", "premuto per ballare."},
		{"Gyaru", "Premi e rilascia per tenere", "la barra nel verde."},
	}
	hint := [3]string{"COMBO FINALE", "Ripeti la sequenza con le frecce, IJKL o i tasti del controller.", "Con il mouse clicca nei quattro settori attorno ad Alfredo."}
	if campus {
		cards = [4][3]string{
			{"Musicista", "Suona quando la nota tocca", "la linea. Clic, frecce o X A Y B."},
			{"Pallavolista", "Premi nel cerchio per bagher,", "alzata e schiacciata. Clic o A."},
			{"Professoressa", "Ricalca i puntini. Alza la penna", "tra i tratti. A++ dal 98%."},
			{"Bidello", "Premi per spruzzare e trascina", "il panno su tutte le macchie."},
		}
		hint = [3]string{"PENNA E PANNO", "Trascina con il clic sinistro oppure usa movimento + I o stick SX + A.", "Intesa dal 90%? Cambia ritratto e fai intesa entro 8 s per il bus diretto."}
	}
	for i, card := range cards {
		b := guideCardRect(i)
		x, y := b.X, b.Y
		tint := []color.RGBA{guideLilac, guideSky, menuCoral, menuTeal}[i]
		guideCard(dst, x, y, b.W, b.H, tint)
		if m.ReturnScene == SceneTitle {
			if m.usingPointer && b.Contains(m.pointerX, m.pointerY) {
				fill(dst, x, y, b.W, b.H, render.PremulColor(tint, 48))
			}
			m.icon(dst, homePlay, x+222, y+15, .5)
			r.DrawTextColored(dst, "PROVA", int(x+234), int(y+8), menuTeal)
		}
		drawTutorialIconBadge(dst, x+8, y+9, 44, 56, tint)
		drawPortrait(dst, r.Sprites().Cast(render.StopCast(campus, i), portraitFrame(m.titleTime+i*29)), float64(x+30), float64(y+37), 1)
		r.DrawTextColored(dst, fmt.Sprintf("%d   %s", i+1, card[0]), int(x+60), int(y+8), tint)
		r.DrawTextColored(dst, card[1], int(x+60), int(y+28), menuCream)
		r.DrawTextColored(dst, card[2], int(x+60), int(y+45), menuCream)
	}
	guideCard(dst, 38, 242, 564, 50, menuGold)
	m.icon(dst, homeControls, 66, 267, 1)
	for i, s := range hint {
		r.DrawTextColored(dst, s, 94, 243+i*15, []color.RGBA{menuGold, menuCream, menuTeal}[i])
	}
}

func (m *Manager) drawTutorialTabSlotsShop(dst *ebiten.Image, r *render.Renderer) {
	prompt := "Avvicinati e premi " + r.Keys[8]
	if r.PadActive {
		prompt = "Avvicinati e premi X"
	}
	// Left Card: Rizz-Slots 777
	guideCard(dst, 38, 80, 278, 212, menuGold)

	drawTutorialIconBadge(dst, 46, 88, 38, 38, menuGold)
	drawSpriteIconCentered(dst, r, assets.SpritePropSlotMachine, 65, 107, 1.0)
	r.DrawScaledText(dst, "RIZZ-SLOTS 777", 92, 91, 1, menuGold, render.ColOutline)
	r.DrawTextColored(dst, prompt, 92, 108, menuTeal)

	type iconRow struct {
		icon string
		head string
		desc string
		col  color.RGBA
	}
	slotRows := [4]iconRow{
		{assets.SpriteIconSlot777, "JACKPOT 777", "Vita al massimo e $250", menuGold},
		{assets.SpriteIconSlotHeart, "CUORI", "Cura istantanea", menuCoral},
		{assets.SpriteIconSlotCash, "CONTANTI", "Premio in denaro", menuTeal},
		{assets.SpriteIconSlotSiren, "SIRENA", "+$110 e +1 stella Polizia", menuCoral},
	}
	for i, row := range slotRows {
		ry := float32(134 + i*38)
		drawTutorialIconBadge(dst, 48, ry, 28, 28, row.col)
		drawSpriteIconCentered(dst, r, row.icon, 62, ry+14, 1.0)
		r.DrawTextColored(dst, row.head, 84, int(ry+1), row.col)
		r.DrawTextColored(dst, row.desc, 84, int(ry+14), menuCream)
	}

	// Right Card: Neon Vending Machine
	guideCard(dst, 324, 80, 278, 212, menuTeal)

	drawTutorialIconBadge(dst, 332, 88, 38, 38, menuTeal)
	drawSpriteIconCentered(dst, r, assets.SpriteShopVending, 351, 107, 1.0)
	r.DrawScaledText(dst, "DISTRIBUTORE NEON", 378, 91, 1, menuTeal, render.ColOutline)
	r.DrawTextColored(dst, prompt, 378, 108, menuGold)

	shopRows := [4]iconRow{
		{assets.SpriteIconShopEspresso, "ESPRESSO", "+2 HP e ricarica Chronos", menuGold},
		{assets.SpriteIconShopBribe, "TANGENTE", "-2 stelle Polizia", menuTeal},
		{assets.SpriteIconShopRelic, "RELIQUIE", "Bonus passivi unici", guideLilac},
		{assets.SpriteIconShopCrate, "CASSA UPGRADE", "Potenziamento extra", menuTeal},
	}
	for i, row := range shopRows {
		ry := float32(134 + i*38)
		drawTutorialIconBadge(dst, 334, ry, 28, 28, row.col)
		drawSpriteIconCentered(dst, r, row.icon, 348, ry+14, 1)
		r.DrawTextColored(dst, row.head, 370, int(ry+1), row.col)
		r.DrawTextColored(dst, row.desc, 370, int(ry+14), menuCream)
	}
}

func (m *Manager) drawTutorialTabSurvivalBoss(dst *ebiten.Image, r *render.Renderer, campus bool) {
	// Row 1: HP & Espresso Heals
	guideCard(dst, 38, 80, 564, 64, menuTeal)
	drawTutorialIconBadge(dst, 46, 88, 62, 48, menuTeal)
	drawSpriteIconCentered(dst, r, assets.SpriteIconHeartFull, 63, 112, 1)
	drawSpriteIconCentered(dst, r, assets.SpriteIconPickupHeal, 90, 112, 1)

	r.DrawScaledText(dst, "VITA & CURE ESPRESSO", 118, 86, 1, menuTeal, render.ColOutline)
	r.DrawTextColored(dst, "Tieni d'occhio la vita di Alfredo durante la corsa.", 118, 104, menuCream)
	r.DrawTextColored(dst, "Raccogli le cure sulla mappa e quelle lasciate dai boss.", 118, 119, menuTeal)

	// Row 2: Police Stars (1* - 5*)
	guideCard(dst, 38, 154, 564, 64, menuGold)
	drawTutorialIconBadge(dst, 46, 162, 62, 48, menuGold)
	drawSpriteIconCentered(dst, r, assets.SpriteIconStarWanted, 60, 190, 1)
	drawSpriteIconCentered(dst, r, assets.SpriteIconStarWanted, 77, 178, 1)
	drawSpriteIconCentered(dst, r, assets.SpriteIconStarWanted, 94, 190, 1)

	name, tip := "POLIZIA", "Le ZTL e i bersagli VIP aumentano le stelle di ricerca."
	if campus {
		name = "VIGILANZA"
		tip = "Le zone riservate e i bersagli VIP attirano la vigilanza."
	}
	r.DrawScaledText(dst, name+"  /  1-5 STELLE", 118, 160, 1, menuGold, render.ColOutline)
	r.DrawTextColored(dst, tip, 118, 178, menuCream)
	r.DrawTextColored(dst, "Più pericolo e moltiplicatore fino a 3.5x XP e 4x Cash.", 118, 193, menuGold)

	// Row 3: Gatekeeper Bosses (3 Shields) - Core Win Objective
	guideCard(dst, 38, 228, 564, 64, menuCoral)
	drawTutorialIconBadge(dst, 46, 236, 62, 48, menuCoral)
	drawSpriteIconCentered(dst, r, assets.SpriteBossMom, 77, 260, 1)

	r.DrawScaledText(dst, "SUPERA I QUATTRO BOSS", 118, 234, 1, menuCoral, render.ColOutline)
	r.DrawTextColored(dst, "Aggancia ogni Boss 3 volte con una Fermata per rompere i 3 scudi.", 118, 252, menuCream)
	r.DrawTextColored(dst, "Batti i 4 boss della run. Per la Boss Rush, batti tutti e 6 i boss.", 118, 267, menuGold)
}

func drawTutorialIconBadge(dst *ebiten.Image, x, y, w, h float32, border color.RGBA) {
	fill(dst, x, y, w, h, menuInk)
	fill(dst, x, y+h-1, w, 1, render.PremulColor(border, 175))
}

func drawSpriteIconCentered(dst *ebiten.Image, r *render.Renderer, spriteKey string, cx, cy, scale float32) {
	if r == nil || r.Sprites() == nil {
		return
	}
	img := r.Sprites().Get(spriteKey)
	if img == nil {
		return
	}
	b := img.Bounds()
	w := float32(b.Dx()) * scale
	h := float32(b.Dy()) * scale
	r.DrawSpriteIcon(dst, spriteKey, cx-w*0.5, cy-h*0.5, scale)
}
