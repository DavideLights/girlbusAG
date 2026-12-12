package ui

import (
	"testing"

	"girlbusAG/internal/game"
	"girlbusAG/internal/input"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
)

func TestStationaryPointerDoesNotTakeKeyboardFocus(t *testing.T) {
	m := NewManager()
	save := meta.DefaultSaveData()
	pointer := input.MenuInput{MouseX: titleButtonRect(3).X + 4, MouseY: titleButtonRect(3).Y + 4}
	m.Update(pointer, &save)
	if m.SelectedIdx != 3 {
		t.Fatalf("moving the pointer selected %d; want challenges", m.SelectedIdx)
	}
	pointer.Down = true
	m.Update(pointer, &save)
	if m.SelectedIdx != homeBoss {
		t.Fatalf("keyboard focus selected %d; want boss", m.SelectedIdx)
	}
	m.Update(pointer, &save)
	pointer.Down, pointer.Confirm = false, true
	m.Update(pointer, &save)
	if m.Scene != SceneOptions {
		t.Fatalf("confirm opened scene %d; want options", m.Scene)
	}
}

func TestOptionsVolumeDragStaysOnOriginalSlider(t *testing.T) {
	m := NewManager()
	m.OpenScene(SceneOptions, SceneTitle)
	save := meta.DefaultSaveData()
	oldMusic := save.Settings.MusicVol
	row := optionsRowRect(1)
	barX, barW := optionsSlider(row)
	press := input.MenuInput{MouseX: barX + barW/2, MouseY: row.Y + 5, MouseLeftJustPressed: true, MouseLeftPressed: true}
	if result := m.Update(press, &save); result.Action != ActionSettingsChanged || save.Settings.MasterVol != 0.5 {
		t.Fatalf("click returned %+v and volume %f; want settings change to 0.5", result, save.Settings.MasterVol)
	}

	press.MouseX, press.MouseY = barX+barW+18, optionsRowRect(2).Y+5
	press.MouseLeftJustPressed = false
	m.Update(press, &save)
	if save.Settings.MasterVol != 1 || save.Settings.MusicVol != oldMusic {
		t.Fatalf("drag changed master to %f and music to %f; want 1 and %f", save.Settings.MasterVol, save.Settings.MusicVol, oldMusic)
	}
	if result := m.Update(press, &save); result.Action != ActionNone {
		t.Fatalf("stationary slider returned %+v; want no action", result)
	}
}

func TestGuidePracticeIsAccessibleByKeyboard(t *testing.T) {
	m := NewManager()
	save := meta.DefaultSaveData()
	m.OpenScene(SceneTutorial, SceneTitle)
	m.Update(input.MenuInput{Right: true}, &save)
	if m.TutorialTab != 1 {
		t.Fatalf("right moved to guide tab %d; want 1", m.TutorialTab)
	}
	m.Update(input.MenuInput{Down: true}, &save)
	if result := m.Update(input.MenuInput{Confirm: true}, &save); result.Action != ActionStartTutorial {
		t.Fatalf("confirm returned %+v; want start tutorial", result)
	}
}

func TestTitleMapPickerOnlyStartsPlayableMap(t *testing.T) {
	m := NewManager()
	save := meta.DefaultSaveData()
	save.Profile.UnlockedChallenges["all_6_bosses"] = true
	confirm := input.MenuInput{Confirm: true}
	if m.Update(confirm, &save).Action != ActionStartNormal {
		t.Fatal("direct start")
	}
	m.Update(input.MenuInput{Right: true}, &save)
	if m.Scene != SceneTitle || m.SelectedIdx != homeMap {
		t.Fatal("direction opened the map without confirmation")
	}
	m.Update(confirm, &save)
	if m.Scene != SceneRoutes || m.trip.target != titleMapCity {
		t.Fatal("map confirmation")
	}
	for _, want := range []int{titleMapCampus, titleMapBeach, titleMapCity} {
		res := m.Update(input.MenuInput{Right: true, Confirm: true}, &save)
		if m.Scene != SceneRoutes || m.trip.target != want || res.Action != ActionNone {
			t.Fatal("route change", res)
		}
		expected := [...]Action{ActionStartNormal, ActionStartCampus, ActionNone}[want]
		for _, in := range []input.MenuInput{confirm, {MouseX: 430, MouseY: 280, MouseLeftJustPressed: true}} {
			if got := m.Update(in, &save); got.Action != expected {
				t.Fatal("wrong line", want, got)
			}
		}
	}
	m.Update(input.MenuInput{Back: true}, &save)
	if m.Scene != SceneTitle {
		t.Fatal("back")
	}
	m.SelectedIdx = homeBoss
	if m.Update(confirm, &save).Action != ActionStartBossRush {
		t.Fatal("boss rush")
	}
}

