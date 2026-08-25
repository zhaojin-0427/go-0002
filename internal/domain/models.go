package domain

import "time"

type Batch struct {
	ID              int64
	Number          string
	Crop            CropKind
	Status          BatchStatus
	SubmittedDate   time.Time
	InspectionDays  int
	TrayCount       int
	TrayCapacity    int
	TerminateReason string
}

type TrayStatus string

const (
	TrayActive   TrayStatus = "active"
	TrayReview   TrayStatus = "review"
	TrayDamaged  TrayStatus = "damaged"
	TrayExcluded TrayStatus = "excluded"
)

type SampleTray struct {
	ID                  int64
	BatchID             int64
	Number              int
	GreenhouseArea      string
	Rack                int
	Layer               int
	Slot                int
	Capacity            int
	Status              TrayStatus
	Damaged             bool
	Excluded            bool
	CurrentReviewTaskID int64
}

type ObservationRound struct {
	ID          int64
	BatchID     int64
	RoundNo     int
	PlannedDate time.Time
	Opened      bool
	OpenedAt    time.Time
	ClosedAt    time.Time
}

type EnvironmentReading struct {
	ID             int64
	BatchID        int64
	RoundNo        int
	Temperature    float64
	Humidity       float64
	Recorder       string
	RecordedAt     time.Time
	Valid          bool
	AbnormalReason string
}

type ObservationRecord struct {
	ID             int64
	BatchID        int64
	RoundNo        int
	TrayID         int64
	Observer       string
	Germinated     int
	Molded         int
	Damaged        int
	Abnormal       bool
	ConfirmedAt    time.Time
	IdempotencyKey string
	Version        int
}

type ReviewStatus string

const (
	ReviewOpen   ReviewStatus = "open"
	ReviewLocked ReviewStatus = "locked"
	ReviewClosed ReviewStatus = "closed"
)

type ReviewDecision string

const (
	ReviewKeep    ReviewDecision = "keep"
	ReviewDamage  ReviewDecision = "damage"
	ReviewExclude ReviewDecision = "exclude"
)

type ReviewTask struct {
	ID             int64
	BatchID        int64
	TrayID         int64
	SourceRecordID int64
	Reason         string
	Status         ReviewStatus
	LockedBy       string
	LockedAt       time.Time
	LockExpiresAt  time.Time
	Decision       ReviewDecision
	Note           string
}

type ConclusionDecision string

const (
	ConclusionPassed     ConclusionDecision = "合格"
	ConclusionLowRate    ConclusionDecision = "低发芽率不合格"
	ConclusionTerminated ConclusionDecision = "提前终止"
)

type InspectionConclusion struct {
	ID              int64
	BatchID         int64
	ValidTrayCount  int
	ValidCapacity   int
	TotalGerminated int
	GerminationRate float64
	Decision        ConclusionDecision
	GeneratedAt     time.Time
	BasisSummary    string
}
