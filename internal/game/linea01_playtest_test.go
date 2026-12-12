//go:build playtest

package game

import "testing"

func TestLinea01Playtest(t *testing.T) {
	// Exercise both fast taps and four inputs per second. During a normal
	// run the bot holds Chronos in exposed combos to dodge pressure.
	for _, route := range []struct {
		rush       bool
		cadence    int
		useChronos bool
	}{
		{false, 5, true}, {true, 5, false}, {false, 15, true}, {true, 15, true},
	} {
		rush := route.rush
		w := NewWorldWithOptions(101, rush)
		for tick := 0; tick < 60*720 && !w.Victory && !w.GameOver; tick++ {
			w.Update(linea01Input(w, tick, route.cadence, route.useChronos), 1.0/60)
			w.DrainEvents()
		}
		t.Logf("cadence=%d rush=%v victory=%v time=%.1f boarded=%d score=%d bosses=%d hp=%v", route.cadence, rush, w.Victory, w.RunTime, w.GirlsBoarded, w.Score, w.BossesDefeated, w.Player.HP)
		want := 4
		if rush {
			want = 6
		}
		if !w.Victory || w.BossesDefeated != want || w.GirlsBoarded == 0 {
			t.Errorf("expected a win after %d bosses (rush=%t)", want, rush)
		}
	}
}

// This opt-in test uses only player inputs. Review the route after balance changes.
func linea01Input(w *World, tick, cadence int, useChronos bool) InputState {
	in := baseTestInput()
	p := &w.Player
	if w.PendingLevelUp {
		in.ChooseUpgrade = 0
		for _, kind := range []UpgradeKind{UpgradeMaxStops, UpgradeRange, UpgradeMultiHook, UpgradeMinigameTurbo, UpgradePerfectNova, UpgradeCooldown, UpgradeDashKatana, UpgradeVitality} {
			for i, card := range w.UpgradeChoices {
				if card.Kind == kind {
					in.ChooseUpgrade = i
				}
			}
		}
		return in
	}
	if w.ShopMenu.Active || w.SlotModal.Active {
		in.CancelJustPressed = true
		return in
	}

	tx, ty, active := linea01Target(w, &in, tick, cadence, useChronos)
	dx, dy, d := normalize2D(tx-p.X, ty-p.Y)
	if d > 65 || !active {
		in.MoveX, in.MoveY = dx, dy
	}

	if !p.IsInvulnerable() {
		linea01Dodge(w, &in, dx, dy)
	}
	return in
}

func linea01Target(w *World, in *InputState, tick, cadence int, useChronos bool) (float32, float32, bool) {
	p := &w.Player
	var tx, ty float32
	active := false
	if st := w.FocusedStop(); st != nil {
		in.ChronosHeld = useChronos && st.Combo.Active && !p.IsInvulnerable()
		tx, ty = st.X, st.Y
		active = true
		if st.Combo.Active {
			if st.Combo.ComboIndex < 4 && tick%cadence == 0 {
				in.ActionDir = st.Combo.Sequence[st.Combo.ComboIndex]
			}
		} else if !st.Minigame.Completed && st.Minigame.BeatCooldown <= 0 && st.Minigame.BeatCursor > .46 && st.Minigame.BeatCursor < .54 {
			in.ActionDir = ActionUp
		}
	}
	if !active {
		best := float32(1e8)
		tx, ty = p.X, p.Y
		for i := range w.Girls {
			g := &w.Girls[i]
			if g.IsVIP || g.HookedByStop >= 0 {
				continue
			}
			d := distSq(p.X, p.Y, g.X, g.Y)
			if g.Arch != ArchEmo {
				d *= 4
			}
			if d < best {
				best = d
				tx, ty = g.X, g.Y
			}
		}
		if w.Boss.Active {
			tx, ty = w.Boss.X, w.Boss.Y
			best = 0
		}
		if best < 1e8 && distSq(p.X, p.Y, tx, ty) < 106*106 && p.CanThrowStop(0) && tick%4 == 0 {
			in.ThrowJustPressed = true
			in.AimWorldX, in.AimWorldY = tx, ty
		}
		if p.HP < p.MaxHP && !w.Boss.Active {
			near := float32(270 * 270)
			for _, h := range w.HealPickups {
				hx, hy := float32(h.X), float32(h.Y)
				d := distSq(hx, hy, p.X, p.Y)
				if d < near {
					tx, ty = hx, hy
					near = d
				}
			}
		}
	}

	return tx, ty, active
}

// Sample the next 150 ms for each movement direction and dash if all paths are risky.
func linea01Dodge(w *World, in *InputState, dx, dy float32) {
	p := &w.Player
	bestCost := float32(1e9)
	wantX, wantY := p.X+in.MoveX*22, p.Y+in.MoveY*22
	for _, dir := range [][2]float32{{dx, dy}, {0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {.707, .707}, {-.707, .707}, {.707, -.707}, {-.707, -.707}} {
		cost := distSq(wantX, wantY, p.X+dir[0]*22, p.Y+dir[1]*22)
		for _, b := range w.Bullets.Items[:w.Bullets.Count] {
			if distSq(p.X, p.Y, b.X, b.Y) > 90*90 {
				continue
			}
			for _, dt := range []float32{.03, .06, .09, .12, .15} {
				gap := distSq(p.X+dir[0]*180*dt, p.Y+dir[1]*180*dt, b.X+b.VX*dt, b.Y+b.VY*dt)
				if gap < 18*18 {
					cost += (18*18 - gap) * 5
				}
				if gap < 12*12 {
					cost += 5000
				}
			}
		}
		if cost < bestCost {
			in.MoveX, in.MoveY = dir[0], dir[1]
			bestCost = cost
		}
	}
	if bestCost >= 5000 && p.DashCooldown <= 0 {
		in.DashJustPressed = true
	}

}