func TestRouteMapPointerWheelAndHover(t *testing.T) {
	m := NewManager()
	save := meta.DefaultSaveData()
	m.Update(input.MenuInput{MouseX: 120, MouseY: 165, MapScroll: 1}, &save)
	if m.Scene != SceneTitle {
		t.Fatal("wheel outside route changed map")
	}
	m.Update(input.MenuInput{MouseX: titleButtonRect(homeMap).X + 5, MouseY: titleButtonRect(homeMap).Y + 5, MouseLeftJustPressed: true}, &save)
	if m.Scene != SceneRoutes || m.trip.ticks != travelTicks {
		t.Fatal("missing departure")
	}
	p := mapCards[titleMapCampus].at
	cursor := input.MenuInput{MouseX: p.x, MouseY: p.y}
	m.Update(cursor, &save)
	if m.previewIndex() != titleMapCampus || m.trip.target != titleMapCity {
		t.Fatal("hover must only preview")
	}
	cursor.MouseLeftJustPressed = true
	before := m.trip.point(m.trip.progress())
	m.Update(cursor, &save)
	if m.trip.target != titleMapCampus || m.trip.from != before {
		t.Fatal("retarget jumped")
	}
	cursor.MouseLeftJustPressed = false
	cursor.MapScroll = 1
	m.Update(cursor, &save)
	cursor.MapScroll = 0
	for i := 0; i < travelTicks; i++ {
		m.Update(cursor, &save)
	}
	if m.previewIndex() != titleMapBeach || m.trip.ticks != 0 || m.trip.point(m.trip.progress()) != mapCards[titleMapBeach].at {
		t.Fatal("stationary cursor stole focus")
	}
	save.Settings.Calm = true
	m.Update(input.MenuInput{MouseLeftJustPressed: true, MouseX: routeNext.X + 5, MouseY: routeNext.Y + 5}, &save)
	if m.trip.target != titleMapCity || m.trip.ticks != 0 {
		t.Fatal("calm travel")
	}
}

func TestSetEndRunPopulatesBuildSummaryAndSeed(t *testing.T) {
	m := NewManager()
	w := game.NewWorldWithOptions(0xA1B2C3, true)
	w.Score = 12345
	w.RunTime = 187.5
	w.GirlsBoarded = 42
	w.BossesDefeated = 5
	w.DifficultyTier = 4
	w.Player.Level = 9
	w.MaxStreak = 7
	w.PeakWanted = 5
	w.PerfectDrops = 11
	w.EventsCompleted = 3
	w.BoardedByArch = [game.ArchCount]int{10, 12, 8, 12}
	w.Player.UpgradeRanks[game.UpgradeCooldown] = 2
	w.Player.UpgradeRanks[game.UpgradeDashKatana] = 3
	w.Player.UpgradeRanks[game.UpgradeRizzMagnet] = 1
	w.Player.Relics[game.RelicNoiseCancel] = true
	w.Player.Relics[game.RelicFakeVIPPass] = true

	unlocks := []meta.ChallengeDef{{ID: "first_ride", TitleIT: "Prima Corsa", RewardIT: "Skin Neon"}}
	m.SetEndRun(true, w, true, unlocks)

	if m.Scene != SceneVictory {
		t.Fatalf("scene = %d; want SceneVictory", m.Scene)
	}
	if !m.NewRecord || len(m.RunUnlocks) != 1 {
		t.Fatalf("newRecord=%v unlocks=%d; want true and 1", m.NewRecord, len(m.RunUnlocks))
	}
	got := m.LastWorldStats
	if got.Score != 12345 || got.RunTime != 187.5 || got.GirlsBoarded != 42 || got.Bosses != 5 || got.Tier != 4 || !got.BossRush {
		t.Fatalf("core stats mismatch: %+v", got)
	}
	if got.Seed != 0xA1B2C3 || game.FormatRunSeed(got.Seed) != "#A1B2C3" {
		t.Fatalf("seed=%d formatted=%q; want 0xA1B2C3 / #A1B2C3", got.Seed, game.FormatRunSeed(got.Seed))
	}
	if got.Level != 9 || got.MaxStreak != 7 || got.PeakWanted != 5 || got.PerfectDrops != 11 || got.EventsCompleted != 3 {
		t.Fatalf("highlight stats mismatch: %+v", got)
	}
	if got.BoardedByArch != w.BoardedByArch {
		t.Fatalf("BoardedByArch=%v; want %v", got.BoardedByArch, w.BoardedByArch)
	}
	if got.UpgradeRanks != w.Player.UpgradeRanks {
		t.Fatalf("UpgradeRanks=%v; want %v", got.UpgradeRanks, w.Player.UpgradeRanks)
	}
	if got.Relics != w.Player.Relics {
		t.Fatalf("Relics=%v; want %v", got.Relics, w.Player.Relics)
	}
	if got.Quip == "" {
		t.Fatal("expected non-empty Quip")
	}
	wantQuip := game.EndRunQuip(true, true, 5, 5, 7)
	if got.Quip != wantQuip {
		t.Fatalf("Quip=%q; want %q", got.Quip, wantQuip)
	}

	// Verify endRunButtonRect geometry & click-hit consistency for Victory (3 buttons) and GameOver (2 buttons).
	save := meta.DefaultSaveData()
	b1 := endRunButtonRect(1, 3)
	res := m.Update(input.MenuInput{MouseX: b1.X + 4, MouseY: b1.Y + 4, MouseLeftJustPressed: true}, &save)
	if res.Action != ActionRestart {
		t.Fatalf("victory button 1 click returned %+v; want ActionRestart", res)
	}
	m.SetEndRun(false, w, false, nil)
	if m.Scene != SceneGameOver {
		t.Fatalf("scene = %d; want SceneGameOver", m.Scene)
	}
	b0 := endRunButtonRect(0, 2)
	if b0.Y < 300 || b0.Y+b0.H > 348 {
		t.Fatalf("endRunButtonRect Y range [%.0f, %.0f] outside bottom footer", b0.Y, b0.Y+b0.H)
	}
	res = m.Update(input.MenuInput{MouseX: b0.X + 4, MouseY: b0.Y + 4, MouseLeftJustPressed: true}, &save)
	if res.Action != ActionRestart {
		t.Fatalf("gameover button 0 click returned %+v; want ActionRestart", res)
	}
}

