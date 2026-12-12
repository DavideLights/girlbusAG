package render

import (
	"image"

	"girlbusAG/internal/game"
)

// Optional notices wait until the player can read them.
func notificationsVisible(w *game.World) bool {
	return w.FocusedStop() == nil && !w.PendingLevelUp && !w.ShopMenu.Active && !w.SlotModal.Active
}

func notificationTop(w *game.World, y float32) float32 {
	rows := max(1, (w.Player.RelicCountOwned()+4)/5)
	return max(y+float32(23*rows)+3, w.StopSafeTopY()+5)
}

type actionAreas struct{ panel, focus image.Rectangle }

func (r *Renderer) actionAreas(w *game.World) actionAreas {
	st := w.FocusedStop()
	if st == nil {
		return actionAreas{}
	}
	box := r.placedStopPanel(w, st)
	x, y := w.DirectionOrigin()
	cx, cy := int(snapPixel(x)), int(snapPixel(y))
	radius := 26
	if st.Combo.Active || st.Arch == game.ArchStudent {
		radius = 56
	}
	return actionAreas{
		panel: image.Rect(int(box.X), int(box.Y), int(box.X+box.W), int(box.Y+box.H)).Inset(-4),
		focus: image.Rect(cx-radius, cy-radius, cx+radius, cy+radius),
	}
}

func (a actionAreas) overlaps(box image.Rectangle) bool {
	return box.Overlaps(a.panel) || box.Overlaps(a.focus)
}

// Move critical markers along the same edge if a label would hide an
// arrow or another marker. The triangle still points to the original target.
type edgeMarkers struct {
	areas actionAreas
	used  [3]image.Rectangle
	n     int
}

func (m *edgeMarkers) place(x, y, lo, hi float32) (float32, float32, bool) {
	for _, offset := range [...]float32{0, -52, 52, -104, 104, -156, 156, -208, 208} {
		mx, my := x, y
		if y <= lo+1 || y >= hi-1 {
			mx = clampF(mx+offset, 18, game.ScreenWidth-18)
		} else {
			my = clampF(my+offset, lo, hi)
		}
		box := image.Rect(int(mx)-42, int(my)-24, int(mx)+43, int(my)+25)
		if m.areas.overlaps(box) {
			continue
		}
		clear := true
		for _, other := range m.used[:m.n] {
			if box.Overlaps(other) {
				clear = false
				break
			}
		}
		if clear && m.n < len(m.used) {
			m.used[m.n] = box
			m.n++
			return mx, my, true
		}
	}
	return 0, 0, false
}

// At the extreme edges Alfredo can walk past the clamped origin. Keep
// each icon inside its own sector, including the corners of its frame.
type compassKey struct{ x, y, r float32 }

func compassKeys(w *game.World) [4]compassKey {
	x, y := w.DirectionOrigin()
	px, py := w.Player.X-w.CameraX, w.Player.Y-w.CameraY
	keys := [4]compassKey{{x, y - 42, 12}, {x + 42, y, 12}, {x, y + 42, 12}, {x - 42, y, 12}}
	horizontal, vertical := float32(26), float32(-26)
	if px > x {
		horizontal = -26
	}
	if py < y {
		vertical = 26
	}
	if px < x-11 {
		keys[game.ActionLeft] = compassKey{x - 45, y + vertical, 9}
	}
	if px > x+11 {
		keys[game.ActionRight] = compassKey{x + 45, y + vertical, 9}
	}
	if py < y-6 {
		keys[game.ActionUp] = compassKey{x + horizontal, y - 45, 9}
	}
	if py > y+11 {
		keys[game.ActionDown] = compassKey{x + horizontal, y + 45, 9}
	}
	return keys
}

// Try the position under Alfredo first. The compass always leaves two
// horizontal strips free in its interior, including at the map edges.
func meterPosition(w *game.World, px, py, width float32) (float32, float32) {
	x := clampF(px-width/2, 4, game.ScreenWidth-width-4)
	y := clampF(py+14, 4, game.ScreenHeight-14)
	st := w.FocusedStop()
	if st == nil || !st.PlayerInside || (!st.Combo.Active && st.Arch != game.ArchStudent) {
		return x, y
	}
	keys := compassKeys(w)
	for _, p := range [][2]float32{{x, y}, {x, py - 36}} {
		bx, by := p[0], p[1]
		if bx < 3 || bx+width > 637 || by < w.StopSafeTopY()+1 || by+13 > 309 {
			continue
		}
		clear := true
		for _, k := range keys {
			if bx < k.x+k.r+2 && bx+width > k.x-k.r-2 && by < k.y+k.r+2 && by+12 > k.y-k.r-2 {
				clear = false
				break
			}
		}
		if clear {
			return bx, by
		}
	}
	cx, cy := w.DirectionOrigin()
	if py >= cy+4 {
		return cx - width/2, cy - 28
	}
	return cx - width/2, cy + 14
}

// Predict where a hidden projectile will emerge from behind the action panel.
// Use only the first crossing of the current trajectory.
func panelExit(box game.Rect, x, y, vx, vy float32) (float32, float32, bool) {
	if !box.Contains(x, y) || (vx == 0 && vy == 0) {
		return 0, 0, false
	}
	t := float32(1e9)
	if vx > 0 {
		t = (box.X + box.W - x) / vx
	} else if vx < 0 {
		t = (box.X - x) / vx
	}
	if vy > 0 {
		t = min(t, (box.Y+box.H-y)/vy)
	} else if vy < 0 {
		t = min(t, (box.Y-y)/vy)
	}
	return snapPixel(x + vx*t), snapPixel(y + vy*t), true
}
