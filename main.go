package main

import (
	"image/color"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"girlbusAG/assets"
	"girlbusAG/internal/audio"
	"girlbusAG/internal/game"
	"girlbusAG/internal/input"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
	"girlbusAG/internal/ui"
)

// App implements ebiten.Game for GIRLBUS: NEON STOP.
type App struct {
	arrival            int
	seenDistrict       bool
	seenCampus         bool
	world              *game.World
	renderer           *render.Renderer
	post               *render.PostProcessor
	reader             *input.Reader
	ui                 *ui.Manager
	audio              *audio.Engine
	save               meta.SaveData
	tracker            meta.RunTracker
	overdriveAck       bool
	lastPerfectAim     bool
	tick               float32
	modalGuardTimer    float32
	wasModalOpen       bool
	modalIndex         int
	navFocus           bool
	pointerX, pointerY float32
	resumeTicks        int
}

// NewApp initializes persisted settings/profile, SpriteBank, PostProcessor, Audio, UI, and World.
func NewApp() *App {
	save := meta.Load()
	if save.Settings.Fullscreen {
		ebiten.SetFullscreen(true)
	}

	sprites := assets.LoadSpriteBank()
	renderer := render.NewRenderer(sprites)
	renderer.SetVisualPrefs(
		save.Profile.SelectedPlayerSkin,
		save.Profile.SelectedBusSkin,
		save.Settings.ScreenShake,
		save.Settings.ShowFPS,
	)

	audioEng := audio.NewEngine()
	audioEng.SetVolumes(save.Settings.MasterVol, save.Settings.MusicVol, save.Settings.SFXVol)

	app := &App{
		world:    game.NewWorld(),
		renderer: renderer,
		post:     render.NewPostProcessor(),
		reader:   input.NewReader(),
		ui:       ui.NewManager(),
		audio:    audioEng,
		save:     save,
		tracker:  meta.NewRunTracker(),
	}
	app.ui.RestoreLine(save.Profile.LastLine)
	app.applyPrefsToRenderer()
	return app
}

func (a *App) startRun(bossRush, campus bool) {
	seed := time.Now().UnixNano() & 0x7FFFFFFF
	if seed == 0 {
		seed = 12345
	}
	seen := &a.seenDistrict
	if campus {
		a.world = game.NewCampusWorld(seed)
		seen = &a.seenCampus
	} else {
		a.world = game.NewWorldWithOptions(seed, bossRush)
	}
	if !bossRush && a.save.Profile.Records[a.world.MapID].Wins == 0 {
		a.world.FirstTour()
	}
	a.arrival = 0
	if !bossRush && !*seen && !a.save.Settings.Calm {
		a.arrival = 135
		*seen = true
	}
	a.renderer.ResetNotices()
	a.tracker = meta.NewRunTracker()
	a.overdriveAck = false
	a.lastPerfectAim = false
	a.modalGuardTimer = 0
	a.wasModalOpen = false
	a.resumeTicks = 0

	a.ui.Scene = ui.ScenePlaying
	a.applyPrefsToRenderer()
}

func (a *App) startTutorial() {
	a.arrival = 0
	a.world = game.NewTutorialWorld(&a.save)
	a.renderer.ResetNotices()
	a.tracker = meta.NewRunTracker()
	a.overdriveAck = false
	a.lastPerfectAim = false
	a.modalGuardTimer = 0
	a.wasModalOpen = false
	a.resumeTicks = 0

	a.ui.Scene = ui.ScenePlaying
	a.applyPrefsToRenderer()
}

func (a *App) applyPrefsToRenderer() {
	a.renderer.SetVisualPrefs(
		a.save.Profile.SelectedPlayerSkin,
		a.save.Profile.SelectedBusSkin,
		a.save.Settings.ScreenShake,
		a.save.Settings.ShowFPS,
	)
	s := a.save.Settings
	a.audio.SetPace([]float64{1, 0.85, 0.70}[s.Pace])
	a.reader.Keys = input.Bindings(s.Keys)
	for i, k := range a.reader.Keys {
		a.renderer.Keys[i] = input.Label(k)
	}
	a.reader.Deadzone = []float32{0.22, 0.12, 0.32}[s.Deadzone]
	a.renderer.Calm = s.Calm
	a.renderer.HitMarker = s.HitMarker
	a.renderer.SetActionPanel(a.save.Settings.SidePanel, a.save.Settings.DirInputMode == meta.DirModeLeft)
}

