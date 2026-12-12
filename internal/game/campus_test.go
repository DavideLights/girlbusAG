package game

import (
	"math/rand"
	"testing"
)

func campusInput(tr *CampusTrial, frame int) InputState {
	in := baseTestInput()
	switch tr.Kind {
	case Musician, Volleyball:
		if tr.Step < len(tr.Notes) && tr.Elapsed >= tr.Beat(tr.Step) {
			in.ActionDir = tr.Notes[tr.Step]
		}
	case Lecturer:
		if frame < len(tr.Guide) {
			p := tr.Guide[frame]
			in.MouseScreenX, in.MouseScreenY = p.X, p.Y
			in.MouseHeld = true
			in.MouseLeftJustPressed = p.Start
		}
	case Caretaker:
		if frame >= 24 {
			i := (frame - 24) % 104
			in.MouseHeld = true
			in.MouseLeftJustPressed = i == 0
			in.MouseScreenX = float32(30 + min(i, 104-i)*11)
			in.MouseScreenY = 128
			if i > 52 {
				in.MouseScreenY = 224
			}
		}
	}
	return in
}

func TestCampusStops(t *testing.T) {
	for k := 0; k < 4; k++ {
		w := NewCampusWorld(101)
		g := w.Girls[k]
		in := baseTestInput()
		in.SelectArchetype = k
		in.AimWorldX, in.AimWorldY = g.X, g.Y
		in.ThrowJustPressed = true
		w.Update(in, 1.0/60)
		for i := 0; i < 90 && w.Trial == nil; i++ {
			in = baseTestInput()
			in.MoveX, in.MoveY = (g.X-w.Player.X)/100, (g.Y-w.Player.Y)/100
			w.Update(in, 1.0/60)
		}
		tr := w.Trial
		if tr == nil || int(tr.Kind) != k || !tr.Affinity {
			t.Fatalf("missing encounter %d", k)
		}
		before := w.RunTime
		for i := 0; i < 400 && w.Trial != nil; i++ {
			w.Update(campusInput(tr, i), 1.0/60)
		}
		if w.RunTime != before || w.Player.InvulnTimer <= 0 || len(w.Buses) != 1 || tr.Percent != 100 {
			t.Fatalf("kind %d: score %d, time %f -> %f, buses %d", k, tr.Percent, before, w.RunTime, len(w.Buses))
		}
		bus := w.Buses[0]
		if bus.X >= bus.PortalIn || bus.PortalOut <= bus.PortalIn {
			t.Fatal("bad portal pair")
		}
		for i := 0; i < 120; i++ {
			w.Update(baseTestInput(), 1.0/60)
		}
		if w.GirlsBoarded == 0 || len(w.Buses) != 0 || w.Trial != nil {
			t.Fatalf("boarding failed %d", k)
		}
	}
}

func TestCampusPractice(t *testing.T) {
	w := NewCampusWorld(310)
	w.Lab = true
	last := ""
	for i := 0; i < 40; i++ {
		w.PracticeTrial(Archetype(i % 4))
		tr := w.Trial
		if tr.Kind == Lecturer {
			if last == tr.Word || len(tr.Guide) == 0 {
				t.Fatal("missing or repeated exercise")
			}
			last = tr.Word
		}
		for j := 0; j < 500 && w.Trial != nil; j++ {
			w.Update(campusInput(tr, j), 1.0/60)
		}
		if w.Trial != nil || w.LabBest[tr.Kind] != 100 || tr.Grade() != "A++" {
			t.Fatalf("practice %d %q score %d, dots=%d duration=%v", i, tr.Word, tr.Percent, len(tr.Guide), tr.Duration)
		}
		w.PracticeTrial(tr.Kind)
		miss := w.Trial
		if miss.Kind == Lecturer {
			if miss.Word == last {
				t.Fatal("immediate repeat")
			}
			last = miss.Word
		}
		for j := 0; j < 600 && w.Trial != nil; j++ {
			w.Update(baseTestInput(), 1.0/90)
		}
		if w.Trial != nil || miss.Percent != 0 || miss.Grade() != "F" || w.LabBest[tr.Kind] != 100 {
			t.Fatal("timeout or lost record")
		}
	}
	if w.RunTime != 0 || len(w.Buses) > 0 || w.Score != 0 || w.GirlsBoarded != 0 {
		t.Fatal("practice changed run")
	}
}

