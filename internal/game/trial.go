package game

import (
	"math"
	"math/rand"
)

const (
	penSpeed = float32(235)
	CueNote  = 0 // four pitches, one per lane
	CueBall  = 4
	CuePen   = 5
	CueSpray = 6
	CueCloth = 7
	CueMiss  = 8
	DirtW    = 160
	DirtH    = 90
)

type Point struct{ X, Y float32 }
type InkPoint struct {
	Point
	Start bool
}
type GuideDot struct {
	Point
	Done, Start, IsDot bool
}
type CampusTrial struct {
	StopID                                  int
	Kind                                    Archetype
	Affinity, Lab                           bool
	HasVirtualTime                          bool
	Elapsed, Duration, ResultTime, Bonus    float32
	Percent, Pass                           int
	X, Y                                    float32
	ToolDown, Virtual, Sprayed, WaitRelease bool
	SprayAt                                 float32
	SprayOrigin                             Point
	prev                                    Point
	soundDelay                              float32
	// The phrase is timed by the same clock that emits its audio cues.
	Notes                [5]int
	Phrase               int
	BeatTimes            [5]float32
	ResultDuration       float32
	Step, Played, Points int
	Feedback             string
	Flash                float32
	Word                 string
	Guide                []GuideDot
	Ink                  []InkPoint
	covered, outside     int
	Dirt                 []byte
	Total, Removed       int
}

func newTrial(a Archetype, r *rand.Rand, last string) *CampusTrial {
	t := &CampusTrial{Kind: a, Duration: 3.4, Pass: Lines[1].TrialPass, Elapsed: -.4, X: 320, Y: 180}
	switch a {
	case Musician:
		t.setPhrase(r.Intn(len(phrases)))
		t.Duration = 3.12
	case Volleyball:
		t.BeatTimes = [5]float32{.78, 1.63 + float32(r.Intn(4))*.08, 2.65 + float32(r.Intn(4))*.065}
		t.Duration = t.BeatTimes[2] + .35
	case Lecturer:
		words := writingWords
		for t.Word == "" || t.Word == last {
			t.Word = words[r.Intn(len(words))]
		}
		t.makeGuide()
		t.X, t.Y = t.Guide[0].X, t.Guide[0].Y
		t.Duration = t.writingTime()
	case Caretaker:
		t.makeDirt(r)
		t.X, t.Y = 136, 126
	}
	return t
}

