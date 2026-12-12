package game

import (
	"math/rand"
	"testing"
)

func TestLinesAimAtCapacity(t *testing.T) {
	for _, campus := range []bool{false, true} {
		for _, capacity := range []int{1, 2, 12} {
			w := NewWorldWithSeed(101)
			x, y := float32(595), float32(310)
			if campus {
				w = NewCampusWorld(101)
				x, y = 610, 295
			}
			w.Player.MaxMultiHook = capacity
			fb := w.EvaluateAim(x, y)
			if capacity == 1 && (fb.Seats != 1 || fb.Matches != 0 || fb.SynergyCount != 1) {
				t.Fatalf("incorrect match %+v", fb)
			}
			w.tryThrowBusStop(x, y)
			st := w.Stops[0]
			if len(st.HookedGirlIDs) != fb.Seats || st.SynergyActive != (fb.Matches > 0) {
				t.Fatal(campus, capacity, fb)
			}
			for k, id := range st.HookedGirlIDs {
				if w.Girls[fb.Targets[k]].ID != id {
					t.Fatal("different rider")
				}
			}
		}
	}
	w := NewCampusWorld(101)
	w.Player.MaxMultiHook = 2
	w.Girls = nil
	for i := 0; i < 24; i++ {
		w.Girls = append(w.Girls, NewGirl(i, 650+float32(23-i), 320, Lecturer, i == 23, w.rng))
	}
	w.Boss.Spawn(BossRector, 650, 320)
	f := w.EvaluateAim(650, 320)
	if f.Seats != 2 || f.Targets[0] != 23 || f.Targets[1] != 22 || !f.IncludesBoss || f.RidersVIP != 1 {
		t.Fatal(f)
	}
}

func TestLinesFirstTour(t *testing.T) {
	for i := int64(1); i <= 30; i++ {
		for _, w := range []*World{NewWorldWithSeed(i), NewCampusWorld(i)} {
			w.FirstTour()
			seen := map[BossKind]bool{}
			for _, k := range w.BossSchedule {
				if seen[k] {
					t.Fatal("duplicate")
				}
				seen[k] = true
			}
			if !seen[w.Line.Spotlight[0]] || !seen[w.Line.Spotlight[1]] || w.BossSchedule[3] != w.Line.Final {
				t.Fatal(w.BossSchedule)
			}
		}
	}
}

func TestLinesDirectPass(t *testing.T) {
	for _, tc := range []struct {
		arch              Archetype
		boss, match, skip bool
	}{{Lecturer, false, true, true}, {Lecturer, true, true, false}, {Musician, false, true, false}, {Caretaker, false, false, false}} {
		w := NewCampusWorld(101)
		w.ExpressFrom = Musician
		w.ExpressTime = 5
		s := NewBusStop(100, w.Player.X, w.Player.Y, tc.arch, 1, false, false, false, w.rng)
		s.SynergyActive = tc.match
		s.HookedBoss = tc.boss
		w.Stops = append(w.Stops, s)
		w.updateStops(1.0/60, ActionNone, false)
		if (len(w.Buses) == 1) != tc.skip || (w.Trial == nil) != tc.skip || (w.ExpressTime == 0) != tc.skip {
			t.Fatal(tc)
		}
	}
}

func TestLinesGestures(t *testing.T) {
	for _, pace := range []float32{1, .85, .7} {
		for seed := int64(0); seed < 24; seed++ {
			t1 := newTrial(Volleyball, rand.New(rand.NewSource(seed)), "")
			for j := 0; !t1.Finished(); j++ {
				in := baseTestInput()
				if j%15 == int(seed)%15 {
					in.ActionDir = ActionDown
				}
				t1.tick(in, pace/60)
			}
			if t1.Percent >= 60 {
				t.Error("blind tapping", seed, pace)
			}
			t2 := newTrial(Volleyball, rand.New(rand.NewSource(seed)), "")
			for !t2.Finished() {
				in := baseTestInput()
				if t2.Elapsed >= t2.Beat(t2.Step) {
					in.ActionDir = ActionDown
				}
				t2.tick(in, pace/60)
			}
			if t2.Percent != 100 {
				t.Fatal(seed, pace, t2.Percent)
			}
		}
	}
	rng := rand.New(rand.NewSource(11))
	single := 0
	for i := 0; i < 300; i++ {
		v := newTrial(Caretaker, rng, "")
		for x := float32(20); x <= 620; x += 5 {
			v.wipe(x, 180)
		}
		if v.Percent >= 60 {
			single++
		}
		c := newTrial(Caretaker, rng, "")
		for j := 24; j < 128; j++ {
			c.tick(campusInput(c, j), 1.0/60)
		}
		if c.Percent < 90 {
			t.Fatal("two passes", i, c.Percent)
		}
	}
	if single > 30 {
		t.Fatal(single)
	}
}
func TestLinesCampusStamps(t *testing.T) {
	w := NewCampusWorld(22)
	cash := w.Player.Cash
	for _, s := range w.Stamps {
		if !w.isClearPickupPos(s.X, s.Y) {
			t.Fatal("blocked", s)
		}
		w.Player.X, w.Player.Y = s.X, s.Y
		w.visitStamps()
		w.visitStamps()
	}
	if w.StampsFound != 4 || w.Player.Cash-cash != 80 {
		t.Fatal("stamp rewards")
	}
}

func TestLinesNoRepeatedPhrase(t *testing.T) {
	w := NewCampusWorld(123)
	w.Lab = true
	previous := [5]int{}
	for i := 0; i < 75; i++ {
		w.PracticeTrial(Musician)
		if previous == w.Trial.Notes {
			t.Fatal("repeated phrase")
		}
		previous = w.Trial.Notes
		w.Trial = nil
	}
}

func TestLinesStickWriting(t *testing.T) {
	for _, word := range writingWords {
		v := &CampusTrial{Kind: Lecturer, Word: word}
		v.makeGuide()
		v.Duration = v.writingTime()
		v.X, v.Y = v.Guide[0].X, v.Guide[0].Y
		// Advance along the complete path, lifting between strokes.
		for _, pt := range v.Guide {
			for i := 0; i < 100 && !v.Finished(); i++ {
				x, y, dist := normalize2D(pt.X-v.X, pt.Y-v.Y)
				in := baseTestInput()
				in.ActionHeld = !pt.Start || dist <= 1
				speed := penSpeed
				if !in.ActionHeld {
					speed = 340
				}
				if dist > 1 {
					in.MoveX = x * min(1, dist*60/speed)
					in.MoveY = y * min(1, dist*60/speed)
				}
				v.tick(in, 1.0/60)
				if dist <= (penSpeed/60) && in.ActionHeld {
					break
				}
			}
		}

		if v.Percent < 95 || !v.HasVirtualTime {
			t.Errorf("%s reached %d%% at %.2f", word, v.Percent, v.Elapsed)
		}
	}
}