// Update advances menus or active gameplay simulation, audio ducking, and challenge tracking.
func (a *App) Update() error {
	const dt = float32(1.0 / 60.0)
	a.tick += dt
	var live *game.World
	if a.ui.Scene == ui.ScenePlaying && a.arrival == 0 && a.resumeTicks == 0 {
		live = a.world
	}
	a.renderer.AdvanceVisuals(dt, live)

	if input.AnyInputJustPressed() || a.reader.UsingPad() {
		a.audio.Unlock()
	}

	// Sync dynamic Synthwave BPM & Chronos/Pause low-pass filter
	isPlaying := a.ui.Scene == ui.ScenePlaying
	pace := []float32{1, 0.85, 0.7}[a.save.Settings.Pace]
	isPaused := a.ui.Scene == ui.ScenePaused ||
		a.ui.Scene == ui.SceneTutorial ||
		a.ui.Scene == ui.SceneOptions ||
		a.ui.Scene == ui.SceneControls ||
		(a.world != nil && (a.world.PendingLevelUp || a.world.ShopMenu.Active || a.world.SlotModal.Active))
	tier := 1
	bossActive := false
	wanted := 0
	chronos := false
	fever := false
	if a.world != nil && (isPlaying || a.ui.Scene == ui.ScenePaused || a.ui.Scene == ui.SceneTutorial) {
		tier = a.world.DifficultyTier
		bossActive = a.world.Boss.Active
		wanted = a.world.Police.Stars
		chronos = a.world.Player.ChronosActive || a.world.BulletFreezeTimer > 0
		fever = isPlaying && a.world.StreakCount >= 5
		a.world.MusicBPM = a.audio.CurrentBPM() / pace
	}
	a.audio.SetCampus(isPlaying && a.world != nil && a.world.IsCampus())
	a.audio.UpdateMusicState(isPlaying, tier, bossActive, wanted, chronos, isPaused || a.world.Trial != nil)
	a.audio.SetFever(fever)
	feverLevel := float32(0)
	if fever {
		feverLevel = 1.0
	} else if isPlaying && bossActive {
		feverLevel = 0.40
	}
	if a.save.Settings.Calm {
		feverLevel = 0
	}
	a.post.SetFever(feverLevel)
	a.post.Advance(dt)
	if isPlaying && !isPaused && a.world != nil {
		a.renderer.UpdateWorldVFX(a.world, dt)
	}

	// Handle non-gameplay UI scenes
	if a.ui.Scene != ui.ScenePlaying {
		if a.ui.Scene == ui.SceneGameOver && input.IsRestartJustPressed() {
			a.audio.PlaySFX(audio.SFXUIClick)
			a.startRun(a.world.BossRushMode, a.world.IsCampus())
			return nil
		}

		mi := a.reader.ReadMenuInput()
		if mi.Pad {
			a.audio.Unlock()
			a.renderer.PadActive = true
		} else if mi.MouseLeftJustPressed {
			a.renderer.PadActive = false
		}
		a.renderer.SetMouseScreen(mi.MouseX, mi.MouseY)
		before := a.ui.SelectedLine()
		res := a.ui.Update(mi, &a.save)
		if a.ui.SelectedLine() != before {
			a.save.Profile.LastLine = a.ui.SelectedLine()
			_ = meta.Save(a.save)
		}
		if res.Arrival {
			a.audio.PlaySFX(audio.SFXKeyPickup)
		} else if res.PlaySFX {
			a.audio.PlaySFX(audio.SFXUIClick)
		}

		switch res.Action {
		case ui.ActionCampusLab:
			a.ui.BeginLab()
			seen := a.seenCampus
			a.startRun(false, true)
			a.seenCampus = seen
			a.arrival = 0
			a.world.Lab = true
			a.world.LabBest = a.save.Profile.Practice
			if res.PracticeSlot > 0 {
				a.world.Player.SelectedStopArch = game.Archetype(res.PracticeSlot - 1)
				a.world.PracticeTrial(a.world.Player.SelectedStopArch)
				a.world.Trial.WaitRelease = mi.MouseLeftPressed
			}
		case ui.ActionStartCampus:
			a.startRun(false, true)
		case ui.ActionStartNormal:
			a.startRun(false, false)
		case ui.ActionStartTutorial:
			a.startTutorial()
			if res.PracticeSlot > 0 {
				a.world.Player.SelectedStopArch = game.Archetype(res.PracticeSlot - 1)
			}
		case ui.ActionStartBossRush:
			a.startRun(true, false)
		case ui.ActionResume:

			a.resumeTicks = 90
			a.ui.Scene = ui.ScenePlaying
		case ui.ActionRestart:
			if a.world != nil && a.world.TutorialMode {
				a.startTutorial()
			} else {
				a.startRun(a.world.BossRushMode, a.world.IsCampus())
			}
		case ui.ActionContinueOverdrive:
			a.overdriveAck = true
			if a.world != nil {
				a.world.EnterOverdrive()
			}
			a.ui.Scene = ui.ScenePlaying
		case ui.ActionToTitle:
			a.ui.OpenScene(ui.SceneTitle, ui.SceneTitle)
		case ui.ActionBack:
			_ = meta.Save(a.save)
			a.ui.OpenScene(a.ui.ReturnScene, a.ui.ReturnScene)
		case ui.ActionSettingsChanged:
			a.audio.SetVolumes(a.save.Settings.MasterVol, a.save.Settings.MusicVol, a.save.Settings.SFXVol)
			ebiten.SetFullscreen(a.save.Settings.Fullscreen)
			a.applyPrefsToRenderer()
			_ = meta.Save(a.save)
		case ui.ActionQuit:
			_ = meta.Save(a.save)
			return ebiten.Termination
		}
		return nil
	}

	if a.world.Lab {
		return a.updateLab(dt * pace)
	}
	if a.arrival > 0 {
		mi := a.reader.ReadMenuInput()
		if !ebiten.IsFocused() || input.IsPauseJustPressed() {
			a.arrival = 0
		} else {
			a.arrival--
			if mi.Confirm || mi.Back || input.AnyInputJustPressed() {
				a.arrival = 0
			}
			return nil
		}
	}
	if !ebiten.IsFocused() && !a.world.PendingLevelUp && !a.world.ShopMenu.Active && !a.world.SlotModal.Active {
		a.ui.OpenScene(ui.ScenePaused, ui.ScenePlaying)
		return nil
	}
	// Pause toggle only when no in-run modal is capturing [ESC]
	if !a.world.PendingLevelUp && !a.world.ShopMenu.Active && !a.world.SlotModal.Active {
		if input.IsPauseJustPressed() {
			a.audio.PlaySFX(audio.SFXUIClick)
			a.ui.OpenScene(ui.ScenePaused, ui.ScenePlaying)
			return nil
		}
	}

	if a.resumeTicks > 0 {
		a.resumeTicks--
		return nil
	}
	stopPhase := 0
	stopScreenX, stopScreenY := a.world.DirectionOrigin()

	canThrowExtraStop := a.world.Player.CanThrowStop(a.world.ActiveStopCount())
	if !a.world.PendingLevelUp && !a.world.ShopMenu.Active && !a.world.SlotModal.Active {
		if st := a.world.FocusedStop(); st != nil && st.PlayerInside {
			if !st.Minigame.Completed {
				stopPhase = 1
				if st.Arch == game.ArchStudent {
					stopPhase = 2
				}
			} else if st.Combo.Active && !st.Combo.Completed {
				stopPhase = 2
			}
		}
	}

	if a.world.Trial != nil {
		stopPhase = 3
	}
	in := a.reader.Read(
		a.world.CameraX,
		a.world.CameraY,
		int(a.world.Player.SelectedStopArch),
		stopPhase,
		stopScreenX,
		stopScreenY,
		canThrowExtraStop,
		a.save.Settings.ChronosToggle,
	)

	if a.world.Trial != nil {
		a.world.Update(in, dt*pace)
		a.processWorldEvents()
		return nil
	}
	if a.world.PracticeComplete() && a.world.ActiveStopCount() == 0 && !a.world.PendingLevelUp && !a.world.ShopMenu.Active && !a.world.SlotModal.Active &&
		(a.reader.PracticeStartPressed() || (in.MouseLeftJustPressed && render.PracticeStartRect().Contains(in.MouseScreenX, in.MouseScreenY))) {
		a.audio.PlaySFX(audio.SFXUIClick)
		a.startRun(false, false)
		return nil
	}
	// Guard against accidental click-through during the first 0.30s after any modal opens
	modalOpen := a.world.PendingLevelUp || a.world.ShopMenu.Active || a.world.SlotModal.Active
	if modalOpen && !a.wasModalOpen {
		a.modalGuardTimer = 0.30
		a.modalIndex = 0
		a.navFocus = a.renderer.PadActive
	}
	a.wasModalOpen = modalOpen
	if a.modalGuardTimer > 0 {
		a.modalGuardTimer -= dt
		if a.modalGuardTimer < 0 {
			a.modalGuardTimer = 0
		}
	}

	// Mouse click routing for Level-Up cards, Shop modal, Slot modal, Tutorial HUD buttons, and Hotbar dock
	if in.MouseLeftJustPressed {
		mx, my := in.MouseScreenX, in.MouseScreenY
		if a.world.PendingLevelUp {
			if a.modalGuardTimer <= 0 {
				for i := 0; i < 3; i++ {
					if render.LevelUpCardRect(i).Contains(mx, my) {
						in.ChooseUpgrade = i
						a.audio.PlaySFX(audio.SFXUIClick)
						break
					}
				}
			}
		} else if a.world.ShopMenu.Active {
			if a.modalGuardTimer <= 0 {
				if render.ShopCloseRect().Contains(mx, my) {
					in.CancelJustPressed = true
					a.audio.PlaySFX(audio.SFXUIClick)
				} else {
					for i := 0; i < 4; i++ {
						if render.ShopChoiceRect(i).Contains(mx, my) {
							in.ShopAction = i + 1
							break
						}
					}
				}
			}
		} else if a.world.SlotModal.Active {
			if a.modalGuardTimer <= 0 {
				if render.SlotSpinRect().Contains(mx, my) {
					in.SlotSpinJustPressed = true
				} else if render.SlotCloseRect().Contains(mx, my) {
					in.CancelJustPressed = true
					a.audio.PlaySFX(audio.SFXUIClick)
				}
			}
		} else {
			if a.world.TutorialMode {
				if render.TutorialExitRect().Contains(mx, my) {
					in.ThrowJustPressed = false
					in.ActionDir = game.ActionNone
					in.ActionHeld = false
					a.audio.PlaySFX(audio.SFXUIClick)
					a.ui.OpenScene(ui.SceneTitle, ui.SceneTitle)
					return nil
				}
				if render.TutorialGuideRect().Contains(mx, my) {
					in.ThrowJustPressed = false
					in.ActionDir = game.ActionNone
					in.ActionHeld = false
					a.audio.PlaySFX(audio.SFXUIClick)
					a.ui.OpenScene(ui.SceneTutorial, ui.ScenePlaying)
					return nil
				}
			}
			for i := 0; stopPhase != 2 && i < int(game.ArchCount); i++ {
				if render.HotbarSlotRect(i).Contains(mx, my) {
					in.SelectArchetype = i
					in.ThrowJustPressed = false
					in.ActionDir = game.ActionNone
					in.ActionHeld = false
					a.audio.PlaySFX(audio.SFXUIClick)
					break
				}
			}
		}
	}

	aimX, aimY := a.world.ResolveAim(in)
	if canThrowExtraStop {
		isPerf := a.world.EvaluateAim(aimX, aimY).IsPerfectDrop
		if isPerf && !a.lastPerfectAim {
			a.audio.PlaySFX(audio.SFXSlotTick)
		}
		a.lastPerfectAim = isPerf
	} else {
		a.lastPerfectAim = false
	}

	a.renderer.SetAim(aimX, aimY)
	if in.AimIsDirectional && a.reader.UsingPad() {
		a.renderer.PadActive = true
	}
	if in.MouseScreenX != a.pointerX || in.MouseScreenY != a.pointerY || in.MouseLeftJustPressed {
		a.pointerX, a.pointerY = in.MouseScreenX, in.MouseScreenY
		a.renderer.PadActive = false
		a.navFocus = false
	}
	a.renderer.SetMouseScreen(in.MouseScreenX, in.MouseScreenY)
	if modalOpen {
		a.navigateModal(&in)
	}
	a.renderer.SetMouseHoverDir(in.MouseHoverDir)

	a.world.Update(in, dt*pace)

	if !a.world.TutorialMode && !a.world.PendingLevelUp && !a.world.ShopMenu.Active && !a.world.SlotModal.Active && !a.world.GameOver {
		a.tracker.TickWanted(dt*pace, a.world.Police.Stars)
	}

	a.processWorldEvents()

	if !a.world.TutorialMode && (a.world.GameOver || a.world.Victory && !a.overdriveAck) {
		w, p := a.world, &a.save.Profile
		won := !w.GameOver && w.Victory && !a.overdriveAck
		best := p.Records[w.RecordID()].Score
		p.FinishLine(w.RecordID(), w.Score, w.MaxStreak, w.TrialBest, won)
		a.tracker.FinalizeRun(w.Score, int(w.RunTime), w.GirlsBoarded, p)
		_ = meta.Save(a.save)
		a.ui.SetEndRun(won, w, w.Score > best, a.tracker.NewlyUnlocked)
	}

	return nil
}