func (t *CampusTrial) Finished() bool {
	return t.Elapsed >= t.Duration || (t.Kind == Lecturer && t.covered == len(t.Guide)) || t.Percent >= 100 || t.Kind == Volleyball && t.Step == 3 || t.Kind == Musician && t.Step == 5
}
func (t *CampusTrial) Grade() string {
	for i, n := range []int{98, 95, 90, 80, 70, 60, 0} {
		if t.Percent >= n {
			return [...]string{"A++", "A+", "A", "B", "C", "D", "F"}[i]
		}
	}
	return "F"
}
func (t *CampusTrial) Beat(i int) float32 {
	return t.BeatTimes[i]
}
func (t *CampusTrial) Window() float32 {
	if t.Kind == Volleyball {
		return .22 + min(.07, t.Bonus*.045)
	}
	return .17 + min(.06, t.Bonus*.038)
}
func (t *CampusTrial) tick(in InputState, dt float32) int {
	t.Elapsed += dt
	t.Flash = max(0, t.Flash-dt)
	t.soundDelay -= dt
	if t.Kind == Musician || t.Kind == Volleyball {
		return t.playBeat(in)
	}
	if t.WaitRelease {
		t.WaitRelease = in.MouseHeld || in.ActionHeld
		if t.WaitRelease {
			return -1
		}
	}
	down := in.MouseHeld
	if !t.Virtual && !down && in.ActionHeld {
		if len(t.Ink) == 0 && !t.Sprayed {
			if t.Kind == Lecturer {
				t.X, t.Y = t.Guide[0].X, t.Guide[0].Y
			} else {
				t.X, t.Y = 136, 126
			}
		}
		t.Virtual = true
	}
	if in.MouseLeftJustPressed || in.MouseHeld {
		t.Virtual = false
	}
	if t.Virtual {
		speed := penSpeed
		if !in.ActionHeld {
			speed = 340
		}
		if t.Kind == Caretaker {
			speed = 420
		}
		t.X = clamp32(t.X+in.MoveX*speed*dt, 12, 628)
		t.Y = clamp32(t.Y+in.MoveY*speed*dt, 75, 285)
		down = in.ActionHeld
		if !t.HasVirtualTime && in.ActionHeld {
			t.Duration += 2.5
			if t.Kind == Lecturer && len(t.Guide) >= 200 {
				t.Duration += .65
			}
			t.HasVirtualTime = true
		}
	} else {
		t.X, t.Y = clamp32(in.MouseScreenX, 0, 639), clamp32(in.MouseScreenY, 0, 359)
	}
	if !down {
		t.ToolDown = false
		return -1
	}
	if t.Elapsed < 0 && !in.MouseLeftJustPressed && !t.ToolDown {
		return -1
	}
	now := Point{t.X, t.Y}
	start := !t.ToolDown || in.MouseLeftJustPressed
	if start {
		t.prev = now
	}
	t.ToolDown = true
	dist := float32(math.Hypot(float64(now.X-t.prev.X), float64(now.Y-t.prev.Y)))
	if !start && dist < 1 {
		return -1
	}
	if t.Kind == Lecturer {
		t.Ink = append(t.Ink, InkPoint{now, start})
	}
	// Interpolate across rapid mouse motions so that coverage is frame-rate independent.
	n := max(1, int(math.Ceil(float64(dist)/3)))
	if t.Kind == Caretaker {
		n = max(1, int(dist/12))
	}
	for i := 1; i <= n; i++ {
		f := float32(i) / float32(n)
		x, y := t.prev.X+(now.X-t.prev.X)*f, t.prev.Y+(now.Y-t.prev.Y)*f
		if t.Kind == Lecturer {
			t.trace(x, y)
		} else if !start {
			t.wipe(x, y)
		}
	}
	t.prev = now

	if t.Kind == Caretaker && !t.Sprayed {
		t.Sprayed = true
		t.SprayAt = t.Elapsed
		t.SprayOrigin = now
		return CueSpray
	}
	if t.soundDelay <= 0 {
		t.soundDelay = .115
		if t.Kind == Lecturer {
			return CuePen
		}
		return CueCloth
	}
	return -1
}

func (t *CampusTrial) playBeat(in InputState) int {
	music := t.Kind == Musician
	count := 3
	if music {
		count = 5
	}
	cue := -1
	if music && t.Played < count && t.Elapsed >= t.Beat(t.Played) {
		cue = t.Notes[t.Played]
		t.Played++
	}
	if t.Step >= count {
		return cue
	}
	delta := t.Elapsed - t.Beat(t.Step)
	pressed := in.ActionDir != ActionNone || in.MouseLeftJustPressed
	// The first attempt in the approach counts. Early taps cannot be retried on the same touch.
	if !music && pressed && delta >= -.62 && delta < -t.Window() {
		t.Feedback = "PRESTO"
		t.Step++
		t.Flash = .32
		return CueMiss
	}
	if delta < -t.Window() || (!pressed && delta <= t.Window()) {
		return cue
	}
	ok := pressed && delta <= t.Window()
	if music && ok {
		lane := in.ActionDir
		if in.MouseLeftJustPressed {
			if in.MouseScreenX < 152 || in.MouseScreenX >= 488 || in.MouseScreenY < 80 || in.MouseScreenY > 277 {
				return cue
			}
			lane = [4]int{ActionLeft, ActionDown, ActionUp, ActionRight}[int(in.MouseScreenX-152)/84]
		}
		ok = lane == t.Notes[t.Step]
	}
	if ok {
		t.Feedback = "PERFECT"
		pts := 100
		if math.Abs(float64(delta)) > .102 {
			pts = 85
			t.Feedback = "GOOD"
		}
		t.Points += pts
		if !music {
			cue = CueBall
		} else if t.Step == count-1 && t.Played < count {
			cue = t.Notes[t.Step]
			t.Played = count
		}
	} else {
		t.Feedback = "MISS"
		if cue < 0 {
			cue = CueMiss
		}
	}
	t.Step++
	t.Flash = .32
	t.Percent = (t.Points + count/2) / count
	return cue
}

