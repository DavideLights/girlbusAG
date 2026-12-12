package game

// Stable IDs also key profile records. A postcard-only route has no game rules.
const CityID = "neon_center"
const RushID = "boss_rush"

type LineRules struct {
	ID, Name, Turbo     string
	Cast, Labels        [ArchCount]string
	BossTimes           [4]float32
	Final               BossKind
	Spotlight           [2]BossKind
	TrialPass, ExamPass int
}

var Lines = [...]LineRules{
	{ID: CityID, Name: "Centro Neon", Cast: [4]string{"emo", "student", "kawaii", "gyaru"}, Labels: [4]string{"EMO", "STUDENTESSA", "KAWAII", "GYARU"}, Turbo: "Velocità prove +22%, fermata +2,5 s e combo +1,5 s", BossTimes: [4]float32{105, 225, 355, 485}, Final: BossMom, Spotlight: [2]BossKind{BossBestFriend, BossLover}},
	{ID: CampusID, Name: "Università", Cast: [4]string{"chitarra", "volley", "docente", "bidello"}, Labels: [4]string{"MUSICISTA", "VOLLEY", "PROF.SSA", "BIDELLO"}, Turbo: "Più margine a tempo. Penna e panno +0,22 s. Fermata +2,5 s", BossTimes: [4]float32{50, 105, 160, 215}, Final: BossRector, Spotlight: [2]BossKind{BossProfessor, BossExecutive}, TrialPass: 60, ExamPass: 75},
}

func LineByID(id string) LineRules {
	for _, l := range Lines {
		if l.ID == id {
			return l
		}
	}
	panic("unknown playable line " + id)
}
func (w *World) RecordID() string {
	if w.BossRushMode {
		return RushID
	}
	return w.MapID
}

// Preserve the random third encounter and make the first clear distinctive.
// Rematches retain the full original pool.
func (w *World) FirstTour() {
	if w.BossRushMode || len(w.BossSchedule) != 4 {
		return
	}
	for _, featured := range w.Line.Spotlight {
		present := false
		for _, b := range w.BossSchedule[:3] {
			if b == featured {
				present = true
			}
		}
		if !present {
			for i, b := range w.BossSchedule[:3] {
				if b != w.Line.Spotlight[0] && b != w.Line.Spotlight[1] {
					w.BossSchedule[i] = featured
					break
				}
			}
		}
	}
	w.BossSchedule[3] = w.Line.Final
}

func (w *World) cityRecovery() bool {
	return w.MapID == CityID && !w.TutorialMode && !w.BossRushMode && !w.OverdriveActive && w.Player.HP <= 2 && w.DifficultyTier >= 2
}
func (w *World) CanDirect(arch Archetype, matched, boss bool) bool {
	return w.ExpressTime > 0 && matched && !boss && arch != w.ExpressFrom
}
