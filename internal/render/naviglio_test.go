package render

import (
	"bytes"
	"girlbusAG/internal/game"
	"testing"
)

func TestNaviglioCameraCoverage(t *testing.T) {
	props := game.BuildDistrictLayout().Props
	img := paintNaviglio(props)
	if img.Bounds().Dy() != game.CameraBottom+game.ScreenHeight-game.CameraTop || img.Bounds().Dx() != game.ArenaWidth {
		t.Fatal(img.Bounds())
	}
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 255 {
			t.Fatalf("unpainted pixel %d", i/4)
		}
	}
	if !bytes.Equal(img.Pix, paintNaviglio(props).Pix) {
		t.Fatal("paving changed between runs")
	}
}
func TestGardensShareFootprint(t *testing.T) {
	a, b := floweringTree(0), floweringTree(1)
	if a.Bounds() != b.Bounds() || bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("expected distinct trees of equal size")
	}
	for i := 3; i < len(a.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] {
			t.Fatal("palette affected shape")
		}
	}
}

func TestPracticeGuidanceFollowsCurrentStop(t *testing.T) {
	r := &Renderer{}
	w := game.NewTutorialWorld(nil)
	w.TutMoved = true
	if cue := r.nextCue(w); cue.step != 2 || cue.x != w.Girls[0].X {
		t.Fatalf("expected nearby Emo, got %v", cue)
	}
	w.Stops = []game.BusStop{{Active: true, PlayerInside: true, Arch: game.ArchEmo}}
	for arch := game.Archetype(0); arch < game.ArchCount; arch++ {
		w.Stops[0].Arch = arch
		if cue := r.nextCue(w); cue.step != 3 || TextPixelWidth(cue.hint, 1) > 370 {
			t.Fatalf("bad stop hint %v", cue)
		}
	}
	w.Stops[0].Combo.Active = true
	if r.nextCue(w).step != 4 {
		t.Fatal("missing combo cue")
	}
	w.Stops[0].Active = false
	if r.nextCue(w).step != 2 {
		t.Fatal("missing retry cue")
	}
	w.TutBoardedBus = true
	if r.nextCue(w).step != 5 {
		t.Fatal("missing shop cue")
	}
}
func TestBossTicketHintFits(t *testing.T) {
	for i := game.BossKind(0); i < game.BossCount; i++ {
		if hint := game.BossGimmickHint(i); TextPixelWidth(hint, 1) > 307 {
			t.Fatalf("hint too wide %q", hint)
		}
	}
}

func TestAimBadgeClearsHealthAndChronos(t *testing.T) {
	w := game.NewWorldWithSeed(47)
	for _, width := range []float32{32, 88, 124} {
		for sx := float32(0); sx < 640; sx += 8 {
			for sy := float32(0); sy < 360; sy += 8 {
				x, y := aimBadgePosition(w, sx, sy, w.CameraX, w.CameraY, width)
				if y < 0 {
					continue
				}
				if x < 0 || x+width > 640 || y < w.StopSafeTopY() || y+17 > 312 {
					t.Fatalf("outside play area %v %v", x, y)
				}
				if x < 355 && x+width > 285 && y < 210 && y+17 > 189 {
					t.Fatalf("badge at %v,%v overlaps health area", x, y)
				}
			}
		}
	}
	if _, y := aimBadgePosition(w, 384, 157, w.CameraX, w.CameraY, 88); y < 0 {
		t.Fatal("missing first perfect-drop badge")
	}
}

func TestInteractionLabelRespectsControls(t *testing.T) {
	r := Renderer{}
	r.Keys[8] = "G"
	if r.interactionLabel("BAULE") != "[G] BAULE" {
		t.Fatal("interaction prompt ignores binding")
	}
	r.PadActive = true
	if r.interactionLabel("BAULE") != "[X] BAULE" {
		t.Fatal("interaction prompt ignores gamepad")
	}
}

func TestActionPanelNearAlfredo(t *testing.T) {
	w := game.NewWorldWithSeed(101)
	w.Player.X, w.Player.Y = w.CameraX+320, w.CameraY+180
	for a := game.Archetype(0); a < game.ArchCount; a++ {
		st := game.BusStop{ID: 1, Arch: a}
		r := Renderer{}
		for _, combo := range []bool{false, true} {
			st.Minigame.Completed, st.Combo.Active = combo, combo
			box := r.placedStopPanel(w, &st)
			wantY := float32(212)
			if combo || a == game.ArchStudent {
				wantY = 240
			}
			if box.X+box.W/2 != 320 || box.Y != wantY {
				t.Fatal(a, combo, box)
			}
		}
		st.Combo.Completed = true
		if box := r.placedStopPanel(w, &st); box.W != 0 {
			t.Fatal("panel after boarding", box)
		}
	}
}

func TestActionPanelClearance(t *testing.T) {
	w := game.NewWorldWithSeed(101)
	for _, boss := range []bool{false, true} {
		w.Boss.Active = boss
		for mode := 0; mode < 3; mode++ {
			r := Renderer{}
			r.SetActionPanel(mode != 0, mode == 2)
			for a := game.Archetype(0); a < game.ArchCount; a++ {
				for _, combo := range []bool{false, true} {
					st := game.BusStop{ID: 1, Arch: a}
					st.Minigame.Completed, st.Combo.Active = combo, combo
					for x := float32(0); x <= 640; x += 8 {
						for y := float32(0); y <= 360; y += 4 {
							w.Player.X, w.Player.Y = w.CameraX+x, w.CameraY+y
							box := r.placedStopPanel(w, &st)
							cx, cy := w.DirectionOrigin()
							clearance := float32(29)
							if combo || a == game.ArchStudent {
								clearance = 56
							}
							if box.W == 0 || box.X < 8 || box.X+box.W > 632 || box.Y < w.StopSafeTopY()+5 || box.Y+box.H > 306 || box.IntersectsCircle(cx, cy, clearance) || box.IntersectsCircle(x, y, 24) {
								t.Fatalf("route %d, combo %t, position %d, player %v,%v, panel %+v", a, combo, mode, x, y, box)
							}
						}
					}
				}
			}
		}
	}
}

func TestActionPanelStaysAboveUntilRoomRunsOut(t *testing.T) {
	w := game.NewWorldWithSeed(62)
	st := game.BusStop{ID: 5}
	st.Minigame.Completed, st.Combo.Active = true, true
	r := Renderer{}
	for _, y := range []float32{210, 202, 203, 202, 201, 195, 180} {
		w.Player.Y = w.CameraY + y
		if box := r.placedStopPanel(w, &st); box.Y > y {
			t.Fatal("panel flipped back", box)
		}
	}
	st.ID++
	if box := r.placedStopPanel(w, &st); box.Y < 180 {
		t.Fatal("new stop retained previous placement", box)
	}
}
