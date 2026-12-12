//go:build playtest

package game

import "testing"

func TestCampusPlaytest(t *testing.T) {
	w := NewCampusWorld(101)
	step := 0
	ticks := 0
	for tick := 0; tick < 60*1000 && !w.Victory && !w.GameOver; tick++ {
		ticks++
		var in InputState
		if w.Trial != nil {
			in = campusInput(w.Trial, step)
			step++
		} else {
			in = linea01Input(w, tick, 15, true)
			if in.ThrowJustPressed && !w.Boss.Active {
				for _, g := range w.Girls {
					if g.X == in.AimWorldX && g.Y == in.AimWorldY {
						in.SelectArchetype = int(g.Arch)
						break
					}
				}
			}
			if w.Boss.Active {
				in.SelectArchetype = int(Musician)
			}
			step = 0
		}
		w.Update(in, 1.0/60)
		w.DrainEvents()
	}
	t.Logf("seconds=%d time=%.1f boarded=%d score=%d bosses=%d hp=%v", ticks/60, w.RunTime, w.GirlsBoarded, w.Score, w.BossesDefeated, w.Player.HP)
	if !w.Victory || w.BossesDefeated != 4 || w.GirlsBoarded == 0 {
		t.Error("could not finish the university route")
	}
}