// Quadratic strokes, local baseline y=60. A dot is its own pen lift.
var scriptLetters = map[rune][][]float32{
	'c': {{49, 31, 43, 12, 22, 25, 4, 36, 9, 53, 16, 70, 52, 48}},
	'i': {{19, 25, 0, 74, 37, 48}, {24, 8}},
	'a': {{47, 30, 31, 9, 14, 34, -1, 64, 21, 59, 39, 58, 50, 24, 30, 78, 64, 48}},
	'o': {{41, 24, 16, 15, 10, 43, 5, 68, 31, 58, 55, 47, 44, 25, 32, 14, 29, 25, 27, 37, 58, 33}},
	'l': {{3, 48, 48, 4, 29, -5, 18, -9, 10, 34, 2, 76, 43, 49}},
	'u': {{16, 24, -3, 75, 25, 55, 38, 47, 48, 24, 31, 76, 63, 48}},
	'n': {{15, 23, 10, 44, 5, 60, 38, 1, 47, 30, 34, 74, 64, 48}},
	's': {{47, 27, 40, 13, 19, 25, 2, 34, 32, 43, 53, 55, 21, 61, 7, 63, 5, 52}},
	'e': {{5, 46, 54, 38, 41, 23, 26, 13, 12, 37, -1, 76, 55, 48}},
	'r': {{3, 48, 23, 15, 16, 22, 9, 31, 30, 25, 45, 19, 34, 40, 26, 66, 54, 49}},
	'b': {{5, 48, 50, -7, 31, -5, 18, -5, 9, 41, 6, 71, 35, 55, 56, 31, 39, 25, 24, 20, 23, 34, 23, 45, 58, 36}},
}

func (t *CampusTrial) makeGuide() {
	advance := func(ch rune) float32 {
		switch ch {
		case 'i':
			return 39
		case 'l':
			return 46
		case 'a', 'u', 'n':
			return 65
		}
		return 57
	}
	width := float32(0)
	for _, c := range t.Word {
		width += advance(c)
	}
	scale := min(float32(1.7), 344/width)
	left := 320 - width*scale/2
	for _, c := range t.Word {
		for _, stroke := range scriptLetters[c] {
			first := true
			add := func(x, y float32) {
				p := Point{left + x*scale, 131 + y*scale}
				if n := len(t.Guide); n > 0 && !first {
					q := t.Guide[n-1]
					if distSq(q.X, q.Y, p.X, p.Y) < 10 {
						return
					}
				}
				t.Guide = append(t.Guide, GuideDot{Point: p, Start: first, IsDot: len(stroke) == 2})
				first = false
			}
			add(stroke[0], stroke[1])
			for i := 2; i < len(stroke); i += 4 {
				for j := 1; j <= 36; j++ {
					u := float32(j) / 36
					v := 1 - u
					add(v*v*stroke[i-2]+2*v*u*stroke[i]+u*u*stroke[i+2], v*v*stroke[i-1]+2*v*u*stroke[i+1]+u*u*stroke[i+3])
				}
			}
		}
		left += scale * advance(c)
	}
}
func (t *CampusTrial) trace(x, y float32) {
	radius := t.traceRadius()
	near := false
	missingDot := false
	for i := range t.Guide {
		p := &t.Guide[i]
		if distSq(x, y, p.X, p.Y) <= radius*radius {
			near = true
			if !p.Done {
				p.Done = true
				t.covered++
			}
		} else if p.IsDot && !p.Done {
			missingDot = true
		}
	}

	if !near {
		t.outside++
	}
	// Penalise stray ink by length, never reward retracing or waiting.
	t.Percent = max(0, 100*t.covered/len(t.Guide)-t.outside*48/len(t.Guide))
	if missingDot {
		t.Percent = max(0, t.Percent-5)
	}
}