func (a *App) processWorldEvents() {
	isTutorial := a.world != nil && (a.world.TutorialMode || a.world.Lab)
	events := a.world.DrainEvents()
	for _, ev := range events {
		a.renderer.EmitWorldEvent(ev, a.world)
		switch ev.Kind {
		case game.EventThrow:
			a.audio.PlaySFX(audio.SFXThrow)
		case game.EventPerfectDrop:
			a.audio.PlaySFX(audio.SFXPerfectDrop)
			a.triggerImpact(0.35)
			if !isTutorial {
				a.tracker.PerfectDrops++
			}
		case game.EventHook:
			a.audio.PlaySFX(audio.SFXHook)
			if !isTutorial && ev.Value > a.tracker.MaxHookInOneStop {
				a.tracker.MaxHookInOneStop = ev.Value
			}
		case game.EventMinigameHit:
			a.audio.PlaySFX(audio.SFXMinigameHit)
		case game.EventMinigameMiss:
			a.audio.PlaySFX(audio.SFXMinigameMiss)
		case game.EventComboStep:
			step := ev.Value
			if step < 0 {
				step = 0
			} else if step > 3 {
				step = 3
			}
			a.audio.PlaySFX(audio.SFXComboStep1 + audio.SFXID(step))
		case game.EventCampusSound:
			if ev.Value == game.CueMiss {
				a.audio.PlaySFX(audio.SFXMinigameMiss)
			} else {
				a.audio.PlaySFX(audio.SFXNote0 + audio.SFXID(ev.Value))
			}
		case game.EventBusRush:
			if a.world.IsCampus() {
				a.audio.PlaySFX(audio.SFXPortal)
			} else {
				a.audio.PlaySFX(audio.SFXBusHorn)
			}
			a.triggerImpact(0.25)
		case game.EventDash:
			a.audio.PlaySFX(audio.SFXDash)
		case game.EventPlayerHit:
			a.audio.PlaySFX(audio.SFXPlayerHit)
			a.triggerImpact(0.72)
			if !isTutorial {
				a.tracker.OnPlayerHit(ev.Flag)
			}
		case game.EventPoliceStarUp:
			a.audio.PlaySFX(audio.SFXPoliceSiren)
		case game.EventBossSpawn:
			a.audio.PlaySFX(audio.SFXBossSpawn)
		case game.EventBossBreak:
			a.audio.PlaySFX(audio.SFXBossBreak)
			if ev.Flag {
				a.triggerImpact(1.0)
			} else {
				a.triggerImpact(0.85)
			}
		case game.EventBossDefeated:
			a.triggerImpact(1.0)
			if !isTutorial {
				starsArg := 0
				if ev.Flag {
					starsArg = 3
				}
				a.tracker.RecordBossDefeated(ev.Value, starsArg, &a.save.Profile)
			}
		case game.EventLevelUp:
			a.audio.PlaySFX(audio.SFXLevelUp)
		case game.EventShopBuy:
			a.audio.PlaySFX(audio.SFXShopBuy)
		case game.EventSlotTick:
			a.audio.PlaySFX(audio.SFXSlotTick)
		case game.EventSlotWin:
			a.audio.PlaySFX(audio.SFXSlotWin)
		case game.EventSlotJackpot:
			a.audio.PlaySFX(audio.SFXSlotJackpot)
			a.triggerImpact(0.65)
			if !isTutorial {
				a.tracker.JackpotWon = true
			}
		case game.EventSlotBust:
			a.audio.PlaySFX(audio.SFXSlotBust)
		case game.EventSynergy:
			if !isTutorial && ev.Value >= 0 && ev.Value < 4 {
				a.tracker.SynergyMask |= 1 << uint(ev.Value)
			}
		case game.EventGirlBoarded:
			if !isTutorial {
				a.tracker.GirlsBoarded += ev.Value
			}
		case game.EventGraze:
			a.audio.PlaySFX(audio.SFXSlotTick)
		case game.EventDashParry:
			a.audio.PlaySFX(audio.SFXPerfectDrop)
			a.triggerImpact(0.30)
		case game.EventStopRecall:
			a.audio.PlaySFX(audio.SFXThrow)
		case game.EventSlipstream:
			a.audio.PlaySFX(audio.SFXDash)
		case game.EventFeverUp:
			a.audio.PlaySFX(audio.SFXComboStep4)
		case game.EventHealPickup:
			if ev.Value >= 2 {
				a.audio.PlaySFX(audio.SFXSlotWin)
			} else {
				a.audio.PlaySFX(audio.SFXShopBuy)
			}
		case game.EventRelicAcquired:
			a.renderer.ShowRelicToast(game.RelicKind(ev.Value))
		case game.EventStopShieldHit:
			if ev.Flag {
				a.audio.PlaySFX(audio.SFXShieldBreak)
				a.triggerImpact(0.35)
			} else {
				a.audio.PlaySFX(audio.SFXShieldBlock)
			}
		case game.EventBossKeyGained:
			a.audio.PlaySFX(audio.SFXKeyPickup)
		case game.EventCatFound, game.EventStampFound:
			if !isTutorial && !a.world.Lab {
				n := a.world.CatsFound
				id, title := "cats", "Gattaro Neon"
				if ev.Kind == game.EventStampFound {
					n = a.world.StampsFound
					id, title = "stamps", "Con lode"
				}
				if a.save.Profile.FindSecret(a.world.MapID, n, id) {
					a.renderer.ShowChallengeToast("Titolo / " + title)
					a.tracker.NewlyUnlocked = append(a.tracker.NewlyUnlocked, meta.ChallengeDef{ID: id, TitleIT: "Esplorazione completa", RewardIT: "Titolo " + title})
				}
				_ = meta.Save(a.save)
			}
			if ev.Flag {
				a.audio.PlaySFX(audio.SFXChallengeUnlock)
			} else {
				a.audio.PlaySFX(audio.SFXKeyPickup)
			}
		case game.EventChestOpened:
			a.audio.PlaySFX(audio.SFXChestOpen)
		case game.EventDistrictEventStart:
			a.triggerImpact(0.42)
			if a.world.IsCampus() {
				a.audio.PlaySFX(audio.SFXBell)
			} else if game.DistrictEventKind(ev.Value) == game.DistrictEventZTLJam {
				a.audio.PlaySFX(audio.SFXPoliceSiren)
			} else {
				a.audio.PlaySFX(audio.SFXLevelUp)
			}
		case game.EventDistrictEventEnd:
			a.audio.PlaySFX(audio.SFXSlotWin)
		}
	}

	if !isTutorial {
		if unlocked := a.tracker.CheckAndUnlock(&a.save.Profile); len(unlocked) > 0 {
			for _, ch := range unlocked {
				a.audio.PlaySFX(audio.SFXChallengeUnlock)
				a.renderer.ShowChallengeToast(ch.TitleIT)
			}
			_ = meta.Save(a.save)
		}
	}
}

