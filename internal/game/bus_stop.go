package game

import "math/rand"

// BusStop represents a deployed Neon Bus Stop shelter with tactical radius, back-glass shield,
// hooked girls/boss tether, diegetic minigame, and 4-step boarding combo.
type BusStop struct {
	ID               int
	X, Y             float32
	Arch             Archetype
	Active           bool
	CaptureRadius    float32
	ThrowRange       float32
	ShieldHP         int
	MaxShieldHP      int
	LifeTimer        float32
	MaxLifeTimer     float32
	ShieldFlashTimer float32
	DeployAge        float32

	InZTL       bool
	GoldenZTL   bool
	InBusBay    bool
	PerfectDrop bool

	HookedGirlIDs []int
	HookedBoss    bool

	PlayerInside       bool
	CoyoteTimer        float32
	AlVoloBoosted      bool
	SynergyActive      bool
	EmoAbsorbAvailable bool
	BellTimer          float32
	HotspotZapTimer    float32

	Minigame         MinigameState
	Combo            ComboState
	BusRushTriggered bool
	CampusScore      int
}

// DirectionOrigin follows Alfredo in screen space, independent of shake.
// Near a map boundary reserve enough room for all four arrows and the HUD.
func (w *World) DirectionOrigin() (float32, float32) {
	return clamp32(w.Player.X-w.CameraX, 56, ScreenWidth-56),
		clamp32(w.Player.Y-w.CameraY, w.StopSafeTopY()+55, ScreenHeight-105)
}

// FocusedStop is shared by controls, simulation and prompts. Only point
// back to the closest outside stop when no stop accepts input.
func (w *World) FocusedStop() *BusStop {
	var best *BusStop
	var distance float32
	for i := range w.Stops {
		st := &w.Stops[i]
		if !st.Active || st.BusRushTriggered {
			continue
		}
		d := distSq(w.Player.X, w.Player.Y, st.X, st.Y)
		if best == nil || (st.PlayerInside && !best.PlayerInside) || (st.PlayerInside == best.PlayerInside && d < distance) {
			best, distance = st, d
		}
	}
	return best
}

// NewBusStop constructs an active BusStop at (x, y) using Alfredo's current range multiplier.
func NewBusStop(id int, x, y float32, arch Archetype, rangeMult float32, inZTL, inBusBay, perfectDrop bool, rng *rand.Rand) BusStop {
	spec := GetArchetypeSpec(arch)
	capR := spec.CaptureRadius * rangeMult
	if inZTL {
		capR *= 1.30 // ZTL risk/reward bonus: +30% capture radius
	}
	throwR := spec.ThrowRange * rangeMult
	shieldHP := spec.ShieldHP
	if inBusBay {
		shieldHP += 2 // Legal BUS Bay bonus: +2 Back-Glass Shield HP
	}

	return BusStop{
		ID:              id,
		X:               x,
		Y:               y,
		Arch:            arch,
		Active:          true,
		CaptureRadius:   capR,
		ThrowRange:      throwR,
		ShieldHP:        shieldHP,
		MaxShieldHP:     shieldHP,
		LifeTimer:       14.0,
		MaxLifeTimer:    14.0,
		InZTL:           inZTL,
		InBusBay:        inBusBay,
		PerfectDrop:     perfectDrop,
		HookedGirlIDs:   make([]int, 0, 8),
		BellTimer:       1.2,
		HotspotZapTimer: 0.75,
		Minigame:        NewMinigameState(arch, perfectDrop, rng),
	}
}

// GrazeRadius returns the effective Kawaii Tear-Graze radius (doubled on MOE CRITICAL synergy).
func (s *BusStop) GrazeRadius() float32 {
	if s.Arch == ArchKawaii && s.SynergyActive {
		return BaseGrazeRadius * 2.0
	}
	return BaseGrazeRadius
}

// ActivateSynergy enables archetype-specific Synergy perks on this BusStop.
func (s *BusStop) ActivateSynergy() {
	if s.SynergyActive {
		return
	}
	s.SynergyActive = true
	s.Minigame.ApplySynergy()
	if s.Arch == ArchEmo {
		s.EmoAbsorbAvailable = true
	}
}

// NeonBus is the unstoppable neon express bus summoned at Combo completion.
type NeonBus struct {
	Active              bool
	X, Y                float32
	TargetStopID        int
	PortalIn, PortalOut float32
	Speed               float32
	Arch                Archetype
	InZTL               bool
	Synergy             bool
	Collected           bool
}

// NewNeonBus spawns a NeonBus streaking from the left edge along stop.Y.
func NewNeonBus(stop *BusStop) NeonBus {
	return NeonBus{
		Active:       true,
		X:            -100,
		Y:            stop.Y,
		TargetStopID: stop.ID,
		Speed:        BusRushSpeed,
		Arch:         stop.Arch,
		InZTL:        stop.InZTL,
		Synergy:      stop.SynergyActive,
	}
}
