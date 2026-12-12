package input

import (
	"testing"

	"girlbusAG/internal/game"
)

func TestComputeMouseCardinalDir(t *testing.T) {
	const ox, oy = float32(320), float32(180)
	cases := []struct {
		name string
		x, y float32
		want int
	}{
		{"Right", ox + 50, oy, game.ActionRight},
		{"Left", ox - 50, oy, game.ActionLeft},
		{"Up", ox, oy - 50, game.ActionUp},
		{"Down", ox, oy + 50, game.ActionDown},
		{"NearCenterRight", ox + 5, oy + 1, game.ActionRight},
		{"NearCenterLeft", ox - 5, oy - 1, game.ActionLeft},
		{"NearCenterDown", ox + 1, oy + 5, game.ActionDown},
		{"NearCenterUp", ox - 1, oy - 5, game.ActionUp},
		{"ExactCenter", ox, oy, game.ActionNone},
	}

	for _, tc := range cases {
		got := ComputeMouseCardinalDir(tc.x, tc.y, ox, oy)
		if got != tc.want {
			t.Errorf("%s: ComputeMouseCardinalDir(%v,%v) = %d, want %d", tc.name, tc.x, tc.y, got, tc.want)
		}
	}
}

func TestResolveStopMouseInput(t *testing.T) {

	const sx, sy = float32(320), float32(180)

	// Phase 0: outside stop -> never drives minigame or suppresses throws
	dir, held, hover, suppress := resolveStopMouseInput(0, sx+20, sy, sx, sy, true, true)
	if dir != game.ActionNone || held || hover != game.ActionNone || suppress {
		t.Fatalf("phase 0: got (%d,%v,%d,%v), want (-1,false,-1,false)", dir, held, hover, suppress)
	}

	// Phase 1: LMB click & hold ALWAYS drive minigame even far (>250px) from stop center
	dir, held, hover, suppress = resolveStopMouseInput(1, sx+280, sy+120, sx, sy, true, true)
	if dir != game.ActionUp || !held || !suppress {
		t.Fatalf("phase 1 far click: got dir=%d held=%v suppress=%v, want ActionUp/true/true", dir, held, suppress)
	}
	dir, held, _, suppress = resolveStopMouseInput(1, sx-260, sy-140, sx, sy, false, true)
	if dir != game.ActionNone || !held || suppress {
		t.Fatalf("phase 1 far hold: got dir=%d held=%v suppress=%v, want ActionNone/true/false", dir, held, suppress)
	}

	dir, held, hover, suppress = resolveStopMouseInput(2, sx, sy+220, sx, sy, false, false)
	if dir != game.ActionNone || held || hover != game.ActionDown || suppress {
		t.Fatalf("phase 2 hover down: got (%d,%v,%d,%v), want (-1,false,ActionDown,false)", dir, held, hover, suppress)
	}

	dir, _, hover, suppress = resolveStopMouseInput(2, sx-240, sy+20, sx, sy, true, true)
	if dir != game.ActionLeft || hover != game.ActionLeft || !suppress {
		t.Fatalf("phase 2 far left click: got dir=%d hover=%d suppress=%v, want ActionLeft/ActionLeft/true", dir, hover, suppress)
	}
}