// Draw renders the world through the Kage post-processing shader, then draws razor-sharp
// HUD, overlays, and UI menus directly onto screen with zero CRT distortion.
func (a *App) Draw(screen *ebiten.Image) {
	a.renderer.SetPlayingActive(a.ui.Scene == ui.ScenePlaying)

	if a.ui.HomeBackground() {
		mx, my := ebiten.CursorPosition()
		a.ui.Draw(screen, a.renderer, &a.save, a.world, float32(mx), float32(my))
		return
	}
	buf := a.post.BeginScene()
	activeWorld := a.world
	intro := a.arrival > 0 && a.ui.Scene == ui.ScenePlaying
	if intro {
		// Pan only the view. Simulation and controls start on the first live tick.
		x, y := activeWorld.CameraX, activeWorld.CameraY
		a.renderer.SetPlayingActive(false)
		t := float32(a.arrival) / 135
		ease := t * t * (3 - 2*t)
		activeWorld.CameraX = x * (1 - ease)
		if activeWorld.IsCampus() {
			activeWorld.CameraX = x - 64*ease
		}
		activeWorld.CameraY = y + (game.CameraTop-y)*ease
		a.renderer.DrawWorldScene(buf, activeWorld, false)
		activeWorld.CameraX, activeWorld.CameraY = x, y
	} else {
		a.renderer.DrawWorldScene(buf, activeWorld, false)
	}

	var chronosAmt float32
	if a.ui.Scene == ui.ScenePlaying && a.world != nil && (a.world.Player.ChronosActive || a.world.BulletFreezeTimer > 0) {
		chronosAmt = 1.0
	}
	var rewindAmt float32
	if a.ui.Scene == ui.SceneGameOver {
		rewindAmt = 0.85
	}

	if a.save.Settings.Calm {
		chronosAmt = 0
		rewindAmt = 0
	}
	a.post.Present(screen, a.save.Settings.FilterMode, a.tick, chronosAmt, rewindAmt)

	if intro {
		if a.arrival > 30 {
			title, line := "CENTRO NEON", "LINEA 01"
			if activeWorld.IsCampus() {
				a.renderer.DrawCampusArrival(screen)
				return
			}
			a.renderer.DrawScaledText(screen, title, 33, 268, 2, color.RGBA{255, 240, 201, 255}, color.RGBA{43, 19, 46, 255})
			a.renderer.DrawTextColored(screen, line+"   /   PREMI PER SALTARE", 34, 301, color.White)
		}
		return
	}
	a.renderer.DrawHUDAndOverlays(screen, a.world)
	if a.resumeTicks > 0 && a.ui.Scene == ui.ScenePlaying {
		a.renderer.DrawScaledText(screen, []string{"1", "2", "3"}[(a.resumeTicks-1)/30], 310, 135, 4, color.White, color.Black)
	}
	if a.ui.Scene != ui.ScenePlaying {
		mx, my := ebiten.CursorPosition()
		a.ui.Draw(screen, a.renderer, &a.save, a.world, float32(mx), float32(my))
	}
}

