package meta

import "math"

// Filter mode constants for post-processing shader selection.
const (
	FilterOff     = 0
	FilterWarmCRT = 1
	FilterVHS     = 2
)

// Keep the saved side preference for players switching back to lateral panels.
const (
	DirModeRight = 0
	DirModeLeft  = 1
)

// Player skin constants.
const (
	SkinAlfredoBase  = 0
	SkinNeonDrip     = 1
	SkinBanana       = 2
	SkinChickenWing  = 3
	SkinCyberSamurai = 4
	PlayerSkinCount  = 5
)

// Bus skin constants.
const (
	BusNeonClassic = 0
	BusGoldDrift   = 1
	BusSkinCount   = 2
)

// Settings holds persisted audio, display, shader, and control options.
type Settings struct {
	Keys          [10]string `json:"keys"`
	Calm          bool       `json:"calm"`
	HitMarker     bool       `json:"hit_marker"`
	Pace          int        `json:"pace"`
	Deadzone      int        `json:"deadzone"`
	FilterMode    int        `json:"filter_mode"`
	MasterVol     float64    `json:"master_vol"`
	MusicVol      float64    `json:"music_vol"`
	SFXVol        float64    `json:"sfx_vol"`
	Fullscreen    bool       `json:"fullscreen"`
	ScreenShake   bool       `json:"screen_shake"`
	ShowFPS       bool       `json:"show_fps"`
	ChronosToggle bool       `json:"chronos_toggle"`
	SidePanel     bool       `json:"side_panel"`
	DirInputMode  int        `json:"dir_input_mode"`
}

// PanelPosition keeps existing profiles on the new close layout until they
// explicitly select one of the side positions.
func (s Settings) PanelPosition() int {
	if !s.SidePanel {
		return 0
	}
	return 1 + s.DirInputMode
}

func (s *Settings) CyclePanel(delta int) {
	next := (s.PanelPosition() + delta + 3) % 3
	s.SidePanel = next != 0
	if s.SidePanel {
		s.DirInputMode = next - 1
	}
}

// Profile holds persisted player progression, stats, and cosmetic selections.
type Profile struct {
	LastLine           string                `json:"last_line,omitempty"`
	Records            map[string]LineRecord `json:"records,omitempty"`
	Practice           [4]int                `json:"practice,omitempty"`
	BestScore          int                   `json:"best_score"`
	BestTimeSec        int                   `json:"best_time_sec"`
	TotalRuns          int                   `json:"total_runs"`
	TotalGirlsBoarded  int                   `json:"total_girls_boarded"`
	BossDefeatedMask   uint8                 `json:"boss_defeated_mask"`
	UnlockedChallenges map[string]bool       `json:"unlocked_challenges"`
	SelectedPlayerSkin int                   `json:"selected_player_skin"`
	SelectedBusSkin    int                   `json:"selected_bus_skin"`
	SelectedTitle      string                `json:"selected_title"`
}

// SaveData is the root persisted save payload.
type SaveData struct {
	Settings Settings `json:"settings"`
	Profile  Profile  `json:"profile"`
}