func TestResolveStopKeyboardFallback(t *testing.T) {
	// Outside active stop: never triggers action or held
	dir, held := ResolveStopKeyboardFallback(0, true, false, false, false, true)
	if dir != game.ActionNone || held {
		t.Fatalf("phase 0: got (%d, %v), want (-1, false)", dir, held)
	}

	// Inside active stop: Up/Right/Down/Left (Arrows / IJKL) map cleanly
	cases := []struct {
		name               string
		up, rt, dn, lf, hd bool
		wantDir            int
		wantHeld           bool
	}{
		{"Up_I", true, false, false, false, true, game.ActionUp, true},
		{"Right_L", false, true, false, false, true, game.ActionRight, true},
		{"Down_K", false, false, true, false, true, game.ActionDown, true},
		{"Left_J", false, false, false, true, true, game.ActionLeft, true},
		{"HeldOnly", false, false, false, false, true, game.ActionNone, true},
		{"None", false, false, false, false, false, game.ActionNone, false},
	}

	for _, phase := range []int{1, 2} {
		for _, tc := range cases {
			gotDir, gotHeld := ResolveStopKeyboardFallback(phase, tc.up, tc.rt, tc.dn, tc.lf, tc.hd)
			if gotDir != tc.wantDir || gotHeld != tc.wantHeld {
				t.Errorf("phase %d %s: got (%d, %v), want (%d, %v)", phase, tc.name, gotDir, gotHeld, tc.wantDir, tc.wantHeld)
			}
		}
	}
}

func TestRemapSwapAndFallback(t *testing.T) {
	var names [10]string
	if !Rebind(&names, 0, Defaults[4]) {
		t.Fatal("swap rejected")
	}
	got := Bindings(names)
	if got[0] != Defaults[4] || got[4] != Defaults[0] {
		t.Fatal(got)
	}
	names[1] = names[0]
	if Bindings(names) != Defaults {
		t.Fatal("duplicate profile accepted")
	}
}

func TestScreenSectors(t *testing.T) {
	for _, s := range []struct {
		x, y float32
		want int
	}{
		{638, 180, game.ActionRight}, {410, 179, game.ActionRight}, {20, 175, game.ActionLeft}, {320, 2, game.ActionUp}, {310, 355, game.ActionDown}, {321, 180, game.ActionNone},
	} {
		_, _, preview, _ := resolveStopMouseInput(2, s.x, s.y, 320, 180, false, false)
		dir, _, hover, block := resolveStopMouseInput(2, s.x, s.y, 320, 180, true, true)
		if preview != s.want || dir != s.want || hover != dir || !block {
			t.Fatalf("%+v preview=%d click=%d hover=%d", s, preview, dir, hover)
		}
	}
}

func TestMouseComboAcrossScreen(t *testing.T) {
	for mode := 0; mode < 2; mode++ {
		w := game.NewTutorialWorld(nil)
		idle := game.InputState{SelectArchetype: -1, ActionDir: game.ActionNone, ChooseUpgrade: -1}
		in := idle
		in.MoveX = 1
		w.Update(in, 1.0/60)
		in = idle
		in.AimWorldX, in.AimWorldY = w.Girls[0].X, w.Girls[0].Y
		in.ThrowJustPressed = true
		w.Update(in, 1.0/60)

		distance := float32(42 + mode*110)
		clicks := 0
		for tick := 0; tick < 600 && !w.TutBoardedBus; tick++ {
			in = idle
			if len(w.Stops) > 0 {
				st := w.Stops[0]
				if st.Combo.Active && st.Combo.ComboIndex < 4 {
					cx, cy := w.DirectionOrigin()
					x, y := cx, cy
					click := tick%15 == 0
					if click {
						switch st.Combo.Sequence[st.Combo.ComboIndex] {
						case game.ActionLeft:
							x -= distance
						case game.ActionRight:
							x += distance
						case game.ActionUp:
							y -= distance
						case game.ActionDown:
							y += distance
						}
						clicks++
					}
					in.ActionDir, in.ActionHeld, in.MouseHoverDir, _ = resolveStopMouseInput(2, x, y, cx, cy, click, click)
				} else if !st.Minigame.Completed && st.Minigame.BeatCooldown <= 0 && st.Minigame.BeatCursor > .47 && st.Minigame.BeatCursor < .53 {
					in.ActionDir = game.ActionUp
				}
			}
			w.Update(in, 1.0/60)
		}
		if clicks != 4 || !w.TutBoardedBus {
			t.Fatalf("mode %d, clicks=%d, boarded=%v", mode, clicks, w.TutBoardedBus)
		}
	}
}