// Layout fixes the internal virtual resolution at 640x360 (16:9 pixel-art).
func (a *App) Layout(_, _ int) (int, int) {
	return game.ScreenWidth, game.ScreenHeight
}

func main() {
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("GIRLBUS: NEON STOP")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(NewApp()); err != nil {
		log.Fatal(err)
	}
}

func (a *App) navigateModal(in *game.InputState) {
	mi := a.reader.ReadMenuInput()
	if a.modalGuardTimer > 0 {
		in.ChooseUpgrade = -1
		in.ShopAction = game.ShopActionNone
		in.SlotSpinJustPressed = false
	}
	if a.world.SlotModal.Active {
		return
	}
	n := 3
	if a.world.ShopMenu.Active {
		n = 4
	}
	if mi.Up || mi.Left || mi.Down || mi.Right {
		delta := 1
		if mi.Up || mi.Left {
			delta = -1
		}
		a.modalIndex = (a.modalIndex + delta + n) % n
		a.navFocus = true
	}
	if mi.Confirm && a.modalGuardTimer <= 0 {
		if !a.navFocus {
			for i := 0; i < n; i++ {
				rect := render.LevelUpCardRect(i)
				if n == 4 {
					rect = render.ShopChoiceRect(i)
				}
				if rect.Contains(in.MouseScreenX, in.MouseScreenY) {
					a.modalIndex = i
				}
			}
		}
		a.navFocus = true
		if n == 3 {
			in.ChooseUpgrade = a.modalIndex
		} else {
			in.ShopAction = a.modalIndex + 1
		}
	}
	if a.navFocus {
		rect := render.LevelUpCardRect(a.modalIndex)
		if n == 4 {
			rect = render.ShopChoiceRect(a.modalIndex)
		}
		a.renderer.SetMouseScreen(rect.X+5, rect.Y+5)
	}
}

