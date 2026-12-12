package render

import (
	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
)

// StopCast is shared by the world, title, guide and the four selectable slots.
func StopCast(campus bool, i int) string {
	if campus {
		return campusCast[i]
	}
	return game.Lines[0].Cast[i]
}
func StopLabel(campus bool, i int) string {
	if campus {
		return game.Lines[1].Labels[i]
	}
	return game.Lines[0].Labels[i]
}
func (r *Renderer) DrawStopFace(d *ebiten.Image, campus bool, i int, cx, cy, scale float32) {
	img := r.sprites.Cast(StopCast(campus, i), 0)
	area := image.Rect(2, 2, 38, 24).Add(img.Bounds().Min)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(scale), float64(scale))
	op.GeoM.Translate(float64(cx-18*scale), float64(cy-11*scale))
	d.DrawImage(img.SubImage(area).(*ebiten.Image), &op)
}
