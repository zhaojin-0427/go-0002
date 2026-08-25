package domain

import "time"

type AuditSeverity string

const (
	AuditInfo    AuditSeverity = "info"
	AuditWarning AuditSeverity = "warning"
	AuditBlocked AuditSeverity = "blocked"
)

type AuditEvent struct {
	Sequence int           `json:"sequence"`
	At       time.Time     `json:"at,omitempty"`
	Stage    string        `json:"stage"`
	Code     string        `json:"code"`
	Message  string        `json:"message"`
	Severity AuditSeverity `json:"severity"`
}

type BatchAuditReport struct {
	BatchID            int64        `json:"batch_id"`
	BatchNumber        string       `json:"batch_number"`
	Status             BatchStatus  `json:"status"`
	Events             []AuditEvent `json:"events"`
	OpenReviewTasks    int          `json:"open_review_tasks"`
	LockedReviewTasks  int          `json:"locked_review_tasks"`
	ClosedReviewTasks  int          `json:"closed_review_tasks"`
	AbnormalRounds     []int        `json:"abnormal_rounds,omitempty"`
	MissingRounds      []int        `json:"missing_rounds,omitempty"`
	ObservationRecords int          `json:"observation_records"`
}

func (r *BatchAuditReport) AddEvent(event AuditEvent) {
	event.Sequence = len(r.Events) + 1
	r.Events = append(r.Events, event)
}
