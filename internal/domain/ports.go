package domain

import "context"

type BatchRepository interface {
	CreateBatch(context.Context, Batch) (Batch, error)
	GetBatch(context.Context, int64) (Batch, error)
	ListBatches(context.Context) ([]Batch, error)
	UpdateBatchStatus(context.Context, int64, BatchStatus, string) error
	SaveTrays(context.Context, int64, []SampleTray) error
	ListTrays(context.Context, int64) ([]SampleTray, error)
	OpenRound(context.Context, ObservationRound) (ObservationRound, error)
	GetRound(context.Context, int64, int) (ObservationRound, error)
	ListRounds(context.Context, int64) ([]ObservationRound, error)
	SaveEnvironment(context.Context, EnvironmentReading) (EnvironmentReading, error)
	GetEnvironment(context.Context, int64, int) (EnvironmentReading, error)
	SaveObservation(context.Context, ObservationRecord) (ObservationRecord, error)
	ListObservations(context.Context, int64, int) ([]ObservationRecord, error)
	CreateReviewTask(context.Context, ReviewTask) (ReviewTask, error)
	GetReviewTask(context.Context, int64) (ReviewTask, error)
	ListReviewTasks(context.Context, int64) ([]ReviewTask, error)
	UpdateReviewTask(context.Context, ReviewTask) error
	SaveConclusion(context.Context, InspectionConclusion) (InspectionConclusion, error)
	GetConclusion(context.Context, int64) (InspectionConclusion, error)
}
