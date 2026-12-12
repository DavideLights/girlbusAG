package game

import "testing"

func TestGuidedPracticeFromInputs(t *testing.T) {
	for _, speed := range []float32{1, .85, .7} {
		w := NewTutorialWorld(nil)
		dt := speed / 60
		advance := func(in InputState) { w.Update(in, dt) }
		g := w.Girls[0]
		for i := 0; i < 1200; i++ {
			advance(baseTestInput())
		}
		if w.Girls[0].X != g.X || w.Girls[0].Y != g.Y || w.Bullets.Count > 0 {
			t.Fatalf("practice must allow time to read %v %v %v %v bullets=%v",g.X,g.Y,w.Girls[0].X,w.Girls[0].Y,w.Bullets.Count)
		}
		in := baseTestInput()
		in.MoveX = 1
		advance(in)
		in = baseTestInput()
		in.ThrowJustPressed = true
		in.AimWorldX, in.AimWorldY = 340, 250
		advance(in)
		if w.TutThrewStop || w.ActiveStopCount() != 0 || !w.Player.CanThrowStop(0) {
			t.Fatal("practice miss should allow immediate retry")
		}
		in.AimWorldX, in.AimWorldY = g.X, g.Y
		advance(in)
		if len(w.Stops) != 1 || !w.Stops[0].PlayerInside {
			t.Fatal("first target must be within the circle")
		}
		for tick := 0; tick < 600 && !w.TutBoardedBus; tick++ {
			in = baseTestInput()
			if len(w.Stops) > 0 {
				st := w.Stops[0]
				if st.Combo.Active && st.Combo.ComboIndex < 4 && tick%25 == 0 {
					in.ActionDir = st.Combo.Sequence[st.Combo.ComboIndex]
				} else if !st.Minigame.Completed && st.Minigame.BeatCooldown <= 0 && st.Minigame.BeatCursor > .47 && st.Minigame.BeatCursor < .53 {
					in.ActionDir = ActionUp
				}
			}
			advance(in)
		}
		if !w.TutBoardedBus || w.PracticeComplete() {
			t.Fatalf("expected the shop objective at speed %.2f", speed)
		}
		shop := w.Shops[len(w.Shops)-1]
		for tick := 0; tick < 200 && !w.ShopMenu.Active; tick++ {
			in = baseTestInput()
			if w.PendingLevelUp {
				in.ChooseUpgrade = 0
			} else if distSq(shop.X, shop.Y, w.Player.X, w.Player.Y) > 50*50 {
				in.MoveX, in.MoveY, _ = normalize2D(shop.X-w.Player.X, shop.Y-w.Player.Y)
			} else {
				in.InteractJustPressed = true
			}
			advance(in)
		}
		if !w.ShopMenu.Active {
			t.Fatal("could not walk to the indicated shop")
		}
		in = baseTestInput()
		in.ShopAction = ShopActionHeal
		advance(in)
		in = baseTestInput()
		in.CancelJustPressed = true
		advance(in)
		if !w.PracticeComplete() || w.ShopMenu.Active || w.Player.EspressoBuys != 1 {
			t.Fatal("coffee did not complete practice")
		}
	}
}
