package render

import (
	"fmt"
	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
	"math"
)

func slab(d *ebiten.Image, x, y, w, h float32, c color.Color) {
	vector.DrawFilledRect(d, x+3, y, w-6, h, c, false)
	vector.DrawFilledRect(d, x+1, y+1, 2, h-2, c, false)
	vector.DrawFilledRect(d, x+w-3, y+1, 2, h-2, c, false)
	vector.DrawFilledRect(d, x, y+3, 1, h-6, c, false)
	vector.DrawFilledRect(d, x+w-1, y+3, 1, h-6, c, false)
}
func (r *Renderer) campusTrial(d *ebiten.Image, t *game.CampusTrial) {
	accent := campusInk[t.Kind]
	shade := uint8(171)
	if t.Kind == game.Caretaker {
		shade = 65
	}
	vector.DrawFilledRect(d, 0, 0, 640, 360, Premul(20, 11, 38, shade), false)
	title := [4]string{"Concerto lampo", "Tre tocchi", "Bella copia", "Una passata e via!"}[t.Kind]
	prompt := [4]string{"Clicca la corsia quando la nota tocca la linea.", "Un clic per tocco quando il cerchio è verde.", "Tieni premuto e ricalca la parola.", "Premi per spruzzare e trascina per pulire."}[t.Kind]
	keys := [4]string{"Frecce / IJKL", "Clic / Freccia", "Mouse", "Mouse"}[t.Kind]
	if r.PadActive || t.Virtual {
		keys = [4]string{"X A Y B", "Premi A", "Stick SX + A", "Stick SX + A"}[t.Kind]
		prompt = [4]string{"Suona la nota quando tocca la linea.", "Premi una volta per ogni cerchio verde.", "Muovi la penna e tieni premuto per scrivere.", "Tieni premuto e muovi il panno."}[t.Kind]
		if t.Virtual && !r.PadActive {
			keys = "Movimento + I"
		}
	}
	switch t.Kind {
	case game.Musician:
		r.drawConcert(d, t)
	case game.Volleyball:
		r.drawRally(d, t)
	case game.Lecturer:
		r.drawNotebook(d, t)
	case game.Caretaker:
		r.drawGlass(d, t)
	}
	slab(d, 84, 17, 472, 56, runInk)
	slab(d, 86, 19, 468, 52, runPlum)
	slab(d, 90, 22, 47, 45, accent)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(94, 24)
	pose := idlePose(max(0, t.Elapsed))
	if t.ResultTime > 0 && t.Percent < t.Pass {
		pose = 2
	}
	if t.ResultTime > 0 && t.Percent >= t.Pass && !r.Calm {
		pose = 6
		op.GeoM.Translate(0, -4*math.Sin(float64(t.ResultTime)*math.Pi/.72))
	}
	d.DrawImage(r.sprites.Cast(campusCast[t.Kind], pose), &op)
	r.drawTextColored(d, game.CampusNames[t.Kind], 148, 21, accent)
	if t.Affinity {
		r.drawTextColored(d, "+ INTESA", 244, 21, runGold)
	}
	r.drawScaledText(d, title, 147, 35, 2, runCream, runInk)
	r.drawTextColored(d, fmt.Sprintf("MIN %d%%", t.Pass), 479, 21, runMuted)
	pc := fmt.Sprintf("%d%%", t.Percent)
	if t.Percent >= t.Pass {
		accent = runTeal
	}
	r.drawScaledText(d, pc, 534-textPixelWidth(pc, 2), 35, 2, accent, runInk)
	slab(d, 84, 289, 472, 55, runInk)
	rem := max(0, t.Duration-max(0, t.Elapsed))
	tint := accent
	if rem < .75 {
		tint = runCoral
	}
	drawRunMeter(d, 98, 299, 390, 7, rem/t.Duration, tint)
	r.drawTextColored(d, fmt.Sprintf("%.1f s", rem), 500, 294, tint)
	if t.ResultTime > 0 {
		prompt = "Prova riuscita!  Arriva la navetta."
		keys = "A BORDO"
		if t.Lab {
			prompt = "Prova completata!"
			keys = "OTTIMO"
		}
		if t.Percent < t.Pass {
			prompt = "Riprova con la prossima fermata."
			if t.Lab {
				prompt = "Scegli una scheda e riprova."
			}
			keys = "RIPROVA"
			accent = runCoral
		}
	} else if t.Flash > 0 {
		keys = t.Feedback
		if keys == "MISS" || keys == "PRESTO" {
			accent = runCoral
		}
	}
	r.drawTextColored(d, prompt, 99, 315, runCream)
	r.drawTextColored(d, keys, 538-textPixelWidth(keys, 1), 315, accent)
	if t.ResultTime > 0 && t.Kind != game.Lecturer {
		word := "BRAVO!"
		if t.Percent == 100 {
			word = [4]string{"BIS!", "PUNTO!", "", "BRILLA!"}[t.Kind]
		}
		if t.Percent < t.Pass {
			word = "RIPROVA"
		}
		slab(d, 230, 152, 180, 51, runInk)
		r.drawScaledText(d, word, 320-textPixelWidth(word, 2)/2, 161, 2, accent, runInk)
		if t.Percent >= 95 {
			drawStarIcon(d, 249, 177, 7, runGold)
			drawStarIcon(d, 390, 177, 7, runGold)
		}
	}
}

