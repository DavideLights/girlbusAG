package game

import "fmt"

type DistrictCat struct {
	X, Y  float32
	Found bool
}

func (w *World) ExploreDistrict() bool { return !w.TutorialMode && !w.BossRushMode && len(w.Cats) > 0 }

// This detour is optional. No extra keys, modal windows or draws from the run RNG.
func (w *World) visitCats() {
	if !w.ExploreDistrict() || w.CatsFound == len(w.Cats) || w.GameOver {
		return
	}
	names := [...]string{"Moka", "Pesto", "Pixel", "Gondola"}
	for i := range w.Cats {
		c := &w.Cats[i]
		if c.Found || distSq(c.X, c.Y, w.Player.X, w.Player.Y) > 30*30 {
			continue
		}
		c.Found = true
		w.CatsFound++
		complete := w.CatsFound == len(w.Cats)
		reward := 10
		if complete {
			reward += 40
		}
		w.Player.Cash += reward
		w.emitEvent(EventCatFound, i, complete)
		w.addPopup(c.X, c.Y-27, fmt.Sprintf("MIAO! +$%d", reward), 1)
		if complete {
			w.ShowQuip("LINEA 01", "Tutti a bordo! Il capotreno ha i baffi.", 1, 3)
		} else if w.QuipTimer <= 0 {
			w.ShowQuip(names[i%len(names)], fmt.Sprintf("Gatti del quartiere %d/%d   /   Mappa in pausa", w.CatsFound, len(w.Cats)), 1, 2.4)
		}
	}
}

func (w *World) visitStamps() {
	if !w.IsCampus() || w.Lab || w.GameOver || w.StampsFound == 4 {
		return
	}
	for i := range w.Stamps {
		s := &w.Stamps[i]
		if s.Found || distSq(s.X, s.Y, w.Player.X, w.Player.Y) > 32*32 {
			continue
		}
		s.Found = true
		w.StampsFound++
		w.Player.Cash += 10
		w.emitEvent(EventStampFound, i, w.StampsFound == 4)
		w.addWaveRing(s.X, s.Y, 60, 1)
		w.addPopup(s.X, s.Y-28, fmt.Sprintf("TIMBRO %d/4  +$10", w.StampsFound), 1)
		if w.StampsFound == 4 {
			w.Player.Cash += 40
			w.ShowQuip("LIBRETTO", "Quattro timbri! Lode e altri $40.", 1, 3)
		} else if !w.Boss.Active {
			w.ShowQuip("LIBRETTO", "Trova gli altri timbri sulla mappa in pausa.", 1, 2.4)
		}
	}
}