func TestPauseNeedsConfirmation(t *testing.T) {
	m := NewManager()
	s := meta.DefaultSaveData()
	for i, action := range map[int]Action{1: ActionRestart, 4: ActionToTitle} {
		m.OpenScene(ScenePaused, ScenePlaying)
		m.SelectedIdx = i
		press := input.MenuInput{Confirm: true}
		if m.Update(press, &s).Action != ActionNone {
			t.Fatal("early exit")
		}
		if m.Update(input.MenuInput{Back: true}, &s).Action != ActionNone {
			t.Fatal("cancel")
		}
		m.Update(press, &s)
		if m.Update(press, &s).Action != action {
			t.Fatal("confirmation failed")
		}
	}
}
func TestComfortSettings(t *testing.T) {
	m := NewManager()
	m.OpenScene(SceneOptions, SceneTitle)
	s := meta.DefaultSaveData()
	for i := 9; i <= 12; i++ {
		m.SelectedIdx = i
		if m.Update(input.MenuInput{Right: true}, &s).Action != ActionSettingsChanged {
			t.Fatal(i)
		}
	}
	if !s.Settings.Calm || !s.Settings.HitMarker || s.Settings.Pace != 1 || s.Settings.Deadzone != 1 {
		t.Fatal(s)
	}
}

func TestDistrictPauseMapToggle(t *testing.T) {
	m := NewManager()
	s := meta.DefaultSaveData()
	m.OpenScene(ScenePaused, ScenePlaying)
	if m.showStats {
		t.Fatal("expected map on first pause")
	}
	m.Update(input.MenuInput{Right: true}, &s)
	if !m.showStats {
		t.Fatal("directional navigation failed")
	}
	rect := mapToggleRect()
	m.Update(input.MenuInput{MouseX: rect.X + 4, MouseY: rect.Y + 4, MouseLeftJustPressed: true}, &s)
	if m.showStats || m.Scene != ScenePaused {
		t.Fatal("click did not restore map")
	}
}

