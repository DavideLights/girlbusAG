package meta

import (
	"encoding/json"
	"testing"
)

func TestLegacyLineRecords(t *testing.T) {
	s := DefaultSaveData()
	if err := json.Unmarshal([]byte(`{"profile":{"best_score":54321,"unlocked_challenges":{"first_ride":true},"selected_player_skin":1}}`), &s); err != nil {
		t.Fatal(err)
	}
	s.Normalize()
	p := &s.Profile
	if p.BestScore != 54321 || p.Records["campus"].Score != 0 || p.SelectedPlayerSkin != 1 {
		t.Fatal(p)
	}
	p.LastLine = "campus"
	p.FinishLine("campus", 200, 3, [4]int{100, 93, 0, 85}, true)
	p.FinishLine("campus", 300, 2, [4]int{0, 85, 96, 0}, false)
	p.FinishLine("boss_rush", 900, 5, [4]int{}, true)
	if !p.FindSecret("campus", 4, "stamps") || p.FindSecret("campus", 4, "stamps") {
		t.Fatal("duplicate reward")
	}
	p.SelectedTitle = "Con lode"
	p.Practice[2] = 80
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var copy SaveData
	if err = json.Unmarshal(b, &copy); err != nil {
		t.Fatal(err)
	}
	copy.Normalize()
	r := copy.Profile.Records["campus"]
	if r.Medal() != "ORO" || r.Wins != 1 || r.Streak != 3 || r.Score != 300 || r.Trials != [4]int{100, 93, 96, 85} || copy.Profile.LastLine != "campus" || copy.Profile.SelectedTitle != "Con lode" || copy.Profile.Practice[2] != 80 {
		t.Fatal(copy)
	}
}
