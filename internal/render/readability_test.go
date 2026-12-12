package render

import (
	"image/color"
	"math"
	"testing"

	"girlbusAG/internal/game"
	"girlbusAG/internal/input"
)

func TestCompassSectorsAndMeter(t *testing.T) {
	w := game.NewWorldWithSeed(101)
	w.Stops = []game.BusStop{{ID: 1, Active: true, PlayerInside: true, Arch: game.ArchStudent}}
	var checked, hidden int
	for _, mode := range []string{"normal", "practice", "boss"} {
		w.Boss.Active = mode == "boss"
		w.TutorialMode = mode == "practice"
		for x := float32(18); x <= 622; x += 4 {
			for y := float32(80); y <= 276; y += 2 {
				w.Player.X, w.Player.Y = w.CameraX+x, w.CameraY+y
				cx, cy := w.DirectionOrigin()
				keys := compassKeys(w)
				bx, by := meterPosition(w, x, y, 60)
				if by < w.StopSafeTopY() || by+12 > 309 || bx < 0 || bx+60 > 640 {
					hidden++
				}
				for dir, k := range keys {
					if k.x-k.r < 0 || k.x+k.r > 640 || k.y-k.r < w.StopSafeTopY() || k.y+k.r > 310 {
						t.Fatal("clipped arrow", mode, x, y, k)
					}
					for _, sx := range []float32{-k.r, k.r} {
						for _, sy := range []float32{-k.r, k.r} {
							if input.ComputeMouseCardinalDir(k.x+sx, k.y+sy, cx, cy) != dir {
								t.Fatal("wrong corner", mode, x, y, k)
							}
						}
					}
					if bx < k.x+k.r && bx+60 > k.x-k.r && by < k.y+k.r && by+12 > k.y-k.r {
						t.Fatal("overlap with HP", mode, x, y, k, bx, by)
					}
					for _, other := range keys[:dir] {
						if math.Abs(float64(k.x-other.x)) < float64(k.r+other.r) && math.Abs(float64(k.y-other.y)) < float64(k.r+other.r) {
							t.Fatal("overlap", x, y, keys)
						}
					}
				}
				checked++
			}
		}
	}
	if hidden != 0 {
		t.Fatal("hidden meters", hidden)
	}
	t.Logf("%d positions", checked)
}

func TestQueuedNoticesClearBossAndRelics(t *testing.T) {
	w := game.NewWorldWithSeed(7)
	w.Boss.Spawn(game.BossProfessor, 450, 100)
	for i := range w.Player.Relics {
		w.Player.Relics[i] = true
	}
	if y := notificationTop(w, 42); y < 90 || y < w.StopSafeTopY() {
		t.Fatal("notice overlaps second row or boss", y)
	}
	w.Stops = []game.BusStop{{Active: true, PlayerInside: true}}
	r := Renderer{}
	r.ShowChallengeToast("Notturno")
	r.ShowRelicToast(game.RelicMonthlyPass)
	r.AdvanceVisuals(.1, w)
	if r.toastTimer != 3.6 || r.relicToastTimer != 5 || notificationsVisible(w) {
		t.Fatal("notice during stop")
	}
	w.Stops = nil
	r.AdvanceVisuals(.1, w)
	if r.toastTimer >= 3.6 || r.relicToastTimer != 5 || !notificationsVisible(w) {
		t.Fatal("notices should appear in succession")
	}
}

func TestEdgeLabelsMoveAwayFromAction(t *testing.T) {
	w := game.NewWorldWithSeed(26)
	w.Boss.Active = true
	w.Stops = []game.BusStop{{ID: 1, Active: true, PlayerInside: true, Arch: game.ArchStudent}}
	r := Renderer{}
	for _, px := range []float32{56, 320, 584} {
		for _, py := range []float32{135, 180, 255} {
			w.Player.X, w.Player.Y = w.CameraX+px, w.CameraY+py
			for _, pos := range [][2]float32{{18, 180}, {622, 180}, {320, 91}, {320, 295}} {
				m := edgeMarkers{areas: r.actionAreas(w)}
				if _, _, ok := m.place(pos[0], pos[1], 91, 295); !ok || m.areas.overlaps(m.used[0]) {
					t.Fatalf("edge marker at %v player %v,%v", pos, px, py)
				}
			}
		}
	}
}

func TestRunPaletteContrast(t *testing.T) {
	lum := func(c color.RGBA) float64 {
		linear := func(b uint8) float64 {
			v := float64(b) / 255
			if v <= .04045 {
				return v / 12.92
			}
			return math.Pow((v+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	worst := 100.0
	for _, pair := range [][2]color.RGBA{{runGold, runInk}, {runTeal, runInk}, {runCoral, runInk}, {runCream, runFace}, {runCream, runPlum}, {runMuted, runPlum}, {runTeal, runPlum}, {runGold, runPlum}, {runSky, runPlum}, {runPink, runPlum}, {runLilac, runPlum}} {
		ratio := (lum(pair[0]) + .05) / (lum(pair[1]) + .05)
		worst = min(worst, ratio)
		if ratio < 4.5 {
			t.Errorf("low contrast %.2f for %v", ratio, pair)
		}
	}
	t.Logf("minimum solid palette contrast %.2f:1", worst)
}

func TestIncomingMarkStaysOnPanelRim(t *testing.T) {
	box := game.Rect{X: 246, Y: 240, W: 148, H: 44}
	for _, tc := range [][4]float32{{0, -50, 320, 240}, {100, 0, 394, 262}, {-100, 0, 246, 262}, {100, 100, 342, 284}} {
		x, y, ok := panelExit(box, 320, 262, tc[0], tc[1])
		if !ok || x != tc[2] || y != tc[3] {
			t.Fatal(tc, x, y)
		}
	}
	if _, _, ok := panelExit(box, 320, 180, 0, 20); ok {
		t.Fatal("visible projectile created a mark")
	}
}
