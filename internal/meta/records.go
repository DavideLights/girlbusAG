package meta

// Unknown historical scores stay in Profile.BestScore, never attributed to a line.
type LineRecord struct {
	Score   int    `json:"score"`
	Wins    int    `json:"wins"`
	Streak  int    `json:"streak"`
	Secrets int    `json:"secrets"`
	Trials  [4]int `json:"trials"`
}

func (p *Profile) cleanRecords() {
	for i, v := range p.Practice {
		p.Practice[i] = max(0, min(100, v))
	}
	for id, r := range p.Records {
		r.Score = max(0, r.Score)
		r.Wins = max(0, r.Wins)
		r.Streak = max(0, r.Streak)
		r.Secrets = max(0, min(4, r.Secrets))
		for i, v := range r.Trials {
			r.Trials[i] = max(0, min(100, v))
		}
		p.Records[id] = r
	}
}

func (p *Profile) FinishLine(id string, score, streak int, best [4]int, won bool) {
	if p.Records == nil {
		p.Records = make(map[string]LineRecord)
	}
	r := p.Records[id]
	r.Score = max(score, r.Score)
	r.Streak = max(streak, r.Streak)
	if won {
		r.Wins++
	}
	for i, v := range best {
		r.Trials[i] = max(r.Trials[i], v)
	}
	p.Records[id] = r
}
func (p *Profile) FindSecret(id string, n int, key string) bool {
	if p.Records == nil {
		p.Records = make(map[string]LineRecord)
	}
	r := p.Records[id]
	r.Secrets = max(r.Secrets, n)
	p.Records[id] = r
	if n < 4 || p.UnlockedChallenges[key] {
		return false
	}
	if p.UnlockedChallenges == nil {
		p.UnlockedChallenges = make(map[string]bool)
	}
	p.UnlockedChallenges[key] = true
	return true
}
func (r LineRecord) Medal() string {
	if r.Wins >= 1 && r.Secrets == 4 {
		return "ORO"
	}
	if r.Wins >= 1 {
		return "ARGENTO"
	}
	if r.Score > 0 {
		return "BRONZO"
	}
	return ""
}