func (r *Renderer) drawConcert(d *ebiten.Image, t *game.CampusTrial) {
	slab(d, 84, 80, 472, 200, runInk)
	colors := [4]color.RGBA{runLilac, runPink, runSky, runTeal}
	// Spotlights beneath the stage rig.
	for j := 0; j < 4; j++ {
		x := float32(193 + j*84)
		c := colors[(3-j+4)%4]
		tilt := float32(math.Sin(float64(t.Elapsed)*3+float64(j)*2)) * .18
		if r.Calm {
			tilt = 0
		}
		for k := 0; k < 28; k++ {
			v := float32(k)
			vector.DrawFilledRect(d, x-7-v*1.2+tilt*v*4, 89+v*4, 14+v*2.4, 4, PremulColor(c, uint8(32-k)), false)
		}
		slab(d, x-12, 82, 24, 7, runFace)
		vector.DrawFilledRect(d, x-8, 87, 16, 3, c, false)
	}
	// Speaker stacks pulse with the phrase.
	for _, x := range []float32{118, 522} {
		for i := 0; i < 2; i++ {
			y := float32(125 + i*87)
			vector.DrawFilledCircle(d, x, y, 23, runFace, false)
			vector.StrokeCircle(d, x, y, 19, 2, runLine, false)
			vector.DrawFilledCircle(d, x, y, 13, runInk, false)
			vector.DrawFilledCircle(d, x, y, 7+5*t.Flash, colors[i+1], false)
		}
		for i := 0; i < 8; i++ {
			h := float32(6) + float32(math.Sin(float64(t.Elapsed)*12+float64(i*4)))*5
			if r.Calm {
				h = 6
			}
			vector.DrawFilledRect(d, x-18+float32(i*5), 266-h, 3, h, colors[i%4], false)
		}
	}
	for j, dir := range []int{game.ActionLeft, game.ActionDown, game.ActionUp, game.ActionRight} {
		x := float32(194 + j*84)
		c := colors[dir]
		vector.DrawFilledRect(d, x-40, 85, 80, 190, PremulColor(c, 36), false)
		vector.DrawFilledRect(d, x-40, 224-153*t.Window(), 80, 306*t.Window(), PremulColor(c, 40), false)
		vector.DrawFilledRect(d, x-40, 222, 80, 4, c, false)
		drawArrowIcon(d, x, 260, dir, runCream)
		if r.PadActive {
			r.drawTextColored(d, []string{"X", "A", "Y", "B"}[j], int(x+18), 251, c)
		}
		for i, lane := range t.Notes {
			if lane != dir || i < t.Step {
				continue
			}
			y := float32(224) + (t.Elapsed-t.Beat(i))*153
			if y < 94 || y > 248 {
				continue
			}
			slab(d, x-28, y-9, 56, 18, runInk)
			slab(d, x-26, y-7, 52, 14, c)
			vector.DrawFilledRect(d, x-21, y-5, 42, 2, runCream, false)
			drawArrowIcon(d, x, y, dir, runInk)
		}
		if t.ResultTime > 0 && t.Percent >= t.Pass && !r.Calm {
			for k := 0; k < 8; k++ {
				a := float64(k)*1.3 + float64(j)
				u, v := x+float32(math.Sin(a))*30, 257-(t.ResultDuration-t.ResultTime)*float32(96+23*k)
				vector.DrawFilledRect(d, u, v, 3, 5, c, false)
			}
		}
		if t.Flash > 0 && t.Step > 0 && t.Notes[t.Step-1] == dir {
			vector.StrokeCircle(d, x, 224, 31-48*t.Flash, 2, c, false)
		}
	}
}