func TestGuideCannotReplaceRunningGame(t *testing.T) {
	save := meta.DefaultSaveData()
	m := NewManager()
	for _, from := range []Scene{ScenePaused, ScenePlaying} {
		m.OpenScene(SceneTutorial, from)
		for _, in := range []input.MenuInput{
			{Confirm: true},
			{MouseLeftJustPressed: true, MouseX: tutorialPracticeRect().X + 1, MouseY: tutorialPracticeRect().Y + 1},
		} {
			if result := m.Update(in, &save); result.Action != ActionResume {
				t.Fatalf("expected resume from %v, got %v", from, result)
			}
		}
		back := m.Update(input.MenuInput{Back: true}, &save)
		if from == ScenePaused && back.Action != ActionBack || from == ScenePlaying && back.Action != ActionResume {
			t.Fatalf("unexpected return from %v: %v", from, back)
		}
	}
}

func TestOutfitNavigationUsesUnlockedRewardsOnly(t *testing.T) {
	save := meta.DefaultSaveData()
	save.Profile.UnlockedChallenges["chaos_king_5star"] = true
	save.Profile.UnlockedChallenges["first_ride"] = true
	m := NewManager()
	m.OpenScene(SceneChallenges, SceneTitle)
	m.Update(input.MenuInput{Left: true}, &save)
	if save.Profile.SelectedPlayerSkin != meta.SkinCyberSamurai {
		t.Fatal("left should wrap to last unlocked costume")
	}
	m.Update(input.MenuInput{Right: true}, &save)
	if save.Profile.SelectedPlayerSkin != meta.SkinAlfredoBase {
		t.Fatal("right should wrap to base")
	}
	rect := challengeRowRect(4)
	m.Update(input.MenuInput{MouseX: rect.X + 1, MouseY: rect.Y + 1, MouseLeftJustPressed: true}, &save)
	if m.SelectedIdx != 8 || save.Profile.SelectedPlayerSkin != meta.SkinAlfredoBase {
		t.Fatal("preview must not equip a locked reward")
	}
}

func TestActionPanelOptions(t *testing.T) {
	m := NewManager()
	m.OpenScene(SceneOptions, SceneTitle)
	m.SelectedIdx = 8
	s := meta.DefaultSaveData()
	s.Settings.DirInputMode = meta.DirModeLeft
	if s.Settings.PanelPosition() != 0 {
		t.Fatal("existing profile should start near Alfredo")
	}
	for _, want := range []int{1, 2, 0, 2} {
		mi := input.MenuInput{Right: true}
		if want == 2 && !s.Settings.SidePanel {
			mi = input.MenuInput{Left: true}
		}
		if m.Update(mi, &s).Action != ActionSettingsChanged || s.Settings.PanelPosition() != want {
			t.Fatal(want, s.Settings)
		}
	}
}

func TestRouteMapEnterOnHoverAndArrival(t *testing.T) {
	save := meta.DefaultSaveData()
	m := NewManager()
	m.Update(input.MenuInput{MouseX: titleButtonRect(homeMap).X + 20, MouseY: titleButtonRect(homeMap).Y + 20, MouseLeftJustPressed: true}, &save)
	b := stationLabel(titleMapCampus)
	hover := input.MenuInput{MouseX: b.X + 9, MouseY: b.Y + 4}
	m.Update(hover, &save)
	if m.previewIndex() != titleMapCampus || m.trip.target != titleMapCity {
		t.Fatal("preview on label")
	}
	hover.Confirm = true
	if got := m.Update(hover, &save); got.Action != ActionNone || m.trip.target != titleMapCampus {
		t.Fatal("launched the wrong line")
	}
	chimes := 0
	for frame := 0; frame < travelTicks+30; frame++ {
		if m.Update(input.MenuInput{}, &save).Arrival {
			chimes++
		}
	}
	if chimes != 1 || m.trip.arrival != 0 {
		t.Fatal("arrival", chimes)
	}
	m.Update(input.MenuInput{MouseX: routeBack.X + 5, MouseY: routeBack.Y + 5, MouseLeftJustPressed: true}, &save)
	if m.Scene != SceneTitle || m.line != titleMapCampus {
		t.Fatal("lost campus on return to home")
	}
}

func TestAllRouteArcsAndTicketText(t *testing.T) {
	for i, card := range mapCards {
		if len(card.name)*12 > photoW || len(card.headline)*6 > photoW || len(card.description)*6 > photoW || len(card.feature)*6 > photoW {
			t.Fatal("ticket overflow", i)
		}
		if stationAt(card.at.x, card.at.y) != i {
			t.Fatal("station hit", i)
		}
		for j, dest := range mapCards {
			if i == j {
				continue
			}
			var trip routeTrip
			trip.depart(card.at, j, false)
			if trip.point(0) != card.at || trip.point(1) != dest.at {
				t.Fatal("wrong termini")
			}
			for tick := travelTicks; tick >= 0; tick-- {
				trip.ticks = tick
				p := trip.point(trip.progress())
				if p.x < 26 || p.x > 376 || p.y < 78 || p.y > 309 {
					t.Fatal("clipped bus", i, j, p)
				}
			}
		}
	}
}

