package domain

type RoundReadinessInput struct {
	RoundNo             int
	Opened              bool
	EnvironmentRecorded bool
	EnvironmentValid    bool
	ObservationCoverage int
	RequiredCoverage    int
}

type RoundReadiness struct {
	RoundNo  int      `json:"round_no"`
	Ready    bool     `json:"ready"`
	Blockers []string `json:"blockers,omitempty"`
}

type ConclusionReadinessInput struct {
	Status            BatchStatus
	Allocated         bool
	ActiveTrays       int
	EffectiveCapacity int
	OpenReviews       int
	LockedReviews     int
	Rounds            []RoundReadinessInput
}

type ConclusionReadiness struct {
	Ready    bool             `json:"ready"`
	Blockers []string         `json:"blockers,omitempty"`
	Rounds   []RoundReadiness `json:"rounds"`
}

func EvaluateRoundReadiness(input RoundReadinessInput) RoundReadiness {
	readiness := RoundReadiness{RoundNo: input.RoundNo}
	if !input.Opened {
		readiness.Blockers = append(readiness.Blockers, "round is not opened")
	}
	if !input.EnvironmentRecorded {
		readiness.Blockers = append(readiness.Blockers, "environment reading is missing")
	}
	if input.EnvironmentRecorded && !input.EnvironmentValid {
		readiness.Blockers = append(readiness.Blockers, "environment reading is abnormal")
	}
	if input.RequiredCoverage == 0 {
		readiness.Blockers = append(readiness.Blockers, "valid tray count is zero")
	}
	if input.ObservationCoverage < input.RequiredCoverage {
		readiness.Blockers = append(readiness.Blockers, "effective tray observations are incomplete")
	}
	readiness.Ready = len(readiness.Blockers) == 0
	return readiness
}

func EvaluateConclusionReadiness(input ConclusionReadinessInput) ConclusionReadiness {
	readiness := ConclusionReadiness{}
	if IsTerminalStatus(input.Status) {
		readiness.Blockers = append(readiness.Blockers, "batch is terminal")
	}
	if !input.Allocated {
		readiness.Blockers = append(readiness.Blockers, "sample trays are not allocated")
	}
	if input.ActiveTrays == 0 {
		readiness.Blockers = append(readiness.Blockers, "valid tray count is zero")
	}
	if input.EffectiveCapacity == 0 {
		readiness.Blockers = append(readiness.Blockers, "valid capacity is zero")
	}
	if input.OpenReviews+input.LockedReviews > 0 {
		readiness.Blockers = append(readiness.Blockers, "review tasks are still open")
	}
	for _, round := range input.Rounds {
		roundReadiness := EvaluateRoundReadiness(round)
		readiness.Rounds = append(readiness.Rounds, roundReadiness)
		if !roundReadiness.Ready {
			readiness.Blockers = append(readiness.Blockers, roundReadiness.Blockers...)
		}
	}
	readiness.Blockers = uniqueStrings(readiness.Blockers)
	readiness.Ready = len(readiness.Blockers) == 0
	return readiness
}

func IsTerminalStatus(status BatchStatus) bool {
	return status == BatchTerminated || status == BatchClosed
}

func IsWritableStatus(status BatchStatus) bool {
	return status == BatchAllocated || status == BatchObserving || status == BatchReviewing || status == BatchConclusion
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