func campusBall(d *ebiten.Image, x, y, r float32) {
	vector.DrawFilledCircle(d, x, y, r+1.5, runInk, false)
	vector.DrawFilledCircle(d, x, y, r, runCream, false)
	vector.DrawFilledCircle(d, x, y, r*.78, pigment(0x3498da), false)
	vector.DrawFilledCircle(d, x-r*.20, y-r*.2, r*.59, runGold, false)
	for k := 0; k < 3; k++ {
		a := float64(k) * 2 * math.Pi / 3
		vector.StrokeLine(d, x, y, x+float32(math.Cos(a))*r, y+float32(math.Sin(a))*r, r*.19, runInk, false)
	}
}
func (r *Renderer) drawRally(d *ebiten.Image, t *game.CampusTrial) {
	slab(d, 84, 80, 472, 200, runInk)
	slab(d, 88, 84, 464, 192, pigment(0x2d5079))
	for i := 0; i < 9; i++ {
		vector.DrawFilledRect(d, 88, 90+float32(i*15), 464, 15, Premul(255, 131, 112, uint8(i*12)), false)
	}
	// Raked stands, spectators and pennants behind the court.
	for j := 0; j < 4; j++ {
		y := float32(171 + j*14)
		vector.DrawFilledRect(d, 88, y, 464, 14, pigment(0x41395a), false)
		for k := 0; k < 33; k++ {
			x := float32(94 + k*14 + j%2*4)
			h := float32((k*k + j*7 + k*3) % 6)
			if !r.Calm && t.ResultTime > 0 && t.Percent == 100 {
				h += float32(5 + 4*math.Sin(float64(t.ResultTime*18)+float64(k)*.6))
			}
			c := []int{0x976087, 0x59649a, 0xc57876, 0x587190, 0x725686}[(k*7+j*j)%5]
			vector.DrawFilledRect(d, x-5, y+7-h, 10, 7+h, pigment(c), false)
			vector.DrawFilledRect(d, x-3, y+1-h, 6, 6, pigment(0xdf9a81), false)
			vector.DrawFilledRect(d, x-4, y-h, 8, 3, runInk, false)
		}
	}
	for j := 0; j < 15; j++ {
		x := float32(104 + j*31)
		c := []color.RGBA{runSky, runGold, runCoral}[j%3]
		for k := float32(0); k < 9; k++ {
			vector.DrawFilledRect(d, x-9+k, 86+k, 18-2*k, 1, c, false)
		}
	}
	slab(d, 442, 105, 98, 42, runInk)
	r.drawRunCentered(d, "CAMPUS", 491, 109, runGold)
	r.drawRunCentered(d, "V O L L E Y", 491, 126, runCream)
	vector.DrawFilledRect(d, 88, 225, 464, 7, runSky, false)
	vector.DrawFilledRect(d, 88, 232, 464, 42, pigment(0xc15a4f), false)
	vector.DrawFilledRect(d, 88, 249, 464, 3, runCream, false)
	for x := float32(392); x < 437; x += 9 {
		vector.DrawFilledRect(d, x, 158, 1, 55, runInk, false)
	}
	for y := float32(158); y < 214; y += 9 {
		vector.DrawFilledRect(d, 392, y, 45, 1, runInk, false)
	}
	vector.DrawFilledRect(d, 414, 154, 4, 91, runInk, false)
	vector.DrawFilledRect(d, 391, 155, 47, 5, runCream, false)
	targets := [4]game.Point{{X: 121, Y: 135}, {X: 184, Y: 214}, {X: 295, Y: 192}, {X: 371, Y: 128}}
	i := min(2, t.Step)
	a, b := targets[i], targets[i+1]
	start := float32(-.2)
	if i > 0 {
		start = t.Beat(i - 1)
	}
	u := clampF((t.Elapsed-start)/(t.Beat(i)-start), 0, 1)
	bx, by := a.X+(b.X-a.X)*u, a.Y+(b.Y-a.Y)*u-174*u*(1-u)
	if t.Step == 3 {
		f := clampF((t.ResultDuration-t.ResultTime)*2.7, 0, 1)
		bx, by = b.X+133*f, b.Y+105*f*f
		if t.Feedback == "MISS" || t.Feedback == "PRESTO" {
			bx = b.X
		}
		if f >= 1 {
			by -= float32(math.Sin(float64(t.ResultTime)*9)) * 34
		}
		if !r.Calm && f < 1 && t.Feedback != "MISS" && t.Feedback != "PRESTO" {
			for j := float32(1); j <= 4; j++ {
				vector.DrawFilledCircle(d, bx-j*8, by-j*10*f, 12-j*2, PremulColor(runGold, 170), false)
			}
		}
	}
	for j := 1; j <= 3; j++ {
		q := targets[j]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(q.X-20), 206)
		if j == 3 {
			op.GeoM.Translate(0, -float64(44*max(0, 1-absf(t.Elapsed-t.Beat(2))*2)))
		}
		if j != i+1 {
			op.ColorScale.ScaleAlpha(.55)
		}
		d.DrawImage(r.sprites.Cast("volley", 3+j), op)
	}
	if t.Step < 3 {
		vector.StrokeCircle(d, b.X, b.Y, 24, 5, runInk, false)
		tint := runMuted
		if t.Elapsed >= t.Beat(i)-t.Window() {
			tint = runTeal
			vector.DrawFilledCircle(d, b.X, b.Y, 21, PremulColor(tint, 68), false)
		}
		vector.StrokeCircle(d, b.X, b.Y, 24, 3, tint, false)
		vector.StrokeCircle(d, b.X, b.Y, 24+max(0, t.Beat(i)-t.Elapsed)*23, 1.5, runCream, false)
	}
	campusBall(d, bx, by, 12)
	for j, name := range []string{"1  BAGHER", "2  ALZATA", "3  SCHIACCIATA"} {
		c := runMuted
		if i == j {
			c = runGold
		}
		r.drawRunCentered(d, name, float32(167+j*150), 255, c)
	}
}
func absf(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func (r *Renderer) drawNotebook(d *ebiten.Image, t *game.CampusTrial) {
	paper := pigment(0xffefd0)
	slab(d, 84, 82, 472, 200, runInk)
	slab(d, 87, 84, 466, 195, pigment(0xc94767))
	slab(d, 96, 88, 450, 186, pigment(0xc49589))
	slab(d, 96, 87, 450, 182, paper)
	for y := float32(110); y < 266; y += 30 {
		vector.DrawFilledRect(d, 98, y, 447, 1, pigment(0xabc6c5), false)
	}
	vector.DrawFilledRect(d, 128, 88, 2, 180, pigment(0xef9891), false)
	for j := 0; j < 8; j++ {
		y := float32(99 + j*22)
		vector.DrawFilledCircle(d, 107, y, 4, runInk, false)
		slab(d, 84, y-3, 24, 6, runInk)
		vector.DrawFilledRect(d, 85, y-1, 21, 2, runCream, false)
	}
	for i := 0; i < 15; i++ {
		vector.DrawFilledRect(d, 530+float32(i), 268-float32(i), float32(16-i), 1, pigment(0xe7b27c), false)
	}
	r.drawScaledText(d, "Ricopia   "+t.Word, 139, 92, 1, pigment(0xa04366), color.Transparent)
	for i, p := range t.Guide {
		if p.IsDot && !p.Done {
			vector.DrawFilledCircle(d, p.X, p.Y, 4, pigment(0x9168a0), false)
		} else if p.Start || i%2 == 0 || p.Done {
			vector.DrawFilledCircle(d, p.X, p.Y, 2.1, pigment(0x9b7aaf), false)
		}
	}
	p := t.Guide[0]
	if len(t.Ink) == 0 {
		vector.StrokeCircle(d, p.X, p.Y, 8, 2, pigment(0xdf4461), true)
	}
	sheet := d.SubImage(image.Rect(129, 88, 545, 267)).(*ebiten.Image)
	for i, k := range t.Ink {
		vector.DrawFilledCircle(sheet, k.X, k.Y, 2.5, pigment(0x254599), false)
		if !k.Start {
			a := t.Ink[i-1]
			vector.StrokeLine(sheet, a.X, a.Y, k.X, k.Y, 5, pigment(0x254599), true)
		}
	}
	if t.ResultTime > 0 {
		red := pigment(0xca2448)
		for _, q := range t.Guide {
			if !q.Done {
				vector.DrawFilledCircle(sheet, q.X, q.Y, 2.4, red, false)
			}
		}
		for _, k := range t.Ink {
			if !t.NearGuide(k.Point) {
				vector.DrawFilledCircle(sheet, k.X, k.Y, 2, red, false)
			}
		}
		vector.DrawFilledCircle(d, 496, 132, 39, paper, false)
		if r.Calm || t.ResultTime <= .45 {
			vector.StrokeCircle(d, 496, 132, 36, 3, red, true)
		} else {
			for i := 0; i <= int((.72-t.ResultTime)*172); i++ {
				a := float64(i) * math.Pi / 23
				u, v := 496+float32(math.Sin(a))*36, 132-float32(math.Cos(a))*36
				vector.StrokeLine(d, u, v, 496+float32(math.Sin(a+.14))*36, 132-float32(math.Cos(a+.14))*36, 3, red, true)
			}
		}
		grade := t.Grade()
		r.drawScaledText(d, grade, 496-textPixelWidth(grade, 3)/2, 107, 3, red, color.Transparent)
		if grade == "A++" {
			drawStarIcon(d, 524, 103, 12, runGold)
		}
		if !r.Calm && t.ResultTime > .45 {
			a := float64(.72-t.ResultTime) * 23
			u, v := 496+float32(math.Sin(a))*36, 132-float32(math.Cos(a))*36
			vector.StrokeLine(d, u, v, u+18, v-25, 5, runInk, false)
			vector.StrokeLine(d, u+4, v-6, u+20, v-27, 4, runCoral, false)
		}
	} else if t.X != 0 {
		x, y := t.X, t.Y
		vector.StrokeLine(d, x, y, x+25, y-33, 5, runInk, false)
		vector.StrokeLine(d, x+6, y-8, x+24, y-31, 9, runInk, false)
		vector.StrokeLine(d, x+6, y-8, x+24, y-31, 6, runGold, false)
		vector.StrokeLine(d, x+21, y-27, x+25, y-32, 6, runCoral, false)
	}
}

func (r *Renderer) drawGlass(d *ebiten.Image, t *game.CampusTrial) {
	if r.grime == nil {
		r.grime = ebiten.NewImage(game.DirtW, game.DirtH)
		r.dirtPixels = make([]byte, len(t.Dirt)*4)
	}
	for i, v := range t.Dirt {
		c := []color.RGBA{{}, Premul(119, 56, 42, 225), Premul(74, 38, 57, 216), Premul(246, 219, 168, 224), Premul(44, 55, 126, 222), Premul(116, 56, 71, 218)}[v]
		if v > 0 && i > game.DirtW && t.Dirt[i-game.DirtW] == 0 {
			c = pigment(0xffdc9e)
		}
		j := i * 4
		r.dirtPixels[j], r.dirtPixels[j+1], r.dirtPixels[j+2], r.dirtPixels[j+3] = c.R, c.G, c.B, c.A
	}
	r.grime.WritePixels(r.dirtPixels)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(4, 4)
	d.DrawImage(r.grime, op)
	x, y := t.X, t.Y
	if t.ResultTime > 0 {
		if t.Percent == 100 {
			if !r.Calm {
				x := -80 + (1-t.ResultTime/t.ResultDuration)*850
				for j := float32(0); j < 3; j++ {
					vector.StrokeLine(d, x+j*16, 76, x-107+j*16, 288, 18-j*6, Premul(234, 255, 255, 92), false)
				}
			}
			for j := 0; j < 8; j++ {
				drawStarIcon(d, float32(j*75+49), float32(103+j*53%148), 6, runCream)
			}
		}
	} else if t.ToolDown {
		if age := (t.Elapsed - t.SprayAt) * 3; age < 1 && !r.Calm {
			for i := 0; i < 38; i++ {
				a := float64(i) * 2.39996
				rad := age * float32(52+i%8*7)
				u, v := t.SprayOrigin.X+float32(math.Cos(a))*rad, t.SprayOrigin.Y+float32(math.Sin(a))*rad+age*age*10
				vector.DrawFilledCircle(d, u, v, 3-age*2, runTeal, false)
				vector.DrawFilledRect(d, u-1, v-1, 2, 2, runCream, false)
			}
		}
		for i := 0; i < 17; i++ {
			a := float64(i)*2.4 + float64(t.Elapsed)
			u, v := x+float32(math.Sin(a))*53, y+float32(math.Cos(a))*51
			vector.DrawFilledCircle(d, u, v, float32(3+i%6), Premul(112, 232, 255, 140), false)
			vector.StrokeCircle(d, u, v, float32(3+i%6), 1, runCream, false)
		}
		slab(d, x-33, y-23, 66, 46, runInk)
		slab(d, x-31, y-21, 62, 42, pigment(0xdb8034))
		slab(d, x-31, y-21, 57, 35, runGold)
		for i := float32(-24); i < 24; i += 8 {
			vector.DrawFilledRect(d, x+i, y-18, 2, 28, pigment(0xffb946), false)
		}
		slab(d, x-30, y-18, 51, 4, runCream)
	} else if x != 0 {
		slab(d, x-13, y+8, 26, 34, runInk)
		slab(d, x-11, y+10, 22, 30, runTeal)
		slab(d, x-5, y, 10, 12, runInk)
		slab(d, x-15, y-4, 23, 8, runInk)
		slab(d, x-14, y-3, 21, 5, runGold)
		vector.DrawFilledRect(d, x-7, y+13, 4, 18, runCream, false)
	}
}

var LabBack = game.Rect{X: 36, Y: 296, W: 125, H: 32}

func LabCard(i int) game.Rect { return game.Rect{X: 36 + float32(i)*144, Y: 103, W: 136, H: 167} }
func (r *Renderer) campusLab(d *ebiten.Image, w *game.World) {
	vector.DrawFilledRect(d, 0, 0, 640, 360, Premul(19, 10, 35, 194), false)
	r.drawScaledText(d, "UNIVERSITÀ   /   PROVE LIBERE", 36, 27, 2, runCream, runInk)
	r.drawTextColored(d, r.controlHint("Scegli una scheda con il mouse o premi 1-4. Puoi riprovare quanto vuoi.", "Scegli con la croce e premi A. Premi Start per uscire."), 36, 67, runGold)
	for i, c := range campusInk {
		b := LabCard(i)
		x, y := b.X, b.Y
		ed := runLine
		if int(w.Player.SelectedStopArch) == i {
			ed = c
		}
		drawRunPanel(d, b, runPlum, ed)
		if int(w.Player.SelectedStopArch) == i {
			vector.DrawFilledRect(d, x+35, y+4, 66, 2, c, false)
			vector.DrawFilledRect(d, x+35, y+161, 66, 2, c, false)
		}
		r.drawTextColored(d, fmt.Sprint(i+1), int(x+9), int(y+6), c)
		emblem(d, campusMarks[i], x+110, y+8, 1, c)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(2, 2)
		op.GeoM.Translate(float64(x+28), float64(y+12))
		d.DrawImage(r.sprites.Cast(campusCast[i], idlePose(r.tick)), op)
		r.drawRunCentered(d, game.CampusNames[i], x+68, int(y+97), c)
		r.drawRunCentered(d, []string{"Suona le note", "Tre tocchi", "Bella copia", "Pulisci il vetro"}[i], x+68, int(y+116), runCream)
		best := "--"
		if w.LabBest[i] > 0 {
			best = fmt.Sprintf("%d%%", w.LabBest[i])
		}
		r.drawRunCentered(d, "Migliore  "+best, x+68, int(y+140), runGold)
	}
	drawRunPanel(d, LabBack, runInk, runTeal)
	r.drawRunCentered(d, r.controlHint("INDIETRO  [ESC]", "INDIETRO  [B]"), 98, 304, runCream)
	r.drawTextColored(d, "Record delle prove libere salvati sul dispositivo.", 184, 304, runCream)
}