// DefaultSaveData returns clean initial settings and an empty profile.
func DefaultSaveData() SaveData {
	return SaveData{
		Settings: Settings{
			FilterMode:    FilterWarmCRT,
			MasterVol:     0.80,
			MusicVol:      0.65,
			SFXVol:        0.85,
			Fullscreen:    false,
			ScreenShake:   true,
			ShowFPS:       false,
			ChronosToggle: false,
			DirInputMode:  DirModeRight,
		},
		Profile: Profile{
			UnlockedChallenges: make(map[string]bool),
			SelectedPlayerSkin: SkinAlfredoBase,
			SelectedBusSkin:    BusNeonClassic,
		},
	}
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Normalize clamps settings, ensures non-nil maps, and validates selected skins.
func (s *SaveData) Normalize() {
	s.Profile.cleanRecords()
	s.Settings.Pace = max(0, min(2, s.Settings.Pace))
	s.Settings.Deadzone = max(0, min(2, s.Settings.Deadzone))
	if s.Settings.FilterMode < FilterOff {
		s.Settings.FilterMode = FilterOff
	} else if s.Settings.FilterMode > FilterVHS {
		s.Settings.FilterMode = FilterVHS
	}
	if s.Settings.DirInputMode < DirModeRight {
		s.Settings.DirInputMode = DirModeRight
	} else if s.Settings.DirInputMode > DirModeLeft {
		s.Settings.DirInputMode = DirModeLeft
	}

	s.Settings.MasterVol = clamp01(s.Settings.MasterVol)
	s.Settings.MusicVol = clamp01(s.Settings.MusicVol)
	s.Settings.SFXVol = clamp01(s.Settings.SFXVol)

	if s.Profile.UnlockedChallenges == nil {
		s.Profile.UnlockedChallenges = make(map[string]bool)
	}

	if s.Profile.BestScore < 0 {
		s.Profile.BestScore = 0
	}
	if s.Profile.BestTimeSec < 0 {
		s.Profile.BestTimeSec = 0
	}
	if s.Profile.TotalRuns < 0 {
		s.Profile.TotalRuns = 0
	}
	if s.Profile.TotalGirlsBoarded < 0 {
		s.Profile.TotalGirlsBoarded = 0
	}

	if s.Profile.SelectedPlayerSkin < 0 || s.Profile.SelectedPlayerSkin >= PlayerSkinCount ||
		!s.Profile.IsPlayerSkinUnlocked(s.Profile.SelectedPlayerSkin) {
		s.Profile.SelectedPlayerSkin = SkinAlfredoBase
	}
	if s.Profile.SelectedBusSkin < 0 || s.Profile.SelectedBusSkin >= BusSkinCount ||
		!s.Profile.IsBusSkinUnlocked(s.Profile.SelectedBusSkin) {
		s.Profile.SelectedBusSkin = BusNeonClassic
	}
	if !s.Profile.IsTitleUnlocked(s.Profile.SelectedTitle) {
		s.Profile.SelectedTitle = ""
	}
}

// MarkBossDefeated records that the given BossKind (0..5) has been defeated.
func (p *Profile) MarkBossDefeated(bossKind int) {
	if bossKind < 0 || bossKind >= 6 {
		return
	}
	p.BossDefeatedMask |= 1 << uint(bossKind)
}

// IsBossDefeated reports whether the given BossKind (0..5) has been defeated.
func (p Profile) IsBossDefeated(bossKind int) bool {
	if bossKind < 0 || bossKind >= 6 {
		return false
	}
	return (p.BossDefeatedMask & (1 << uint(bossKind))) != 0
}

// AllSixBossesDefeated reports whether all 6 bosses (bits 0..5) are defeated.
func (p Profile) AllSixBossesDefeated() bool {
	return (p.BossDefeatedMask & 0x3F) == 0x3F
}

// IsPlayerSkinUnlocked reports whether the given player skin index is unlocked.
func (p Profile) IsPlayerSkinUnlocked(skin int) bool {
	switch skin {
	case SkinAlfredoBase:
		return true
	case SkinNeonDrip:
		return p.UnlockedChallenges["first_ride"]
	case SkinBanana:
		return p.UnlockedChallenges["full_bus"]
	case SkinChickenWing:
		return p.UnlockedChallenges["all_synergies"]
	case SkinCyberSamurai:
		return p.UnlockedChallenges["chaos_king_5star"]
	default:
		return false
	}
}

type titleUnlockRule struct {
	challengeID string
	title       string
}

var titleUnlockRules = []titleUnlockRule{
	{challengeID: "cats", title: "Gattaro Neon"},
	{challengeID: "stamps", title: "Con lode"},
	{challengeID: "perfect_surgeon", title: "Veterano"},
	{challengeID: "outlaw_3star", title: "Gloria Criminale"},
	{challengeID: "beat_rector_3star", title: "Onore della Strada"},
	{challengeID: "beat_mom_clean", title: "Figlio Modello"},
}

// UnlockedTitles returns "" (no title) followed by each unlocked title in stable order.
func (p Profile) UnlockedTitles() []string {
	out := make([]string, 0, 1+len(titleUnlockRules))
	out = append(out, "")
	for _, rule := range titleUnlockRules {
		if p.UnlockedChallenges[rule.challengeID] {
			out = append(out, rule.title)
		}
	}
	return out
}

// IsTitleUnlocked reports whether title is "" or unlocked by its corresponding challenge.
func (p Profile) IsTitleUnlocked(title string) bool {
	if title == "" {
		return true
	}
	for _, rule := range titleUnlockRules {
		if rule.title == title {
			return p.UnlockedChallenges[rule.challengeID]
		}
	}
	return false
}

// IsBusSkinUnlocked reports whether the given bus skin index is unlocked.
func (p Profile) IsBusSkinUnlocked(skin int) bool {
	switch skin {
	case BusNeonClassic:
		return true
	case BusGoldDrift:
		return p.UnlockedChallenges["rizz_jackpot"]
	default:
		return false
	}
}

// IsBossRushUnlocked reports whether Boss Rush mode has been unlocked.
func (p Profile) IsBossRushUnlocked() bool {
	return p.UnlockedChallenges["all_6_bosses"] || p.AllSixBossesDefeated()
}

// PlayerSkinName returns the Italian arcade display name for a player skin.
func (p Profile) PlayerSkinName(skin int) string {
	switch skin {
	case SkinAlfredoBase:
		return "Alfredo Base"
	case SkinNeonDrip:
		return "Neon Drip"
	case SkinBanana:
		return "Alfredo Banana"
	case SkinChickenWing:
		return "Aletta di Pollo"
	case SkinCyberSamurai:
		return "Cyber-Samurai Zero"
	default:
		return "Sconosciuta"
	}
}

// BusSkinName returns the Italian arcade display name for a bus skin.
func (p Profile) BusSkinName(skin int) string {
	switch skin {
	case BusNeonClassic:
		return "Autobus Neon"
	case BusGoldDrift:
		return "Autobus Dorato Drift"
	default:
		return "Sconosciuto"
	}
}
