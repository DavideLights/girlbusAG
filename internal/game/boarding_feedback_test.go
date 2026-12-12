package game

import "testing"

func TestFocusedStopSurvivesRemovalOnInputFrame(t *testing.T) {
	w := NewWorldWithSeed(101)
	x, y := w.Player.X, w.Player.Y
	st := NewBusStop(7, x+2, y, ArchEmo, 1, false, false, false, w.rng)
	st.Minigame.Completed = true
	st.Combo.Start(false, false, w.rng)
	st.PlayerInside = true
	far := NewBusStop(4, x+300, y, ArchEmo, 1, false, false, false, w.rng)
	w.Stops = []BusStop{{}, far, st}
	if w.FocusedStop().ID != 7 {
		t.Fatal("outside stop stole focus")
	}
	w.updateStops(1.0/60, st.Combo.Sequence[0], false)
	if got := w.FocusedStop(); got == nil || got.ID != 7 || got.Combo.ComboIndex != 1 || got.Combo.StepFlash <= 0 {
		t.Fatalf("first tap lost on removal: %+v", got)
	}
	w.Stops[0].PlayerInside = false
	w.Stops[0].X = x + 320
	if got := w.FocusedStop(); got == nil || got.ID != 4 {
		t.Fatalf("incorrect return target: %+v", got)
	}
}

func TestOpeningComboWindow(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		tut, rush, boarded, boss bool
		elapsed, want            float32
	}{
		{"first", false, false, false, false, 5, 5},
		{"second", false, false, true, false, 14, 3.5},
		{"expired", false, false, false, false, 60, 3.5},
		{"rush", false, true, false, false, 4, 3.5},
		{"boss", false, false, false, true, 40, 3.5},
		{"practice", true, false, false, false, 80, 8.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorldWithSeed(7)
			w.TutorialMode, w.BossRushMode, w.FirstBoardingDone, w.Boss.Active, w.RunTime = tc.tut, tc.rush, tc.boarded, tc.boss, tc.elapsed
			st := NewBusStop(1, w.Player.X, w.Player.Y, ArchEmo, 1, false, false, false, w.rng)
			st.HookedGirlIDs = []int{1}
			st.Minigame.Completed = true
			w.Stops = []BusStop{st}
			w.updateStops(1.0/60, ActionNone, false)
			if c := w.Stops[0].Combo; c.Timer != tc.want || c.MaxTimer != tc.want {
				t.Fatal(c)
			}
		})
	}
}

func TestComboFeedbackPerTap(t *testing.T) {
	w := NewWorldWithSeed(2)
	st := NewBusStop(7, w.Player.X, w.Player.Y, ArchEmo, 1, false, false, false, w.rng)
	st.Minigame.Completed = true
	st.Combo.Start(false, false, w.rng)
	w.Stops = []BusStop{st}
	w.DrainEvents()
	correct := st.Combo.Sequence[0]
	for _, dir := range []int{(correct + 1) % 4, (correct + 2) % 4, ActionNone, correct} {
		w.updateStops(1.0/60, dir, false)
		events := w.DrainEvents()
		c := w.Stops[0].Combo
		switch dir {
		case ActionNone:
			if len(events) != 0 {
				t.Fatal("idle sound", events)
			}
		case correct:
			if len(events) != 1 || events[0].Kind != EventComboStep || c.LastErrorFlash > 0 || c.StepFlash <= 0 {
				t.Fatal("correction", events, c)
			}
		default:
			if len(events) != 1 || events[0].Kind != EventMinigameMiss || c.LastErrorFlash <= 0 || c.ComboIndex != 0 {
				t.Fatal("wrong tap", events, c)
			}
		}
	}
	c := &w.Stops[0].Combo
	c.StrictMode = true
	w.updateStops(1.0/60, (c.Sequence[1]+1)%4, false)
	if events := w.DrainEvents(); len(events) != 1 || events[0].Kind != EventMinigameMiss || !c.Failed {
		t.Fatal("strict failure", events)
	}
}

func TestFirstBoardingAfterHesitationAndMistake(t *testing.T) {
	for seed := int64(1); seed <= 10; seed++ {
		w := NewWorldWithSeed(seed)
		in := baseTestInput()
		g := w.Girls[0]
		in.ThrowJustPressed = true
		in.AimWorldX, in.AimWorldY = g.X, g.Y
		w.Update(in, 1.0/60)
		age := 0
		for tick := 0; tick < 600 && !w.FirstBoardingDone; tick++ {
			in = baseTestInput()
			if st := w.FocusedStop(); st != nil {
				if st.Combo.Active {
					age++
					// Wait two seconds, get one direction wrong, then take
					// three quarters of a second for each correct direction.
					if age == 120 {
						in.ActionDir = (st.Combo.Sequence[0] + 1) % 4
					}
					if age > 120 && (age-120)%45 == 0 {
						in.ActionDir = st.Combo.Sequence[st.Combo.ComboIndex]
					}
				} else if st.Minigame.BeatCooldown <= 0 && st.Minigame.BeatCursor > .47 && st.Minigame.BeatCursor < .53 {
					in.ActionDir = ActionUp
				}
			}
			w.Update(in, 1.0/60)
		}
		if !w.FirstBoardingDone || age < 300 {
			t.Fatalf("first ride failed seed %d after %d combo ticks", seed, age)
		}
	}
}