func (a *App) triggerImpact(v float32) {
	if !a.save.Settings.Calm {
		a.post.TriggerImpact(v)
	}
}

func (a *App) updateLab(dt float32) error {
	if !ebiten.IsFocused() {
		return nil
	}
	w := a.world
	mi := a.reader.ReadMenuInput()
	a.renderer.SetMouseScreen(mi.MouseX, mi.MouseY)
	if mi.Pad {
		a.renderer.PadActive = true
	} else if mi.MouseLeftJustPressed {
		a.renderer.PadActive = false
	}
	if mi.Back && w.Trial == nil || input.IsPauseJustPressed() {
		if w.Trial != nil {
			w.Trial = nil
		} else {
			a.ui.LeaveLab()
		}
		return nil
	}
	p := &w.Player
	in := a.reader.Read(w.CameraX, w.CameraY, int(p.SelectedStopArch), 3, 0, 0, false, false)
	if w.Trial != nil {
		a.pointerX, a.pointerY = mi.MouseX, mi.MouseY
		w.Update(in, dt)
		if w.Trial == nil && a.save.Profile.Practice != w.LabBest {
			a.save.Profile.Practice = w.LabBest
			_ = meta.Save(a.save)
		}
		a.processWorldEvents()
		return nil
	}
	k := int(p.SelectedStopArch)
	if mi.Left || mi.Up {
		k = (k + 3) % 4
	}
	if mi.Right || mi.Down {
		k = (k + 1) % 4
	}
	start := mi.Confirm
	if in.SelectArchetype >= 0 {
		k = in.SelectArchetype
		start = true
	}
	for i := 0; i < 4; i++ {
		if (mi.MouseLeftJustPressed || (!start && (mi.MouseX != a.pointerX || mi.MouseY != a.pointerY))) && render.LabCard(i).Contains(mi.MouseX, mi.MouseY) {
			k = i
			start = start || mi.MouseLeftJustPressed
		}
	}
	a.pointerX, a.pointerY = mi.MouseX, mi.MouseY
	p.SelectedStopArch = game.Archetype(k)
	if mi.MouseLeftJustPressed && render.LabBack.Contains(mi.MouseX, mi.MouseY) {
		a.ui.LeaveLab()
		return nil
	}
	if start {
		w.PracticeTrial(p.SelectedStopArch)
		w.Trial.WaitRelease = in.MouseHeld || in.ActionHeld
		a.audio.PlaySFX(audio.SFXUIClick)
	}
	return nil
}