func TestCampusToolPrecision(t *testing.T) {
	rng := rand.New(rand.NewSource(20))
	tr := newTrial(Lecturer, rng, "")
	for _, d := range tr.Guide {
		tr.trace(d.X, d.Y)
	}
	if tr.Percent != 100 {
		t.Fatal("complete trace")
	}
	for i := 0; i < len(tr.Guide); i++ {
		tr.trace(11, 13)
	}
	if tr.Percent >= tr.Pass {
		t.Fatal("scribbling awarded")
	}
	tr = newTrial(Caretaker, rng, "")
	in := baseTestInput()
	in.MouseHeld = true
	in.MouseScreenX, in.MouseScreenY = 85, 130
	tr.WaitRelease = true
	for i := 0; i < 50; i++ {
		tr.tick(in, .016)
	}
	if tr.Sprayed {
		t.Fatal("click leaked through")
	}
	tr.tick(baseTestInput(), .016)
	if tr.tick(in, .016) != CueSpray {
		t.Fatal("missing spray")
	}
	for i := 0; i < 12; i++ {
		tr.tick(in, .016)
	}
	if tr.Removed != 0 {
		t.Fatal("stationary spray removed dirt")
	}
	in.MouseScreenX = 160
	tr.tick(in, .016)
	score := tr.Removed
	tr.tick(in, .016)
	if score == 0 || score != tr.Removed {
		t.Fatal("bad cloth coverage")
	}
	tr = newTrial(Lecturer, rng, "")
	tr.tick(baseTestInput(), .5)
	in = baseTestInput()
	in.ActionHeld = true
	tr.tick(in, .016)
	if !tr.Virtual || !tr.Guide[0].Done {
		t.Fatal("virtual pen lost start position")
	}
}

func TestCampusClockAndLanes(t *testing.T) {
	for _, pace := range []float32{1, .85, .7} {
		for seed := int64(0); seed < 20; seed++ {
			tr := newTrial(Musician, rand.New(rand.NewSource(seed)), "")
			played := 0
			for tick := 0; tick < 400 && !tr.Finished(); tick++ {
				in := baseTestInput()
				if tr.Elapsed >= tr.Beat(tr.Step) {
					lane := [4]int{2, 3, 1, 0}[tr.Notes[tr.Step]]
					in.MouseLeftJustPressed = true
					in.MouseScreenX = float32(194 + 84*lane)
					in.MouseScreenY = 224
				}
				if cue := tr.tick(in, pace/60); cue >= 0 {
					if played >= 5 || cue != tr.Notes[played] {
						t.Fatalf("note %d mismatch", played)
					}
					played++
				}
			}
			if played != 5 || tr.Percent != 100 {
				t.Fatalf("pace %v, seed %d: cues %d, score %d", pace, seed, played, tr.Percent)
			}
		}
	}
}

func TestCampusMissingDot(t *testing.T) {
	for _, word := range writingWords {
		tr := &CampusTrial{Word: word, Kind: Lecturer}
		tr.makeGuide()
		var dot *GuideDot
		for i := range tr.Guide {
			p := &tr.Guide[i]
			if p.IsDot {
				dot = p
				continue
			}
			if p.X < 129 || p.X > 545 || p.Y < 110 || p.Y > 260 {
				t.Fatalf("guide outside paper %q", word)
			}
			tr.trace(p.X, p.Y)
		}
		if dot != nil {
			if tr.Grade() == "A++" || tr.Percent == 100 {
				t.Fatal("missing dot got full marks")
			}
			tr.trace(dot.X, dot.Y)
		}
		if tr.Percent != 100 {
			t.Fatalf("incomplete %q", word)
		}
	}
}

func TestCampusFailedStopAndRetry(t *testing.T) {
	w := NewCampusWorld(1)
	g := w.Girls[0]
	in := baseTestInput()
	in.AimWorldX, in.AimWorldY = g.X, g.Y
	in.ThrowJustPressed = true
	w.Update(in, 1.0/60)
	if w.Trial == nil {
		t.Fatal("missing stop")
	}
	for frame := 0; frame < 350 && w.Trial != nil; frame++ {
		w.Update(baseTestInput(), 1.0/60)
	}
	if w.Trial != nil || len(w.Buses) != 0 || w.ActiveStopCount() != 0 || w.Girls[0].HookedByStop >= 0 || w.Player.InvulnTimer <= 0 {
		t.Fatal("failed trial left passenger hooked or player unsafe")
	}
	w.Boss.Kind = BossProfessor
	w.beginTrial(&BusStop{HookedBoss: true, Arch: Volleyball})
	if w.Trial.Pass != 75 {
		t.Fatal("exam threshold")
	}
}
