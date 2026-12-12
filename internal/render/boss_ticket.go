package render

import (
	"fmt"
	"image/color"
	"math"

	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The portrait appears in the HUD even when a boss enters off camera.
// Keep the hint and shields in the same position throughout the fight.
func (r *Renderer) drawBossTicket(d *ebiten.Image, w *game.World) {
	b := &w.Boss
	accent := [...]color.RGBA{runPink, runCoral, runSky, runGold, runLilac, runTeal}[b.Kind]
	const x, y = float32(134), float32(28)
	drawRunPanel(d, game.Rect{X: x, Y: y, W: 372, H: 45}, runPlum, runLine)
	vector.DrawFilledRect(d, x+1, y+1, 49, 43, runInk, false)
	vector.DrawFilledRect(d, x+1, y+1, 3, 43, accent, false)
	for k := 0; k < 6; k++ {
		vector.StrokeLine(d, x+5+float32(k*6), y+41, x+19+float32(k*6), y+4, 2, PremulColor(accent, 51), false)
	}
	pose := idlePose(w.RunTime)
	if w.BossIntroTimer > 0 {
		pose = 3
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x+3), float64(y-2))
	d.DrawImage(r.sprites.BossFrame(int(b.Kind), pose), op)
	label := "BOSS"
	if w.BossRushMode {
		label = fmt.Sprintf("%d/6", w.BossesDefeated+1)
	}
	r.drawTextColored(d, label, int(x+57), int(y+4), accent)
	r.drawTextColored(d, b.Name, int(x+94), int(y+4), runCream)
	r.drawTextColored(d, "SCUDI", int(x+263), int(y+4), runMuted)
	for i := 0; i < b.MaxShields; i++ {
		sx := x + 300 + float32(i*21)
		vector.DrawFilledRect(d, sx, y+7, 18, 9, runInk, false)
		if i < b.Shields {
			vector.DrawFilledRect(d, sx+1, y+8, 16, 6, accent, false)
			vector.DrawFilledRect(d, sx+2, y+8, 14, 1, runCream, false)
		} else {
			vector.DrawFilledRect(d, sx+1, y+11, 16, 1, runLine, false)
		}
	}
	vector.DrawFilledRect(d, x+57, y+22, 306, 1, runLine, false)
	hint := game.BossGimmickHint(b.Kind)
	if w.IsCampus() && b.Kind == game.BossProfessor {
		hint = "Esame! Raggiungi almeno il 75% nella prova."
	}
	r.drawTextColored(d, hint, int(x+57), int(y+25), runGold)
	if w.BossIntroTimer > 0 && !r.Calm {
		t := 1 - float64(w.BossIntroTimer)/2.6
		vector.DrawFilledRect(d, x+1, y+43, float32(math.Round(370*(1-t))), 1, accent, false)
	}
}
