package domain

type TraySummary struct {
	Total     int `json:"total"`
	Active    int `json:"active"`
	InReview  int `json:"in_review"`
	Damaged   int `json:"damaged"`
	Excluded  int `json:"excluded"`
	Capacity  int `json:"capacity"`
	Effective int `json:"effective_capacity"`
}

type RoundSummary struct {
	RoundNo               int    `json:"round_no"`
	Opened                bool   `json:"opened"`
	EnvironmentRecorded   bool   `json:"environment_recorded"`
	EnvironmentValid      bool   `json:"environment_valid"`
	EnvironmentIssue      string `json:"environment_issue,omitempty"`
	ObservationCount      int    `json:"observation_count"`
	EffectiveTrayCoverage int    `json:"effective_tray_coverage"`
	Complete              bool   `json:"complete"`
}

type ReviewSummary struct {
	Open   int `json:"open"`
	Locked int `json:"locked"`
	Closed int `json:"closed"`
}

type FlowSummary struct {
	Batch              Batch                 `json:"batch"`
	Trays              TraySummary           `json:"trays"`
	Rounds             []RoundSummary        `json:"rounds"`
	Reviews            ReviewSummary         `json:"reviews"`
	Conclusion         *InspectionConclusion `json:"conclusion,omitempty"`
	ConclusionReady    bool                  `json:"conclusion_ready"`
	ConclusionBlocked  []string              `json:"conclusion_blocked,omitempty"`
	TerminalWriteBlock bool                  `json:"terminal_write_block"`
}
