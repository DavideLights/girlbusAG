package render

import (
	"fmt"
	"math"

	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func PracticeStartRect() game.Rect { return game.Rect{X: 353, Y: 28, W: 137, H: 30} }

type practiceCue struct {
	step          int
	heading, hint string
	x, y          float32
}

// Use the active stop rather than the historical milestones: player actions
// may arrive out of order, and a failed combo must return to the aiming cue.
func (r *Renderer) nextCue(w *game.World) practiceCue {
	if st := w.FocusedStop(); st != nil {
		if !st.PlayerInside {
			return practiceCue{3, "Entra nel cerchio", "Segui la freccia verso la fermata.", 0, 0}
		}
		if st.Combo.Active {
			hint := r.controlHint("Clicca nella direzione indicata rispetto ad Alfredo.", "Usa la croce direzionale per ripetere la sequenza.")
			return practiceCue{4, "Chiama il bus", hint, 0, 0}
		}
		hints := [...]string{
			r.controlHint("Clicca quando la linea bianca passa sul verde.", "Premi A quando la linea bianca passa sul verde."),
			"Usa le frecce per arrivare alla bandiera verde.",
			r.controlHint("Tieni premuto il clic sinistro per ballare.", "Tieni premuto A per ballare."),
			r.controlHint("Premi e rilascia il clic per restare nella zona verde.", "Premi e rilascia A per restare nella zona verde."),
		}
		return practiceCue{3, "Resta nel cerchio", hints[st.Arch], 0, 0}
	}
	if w.PracticeComplete() && w.ActiveStopCount() == 0 {
		return practiceCue{6, "Prova superata!", "Continua a provare o parti.", 0, 0}
	}
	if !w.TutMoved {
		return practiceCue{1, "Muovi Alfredo", r.controlHint("Fai qualche passo con "+r.MovementKeys()+". Prenditi il tempo che vuoi.", "Muoviti con lo stick sinistro."), 0, 0}
	}
	if !w.TutBoardedBus {
		for i := range w.Stops {
			if w.Stops[i].Active && w.Stops[i].BusRushTriggered {
				return practiceCue{4, "Bus in arrivo", "Aspetta che la passeggera salga a bordo.", 0, 0}
			}
		}
		cue := practiceCue{2, "Piazza la fermata", r.controlHint("Scegli il ritratto con 1-4. Clicca sulla ragazza indicata.", "Scegli con RB, mira con lo stick destro e premi RT."), 0, 0}
		best := math.Inf(1)
		for _, g := range w.Girls {
			if g.HookedByStop != -1 {
				continue
			}
			d := math.Hypot(float64(g.X-w.Player.X), float64(g.Y-w.Player.Y))
			if g.Arch == w.Player.SelectedStopArch && d < 300 {
				d -= 300
			}
			if d < best {
				best = d
				cue.x, cue.y = g.X, g.Y
			}
		}
		return cue
	}
	cue := practiceCue{5, "Prendi un caffè", r.controlHint("Vai al distributore, premi "+r.Keys[8]+" e compra un espresso.", "Vai al distributore, premi X e compra un espresso."), 0, 0}
	best := math.Inf(1)
	for _, s := range w.Shops {
		d := math.Hypot(float64(s.X-w.Player.X), float64(s.Y-w.Player.Y))
		if d < best {
			best = d
			cue.x, cue.y = s.X, s.Y
		}
	}
	return cue
}

func (r *Renderer) drawTutorialSandboxBar(screen *ebiten.Image, w *game.World) {
	cue := r.nextCue(w)
	drawRunPanel(screen, game.Rect{X: 8, Y: 5, W: 624, H: 58}, runPlum, runLine)
	for i := 0; i < 5; i++ {
		c := runLine
		if i+1 < cue.step {
			c = runTeal
		} else if i+1 == cue.step {
			c = runGold
		}
		vector.DrawFilledRect(screen, 20+float32(i*16), 19, 14, 4, c, false)
	}
	step := fmt.Sprintf("PROVA    %d / 5", min(5, cue.step))
	if cue.step == 6 {
		step = "COMPLETATA"
	}
	r.drawTextColored(screen, step, 20, 33, runTeal)
	vector.DrawFilledRect(screen, 112, 13, 1, 42, runLine, false)
	r.drawScaledText(screen, cue.heading, 125, 5, 2, runCream, runInk)
	r.drawTextColored(screen, cue.hint, 126, 37, runGold)
	if cue.step == 6 {
		r.drawRunButton(screen, PracticeStartRect(), r.controlHint("GIOCA [INVIO]", "GIOCA [Y]"), runGold, true, false)
	}
	r.drawRunButton(screen, TutorialGuideRect(), "GUIDA", runTeal, true, false)
	r.drawRunButton(screen, TutorialExitRect(), "HOME", runCoral, true, false)
	if cue.x == 0 {
		return
	}
	x, y := cue.x-r.lastCamX, cue.y-r.lastCamY
	if x < 23 || x > 617 || y < 102 || y > 290 {
		// Keep the marker visible on long walks away from the practice area.
		dx, dy := x-320, y-180
		scale := max(1, max(float32(math.Abs(float64(dx)))/290, float32(math.Abs(float64(dy)))/78))
		x, y = 320+dx/scale, 180+dy/scale
		vector.StrokeLine(screen, x-dx/scale*.09, y-dy/scale*.09, x, y, 3, runGold, false)
		vector.DrawFilledCircle(screen, x, y, 5, runGold, false)
		return
	}
	gap := float32(19)
	if !r.Calm {
		gap += float32(math.Round(1.5 * math.Sin(float64(w.RunTime*5))))
	}
	for _, i := range []float32{-1, 1} {
		for _, j := range []float32{-1, 1} {
			a, b := x+i*gap, y+j*(gap+4)-3
			vector.StrokeLine(screen, a, b, a-i*6, b, 4, runInk, false)
			vector.StrokeLine(screen, a, b, a, b-j*6, 4, runInk, false)
			vector.StrokeLine(screen, a, b, a-i*6, b, 2, runGold, false)
			vector.StrokeLine(screen, a, b, a, b-j*6, 2, runGold, false)
		}
	}
}