func (t *CampusTrial) makeDirt(r *rand.Rand) {
	t.Dirt = make([]byte, DirtW*DirtH)
	style := r.Intn(5)
	layout := r.Intn(4)
	for i := 0; i < 8; i++ {
		col, row := i%4, i/4
		cx, cy := 22+col*38+r.Intn(7)-3, 31+row*26+r.Intn(3)-1
		switch layout {
		case 1:
			cy += col*2 - 3
		case 2:
			cy += 3 - col*2
		case 3:
			cx += 4 * (1 - 2*row)
			cy += (col%2*2 - 1) * 3
		}
		for y := -13; y <= 13; y++ {
			for x := -16; x <= 16; x++ {
				d := x*x + y*y
				v := byte(0)
				switch (style + i) % 5 {
				case 3: // Chalk loop
					if x*x < 120 && math.Abs(float64(y-((x+12)%6-3)-x/3)) <= 1 {
						v = 4
					}
				case 4: // Palm and four fingers
					if x*x+(y-4)*(y-4) < 42 || y < 1 && y > -11+x*x/13 && x >= -6 && x <= 5 && (x+6)%3 < 2 || (x+7)*(x+7)+y*y < 8 {
						v = 5
					}
				case 0:
					if d > 58 && d < 105 {
						v = 1
					}
				case 1:
					if x*x+(y-4)*(y-4) < 42 || (y < 0 && y > -12+(x*x)/12 && x >= -6 && x <= 6 && (x+7)%3 != 0) || (x+8)*(x+8)+y*y < 8 {
						v = 2
					}
				case 2:
					if x*x*2+y*y*5 < 234+r.Intn(100) {
						v = 3
					}
				}
				if v == 0 && d < 160 && r.Intn(22) == 0 {
					v = 1
				}
				if v != 0 {
					idx := (cy+y)*DirtW + cx + x
					if t.Dirt[idx] == 0 {
						t.Total++
					}
					t.Dirt[idx] = v
				}
			}
		}
	}
}
func (t *CampusTrial) wipe(x, y float32) {
	cx, cy := int(x)/4, int(y)/4
	radius := 13
	wide := radius + min(4, int(t.Bonus*5))
	for row := max(0, cy-radius); row <= min(DirtH-1, cy+radius); row++ {
		for col := max(0, cx-wide); col <= min(DirtW-1, cx+wide); col++ {
			k := row*DirtW + col
			if t.Dirt[k] != 0 && (cx-col)*(cx-col)*radius*radius+(cy-row)*(cy-row)*wide*wide <= radius*radius*wide*wide {
				t.Dirt[k] = 0
				t.Removed++
			}
		}
	}
	t.Percent = 100 * t.Removed / t.Total
	if t.Percent >= 97 {
		t.Percent = 100
		clear(t.Dirt)
	}
}

var writingWords = []string{"ciao", "io", "luna", "sole", "ora", "blu", "bus", "rosa", "casa", "uno", "sale", "luce", "lira", "loro"}

// The final beat stays inside the same short round for all phrase variants.
var phrases = [...][5]int{{3, 2, 0, 1, 2}, {0, 1, 2, 1, 3}, {2, 0, 3, 2, 1}, {1, 3, 0, 2, 0},
	{1, 0, 1, 3, 2}, {2, 3, 2, 1, 0}, {3, 0, 2, 0, 1}, {0, 3, 1, 2, 0}, {1, 2, 3, 0, 3}, {2, 1, 0, 3, 2}, {3, 1, 2, 3, 0}, {0, 2, 1, 3, 1}}

func (t *CampusTrial) setPhrase(index int) {
	t.Phrase = index
	t.Notes = phrases[index]
	t.BeatTimes = [...][5]float32{{.76, 1.26, 1.76, 2.26, 2.76}, {.72, 1.14, 1.8, 2.22, 2.76}, {.72, 1.34, 1.76, 2.34, 2.76}}[index%3]
}
func (t *CampusTrial) traceRadius() float32 {
	r := float32(11) + min(4, t.Bonus*3)
	if t.Virtual {
		r += 6
	}
	return r
}
func (t *CampusTrial) NearGuide(p Point) bool {
	r := t.traceRadius()
	for _, q := range t.Guide {
		if distSq(q.X, q.Y, p.X, p.Y) <= r*r {
			return true
		}
	}
	return false
}
func (t *CampusTrial) writingTime() float32 {
	return min(float32(4.4), max(float32(2.9), float32(len(t.Guide))/54+.2))
}
