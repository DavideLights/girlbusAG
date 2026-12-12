package game

import "testing"

func TestDistrictCatsAreReachableAndPayOnce(t *testing.T) {
	w := NewWorldWithSeed(24)
	if len(w.Cats) != 4 {
		t.Fatalf("got %d cats", len(w.Cats))
	}
	start := w.Player.Cash
	for i, c := range w.Cats {
		w.Player.X, w.Player.Y = c.X, c.Y
		w.constrainPlayerPos()
		w.visitCats()
		w.visitCats()
		if !w.Cats[i].Found || w.CatsFound != i+1 {
			t.Fatalf("visit %d failed", i)
		}
	}
	if w.Player.Cash-start != 80 {
		t.Fatalf("got %d cash", w.Player.Cash-start)
	}
	for _, w := range []*World{NewTutorialWorld(nil), NewWorldWithOptions(24, true)} {
		c := w.Cats[0]
		w.Player.X, w.Player.Y = c.X, c.Y
		w.visitCats()
		if w.CatsFound > 0 {
			t.Fatal("special mode exposed the hunt")
		}
	}
}

func TestOpeningBoardingFromPlayerInputs(t *testing.T) {
	for _, speed := range []float32{1, .85, .7} {
		for seed := int64(1); seed <= 10; seed++ {
			w := NewWorldWithSeed(seed)
			dt := speed / 60
			g := w.Girls[0]
			// Wait two real seconds to read the tip. Use only inputs from here on.
			for i := 0; i < 120; i++ {
				w.Update(baseTestInput(), dt)
			}
			if w.Girls[0].X != g.X || w.Girls[0].Y != g.Y || w.Bullets.Count != 0 {
				t.Fatal("opening aim moved")
			}
			in := baseTestInput()
			in.AimWorldX, in.AimWorldY = g.X, g.Y
			in.ThrowJustPressed = true
			w.Update(in, dt)
			if len(w.Stops) != 1 || !w.Stops[0].PerfectDrop {
				t.Fatal("initial target unavailable")
			}
			for tick := 0; tick < 450 && !w.FirstBoardingDone; tick++ {
				in = baseTestInput()
				if len(w.Stops) > 0 {
					st := w.Stops[0]
					if st.Combo.Active && st.Combo.ComboIndex < 4 && tick%7 == 0 {
						in.ActionDir = st.Combo.Sequence[st.Combo.ComboIndex]
					} else if !st.Minigame.Completed && st.Minigame.BeatCooldown <= 0 && st.Minigame.BeatCursor > .47 && st.Minigame.BeatCursor < .53 {
						in.ActionDir = ActionUp
					}
				}
				w.Update(in, dt)
			}
			if !w.FirstBoardingDone || w.GirlsBoarded == 0 || w.Police.Stars != 0 {
				t.Fatalf("first ride failed at pace %.2f seed %d", speed, seed)
			}
		}
	}
}
