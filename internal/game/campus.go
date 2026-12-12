package game

// Each line uses the same four hotbar slots and tactical ranges. The campus
// replaces their occupants, trials and scoring without expanding the city pool.
const CampusID = "campus"
const (
	Musician Archetype = iota
	Volleyball
	Lecturer
	Caretaker
)
const (
	CampusPillar PropKind = PropBooks + 1 + iota
	CampusDesk
	CampusSofa
	CampusBoard
	CampusPlant
)

var CampusNames = [ArchCount]string{"Musicista", "Pallavolista", "Professoressa", "Bidello"}

func (w *World) IsCampus() bool { return w.MapID == CampusID }

func CampusMap() MapDef {
	l := DistrictLayout{
		BusBays:  []Rect{{172, 163, 105, 38}, {1003, 163, 105, 38}, {466, 470, 105, 38}, {709, 470, 105, 38}},
		ZTLZones: []Rect{{90, 450, 136, 54}, {572, 130, 136, 54}, {1054, 450, 136, 54}, {572, 562, 136, 54}},
	}
	for _, p := range [][2]float32{{376, 276}, {904, 276}, {376, 536}, {904, 536}} {
		l.Shops = append(l.Shops, VendingShop{X: p[0], Y: p[1], Radius: 60, BribeCost: 100})
		l.SlotMachines = append(l.SlotMachines, SlotMachine{X: p[0], Y: p[1] + 70, Radius: 50, SpinCost: 35})
	}
	add := func(kind PropKind, x, y, w, h, foot float32) {
		l.Props = append(l.Props, MapProp{Kind: kind, X: x - w/2, Y: y - h, W: w, H: h, SortY: y, Solid: true, CollideRect: Rect{x - w/2 + 3, y - foot, w - 6, foot}})
	}
	for _, side := range []float32{-1, 1} {
		for _, y := range []float32{162, 442, 636} {
			add(CampusPillar, 640+side*318, y, 40, 76, 21)
			add(CampusPillar, 640+side*552, y, 40, 76, 21)
		}
		for _, y := range []float32{260, 545} {
			add(CampusDesk, 640+side*423, y, 104, 48, 31)
			add(CampusPlant, 640+side*494, y, 29, 44, 12)
		}
		add(CampusSofa, 640+side*462, 395, 94, 43, 24)
		add(CampusPlant, 640+side*523, 395, 29, 44, 12)
		add(CampusSofa, 640+side*194, 615, 94, 43, 24)
		add(CampusBoard, 640+side*182, 290, 84, 66, 14)
		add(CampusPlant, 640+side*124, 290, 29, 44, 12)
		add(CampusPlant, 640+side*252, 618, 29, 44, 12)
		add(CampusPillar, 640+side*155, 460, 40, 76, 21)
	}
	return MapDef{ID: CampusID, NameIT: Lines[1].Name, SubtitleIT: "Atrio del campus", Width: ArenaWidth, Height: ArenaHeight, UnlockedArchs: []Archetype{Musician, Volleyball, Lecturer, Caretaker}, ChestSpots: [][2]float32{{122, 326}, {640, 525}, {1158, 326}}, Layout: l}
}

func NewCampusWorld(seed int64) *World { return newDistrict(seed, false, CampusMap()) }

func (w *World) beginTrial(st *BusStop) {
	t := newTrial(st.Arch, w.rng, w.lastWord)
	if st.Arch == Lecturer {
		w.lastWord = t.Word
	}
	if t.Kind == Musician {
		if t.Phrase+1 == w.lastPhrase {
			t.setPhrase((t.Phrase + 1) % len(phrases))
		}
		w.lastPhrase = t.Phrase + 1
	}
	t.StopID = st.ID
	t.Affinity = st.SynergyActive
	t.Bonus = w.Player.MinigameSpeedMult() - 1 + st.Minigame.Progress
	if st.SynergyActive {
		t.Bonus += .25
	}
	if st.InBusBay {
		t.Bonus += .4
	}
	if st.HookedBoss && w.Boss.Kind == BossProfessor {
		t.Pass = w.Line.ExamPass
	}
	if st.Arch == Lecturer || st.Arch == Caretaker {
		t.Duration += min(1.5, t.Bonus)
	}
	t.Lab = w.Lab
	w.Trial = t
	w.Player.ThrowBufferTimer = 0
	w.HitStopTimer = 0
	w.ScreenShake = 0
}

func (w *World) updateTrial(in InputState, dt float32) {
	t := w.Trial
	if !w.Lab {
		w.TrialTime += dt
	}
	if t.ResultTime == 0 {
		if cue := t.tick(in, dt); cue >= 0 {
			w.emitEvent(EventCampusSound, cue, false)
		}
		if t.Finished() {
			t.ResultDuration = .72
			if !w.Lab && t.Percent >= t.Pass && t.Kind != Lecturer {
				t.ResultDuration = .32
				if t.Kind == Volleyball {
					t.ResultDuration = .49
				}
			}
			t.ResultTime = t.ResultDuration
			if t.Percent >= t.Pass {
				w.emitEvent(EventComboStep, 3, false)
			} else if w.Lab {
				w.emitEvent(EventMinigameMiss, 0, false)
			}
		}
		return
	}
	t.ResultTime -= dt
	if t.ResultTime > 0 {
		return
	}
	w.Trial = nil
	if w.Lab {
		w.LabBest[t.Kind] = max(w.LabBest[t.Kind], t.Percent)
		return
	}
	w.Player.InvulnTimer = max(w.Player.InvulnTimer, .72)
	w.Player.DashBufferTimer = 0
	for i := range w.Stops {
		s := &w.Stops[i]
		if s.ID != t.StopID || !s.Active {
			continue
		}
		w.TrialBest[t.Kind] = max(w.TrialBest[t.Kind], t.Percent)
		if t.Percent < t.Pass {
			w.failStop(s, false)
			w.Player.ReduceStopCooldown(2)
			return
		}

		if t.Percent >= 90 && t.Affinity && !s.HookedBoss {
			w.ExpressTime = 8
			w.ExpressFrom = s.Arch
		}
		if t.Kind == Musician && t.Percent == 100 {
			w.Encore = 1.5
			w.Player.InvulnTimer = max(w.Player.InvulnTimer, 1.5)
		}
		w.callShuttle(s, t.Percent)
		return
	}
}

func (w *World) callShuttle(s *BusStop, percent int) {
	s.BusRushTriggered = true
	s.Minigame.Completed = true
	s.CampusScore = percent
	w.Player.ReduceStopCooldown(.65)
	w.Player.ChronosMeter = min(w.Player.ChronosMax, w.Player.ChronosMeter+float32(percent)/5)
	b := NewNeonBus(s)
	b.PortalIn = max(float32(-16), s.X-216)
	b.PortalOut = min(float32(ArenaWidth+16), s.X+216)
	b.X = b.PortalIn - 112
	b.Speed = 555
	w.Buses = append(w.Buses, b)
	w.emitEvent(EventBusRush, int(s.Arch), false)
}

// PracticeTrial reuses the scoring, input and sound path without touching profile data.
func (w *World) PracticeTrial(a Archetype) {
	if w.Lab && w.IsCampus() && a >= 0 && a < ArchCount && w.Trial == nil {
		w.beginTrial(&BusStop{Arch: a})
	}
}