func TestHomeUniversityPractice(t *testing.T) {
	m := NewManager()
	s := meta.DefaultSaveData()
	click := func(x, y float32) Result {
		return m.Update(input.MenuInput{MouseX: x, MouseY: y, MouseLeftJustPressed: true}, &s)
	}
	click(linePanel.X+8, linePanel.Y+8)
	if got := click(mapCards[titleMapCampus].at.x, mapCards[titleMapCampus].at.y); got.Action != ActionNone || m.Scene != SceneRoutes || m.trip.target != titleMapCampus {
		t.Fatal("university shortcut")
	}
	if click(routeLab.X+10, routeLab.Y+10).Action != ActionCampusLab {
		t.Fatal("practice mistaken for normal run")
	}
	m.OpenScene(SceneRoutes, SceneTitle)
	if m.Update(input.MenuInput{Lab: true}, &s).Action != ActionCampusLab {
		t.Fatal("lost campus after lab")
	}
	if click(routePlay.X+6, routePlay.Y+6).Action != ActionStartCampus {
		t.Fatal("play campus")
	}
}

func TestHomeRemembersPlayableStop(t *testing.T) {
	for _, web := range []bool{false, true} {
		m := NewManager()
		m.isWasm = web
		s := meta.DefaultSaveData()
		click := func(b game.Rect) Result {
			return m.Update(input.MenuInput{MouseX: b.X + b.W/2, MouseY: b.Y + b.H/2, MouseLeftJustPressed: true}, &s)
		}
		click(titleButtonRect(homeMap))
		if m.Scene != SceneRoutes || click(routeLab).Action != ActionStartTutorial {
			t.Fatal("missing city practice")
		}
		click(stationLabel(titleMapCampus))
		click(stationLabel(titleMapBeach))
		if click(routePlay).Action != ActionNone || click(routeLab).Action != ActionNone {
			t.Fatal("preview was playable")
		}
		click(routeBack)
		if click(titleButtonRect(homePlay)).Action != ActionStartCampus {
			t.Fatal("home forgot last playable selection")
		}
		click(titleButtonRect(homeGuide))
		if m.Scene != SceneTutorial || m.guideLine != titleMapCampus {
			t.Fatal("wrong guide")
		}
		click(tutorialTabRect(1))
		for i := 0; i < 4; i++ {
			result := click(guideCardRect(i))
			if result.Action != ActionCampusLab || result.PracticeSlot != i+1 {
				t.Fatal("wrong exercise", result)
			}
		}
		m.BeginLab()
		m.Scene = ScenePlaying
		m.LeaveLab()
		if m.Scene != SceneTutorial || m.TutorialTab != 1 || m.guideLine != titleMapCampus {
			t.Fatal("guide page lost")
		}
		click(guideLineRect(titleMapCity))
		if got := m.Update(input.MenuInput{PracticeSlot: 2}, &s); got.Action != ActionStartTutorial || got.PracticeSlot != 2 {
			t.Fatal(got)
		}
		m.OpenScene(SceneTutorial, ScenePaused)
		m.TutorialTab = 1
		if click(guideCardRect(2)).Action != ActionNone || m.Update(input.MenuInput{PracticeSlot: 3}, &s).Action != ActionNone {
			t.Fatal("guide replaced live run")
		}
	}
}

func TestHomeIconNavigation(t *testing.T) {
	for _, web := range []bool{false, true} {
		m := NewManager()
		m.isWasm = web
		s := meta.DefaultSaveData()
		for i := 0; i < homeExit; i++ {
			if m.SelectedIdx != i || m.Scene != SceneTitle {
				t.Fatal("focus mismatch", i)
			}
			b := titleButtonRect(i)
			if b.X < 0 || b.X+b.W > 640 || b.Y+b.H > 360 || render.TextPixelWidth(homeLabels[i], 1) > int(b.W)-8 {
				t.Fatal("icon bounds", i)
			}
			if got := m.Update(input.MenuInput{Right: true}, &s); got.Action != ActionNone {
				t.Fatal("navigation opened a command", i)
			}
		}
		if m.SelectedIdx != homePlay {
			t.Fatal("left/right should wrap the dock")
		}
	}
}
