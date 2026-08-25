package app

import (
	"context"
	"fmt"
	"time"

	"seed-germination-inspection/internal/domain"
)

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	repo  domain.BatchRepository
	clock Clock
}

func NewService(repo domain.BatchRepository, clock Clock) *Service {
	if clock == nil {
		clock = SystemClock{}
	}
	return &Service{repo: repo, clock: clock}
}

func (s *Service) GetBatch(ctx context.Context, id int64) (domain.Batch, error) {
	return s.repo.GetBatch(ctx, id)
}

func (s *Service) ListBatches(ctx context.Context) ([]domain.Batch, error) {
	return s.repo.ListBatches(ctx)
}

func (s *Service) ListReviewTasks(ctx context.Context, batchID int64) ([]domain.ReviewTask, error) {
	return s.repo.ListReviewTasks(ctx, batchID)
}

func (s *Service) ListTrays(ctx context.Context, batchID int64) ([]domain.SampleTray, error) {
	return s.repo.ListTrays(ctx, batchID)
}

func (s *Service) ListObservations(ctx context.Context, batchID int64, roundNo int) ([]domain.ObservationRecord, error) {
	return s.repo.ListObservations(ctx, batchID, roundNo)
}

func (s *Service) GetConclusion(ctx context.Context, batchID int64) (domain.InspectionConclusion, error) {
	return s.repo.GetConclusion(ctx, batchID)
}

type CreateBatchInput struct {
	Number        string
	Crop          domain.CropKind
	SubmittedDate time.Time
	TrayCount     int
	TrayCapacity  int
}

func (s *Service) CreateBatch(ctx context.Context, in CreateBatchInput) (domain.Batch, error) {
	rule, ok := domain.RuleForCrop(in.Crop)
	if !ok {
		return domain.Batch{}, domain.NewError(domain.ErrInvalidCrop, "unsupported crop kind")
	}
	if in.TrayCount <= 0 || in.TrayCapacity <= 0 || in.Number == "" {
		return domain.Batch{}, domain.NewError(domain.ErrInvalidObservation, "batch number, tray count and capacity are required")
	}
	return s.repo.CreateBatch(ctx, domain.Batch{
		Number:         in.Number,
		Crop:           in.Crop,
		Status:         domain.BatchFiled,
		SubmittedDate:  in.SubmittedDate,
		InspectionDays: rule.InspectionDays,
		TrayCount:      in.TrayCount,
		TrayCapacity:   in.TrayCapacity,
	})
}

func (s *Service) AllocateTrays(ctx context.Context, batchID int64) ([]domain.SampleTray, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if err := domain.EnsureTransition(batch.Status, domain.BatchAllocated); err != nil {
		return nil, err
	}
	trays := AllocateDeterministicTrays(batch)
	if err := s.repo.SaveTrays(ctx, batchID, trays); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBatchStatus(ctx, batchID, domain.BatchAllocated, ""); err != nil {
		return nil, err
	}
	return s.repo.ListTrays(ctx, batchID)
}

func (s *Service) OpenRound(ctx context.Context, batchID int64, roundNo int) (domain.ObservationRound, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.ObservationRound{}, err
	}
	if batch.Status == domain.BatchTerminated || batch.Status == domain.BatchClosed {
		return domain.ObservationRound{}, domain.NewError(domain.ErrInvalidState, "batch is terminal")
	}
	if batch.Status == domain.BatchFiled {
		return domain.ObservationRound{}, domain.NewError(domain.ErrInvalidState, "sample trays must be allocated before opening rounds")
	}
	if roundNo < 1 || roundNo > batch.InspectionDays {
		return domain.ObservationRound{}, domain.NewError(domain.ErrInvalidObservation, "round number is outside inspection days")
	}
	planned := batch.SubmittedDate.AddDate(0, 0, roundNo-1)
	return s.repo.OpenRound(ctx, domain.ObservationRound{
		BatchID:     batchID,
		RoundNo:     roundNo,
		PlannedDate: planned,
		Opened:      true,
		OpenedAt:    s.clock.Now(),
	})
}

func AllocateDeterministicTrays(batch domain.Batch) []domain.SampleTray {
	trays := make([]domain.SampleTray, 0, batch.TrayCount)
	for i := 1; i <= batch.TrayCount; i++ {
		trays = append(trays, domain.SampleTray{
			BatchID:        batch.ID,
			Number:         i,
			GreenhouseArea: fmt.Sprintf("A%d", ((i-1)/24)+1),
			Rack:           ((i - 1) / 8) + 1,
			Layer:          (((i - 1) / 4) % 2) + 1,
			Slot:           ((i - 1) % 4) + 1,
			Capacity:       batch.TrayCapacity,
			Status:         domain.TrayActive,
		})
	}
	return trays
}

func (s *Service) RecordEnvironment(ctx context.Context, batchID int64, roundNo int, temperature, humidity float64, recorder string) (domain.EnvironmentReading, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.EnvironmentReading{}, err
	}
	if batch.Status == domain.BatchTerminated || batch.Status == domain.BatchClosed {
		return domain.EnvironmentReading{}, domain.NewError(domain.ErrInvalidState, "batch is terminal")
	}
	round, err := s.repo.GetRound(ctx, batchID, roundNo)
	if err != nil || !round.Opened {
		return domain.EnvironmentReading{}, domain.NewError(domain.ErrInvalidState, "round must be opened before environment recording")
	}
	rule, _ := domain.RuleForCrop(batch.Crop)
	valid, reason := domain.ValidateEnvironment(rule, temperature, humidity)
	return s.repo.SaveEnvironment(ctx, domain.EnvironmentReading{
		BatchID:        batchID,
		RoundNo:        roundNo,
		Temperature:    temperature,
		Humidity:       humidity,
		Recorder:       recorder,
		RecordedAt:     s.clock.Now(),
		Valid:          valid,
		AbnormalReason: reason,
	})
}

type ObservationInput struct {
	RoundNo        int
	TrayID         int64
	Observer       string
	Germinated     int
	Molded         int
	Damaged        int
	Abnormal       bool
	IdempotencyKey string
}

func (s *Service) SubmitObservation(ctx context.Context, batchID int64, in ObservationInput) (domain.ObservationRecord, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.ObservationRecord{}, err
	}
	if batch.Status == domain.BatchTerminated || batch.Status == domain.BatchClosed {
		return domain.ObservationRecord{}, domain.NewError(domain.ErrInvalidState, "batch is terminal")
	}
	round, err := s.repo.GetRound(ctx, batchID, in.RoundNo)
	if err != nil || !round.Opened {
		return domain.ObservationRecord{}, domain.NewError(domain.ErrInvalidState, "round is not opened")
	}
	env, err := s.repo.GetEnvironment(ctx, batchID, in.RoundNo)
	if err != nil {
		return domain.ObservationRecord{}, domain.NewError(domain.ErrEnvironmentMissing, "environment reading is required before observation")
	}
	if !env.Valid {
		return domain.ObservationRecord{}, domain.NewError(domain.ErrEnvironmentInvalid, env.AbnormalReason)
	}
	tray, err := findTray(ctx, s.repo, batchID, in.TrayID)
	if err != nil {
		return domain.ObservationRecord{}, err
	}
	if err := domain.ValidateObservation(tray, in.Germinated, in.Molded, in.Damaged); err != nil {
		return domain.ObservationRecord{}, err
	}
	record, err := s.repo.SaveObservation(ctx, domain.ObservationRecord{
		BatchID:        batchID,
		RoundNo:        in.RoundNo,
		TrayID:         in.TrayID,
		Observer:       in.Observer,
		Germinated:     in.Germinated,
		Molded:         in.Molded,
		Damaged:        in.Damaged,
		Abnormal:       in.Abnormal || in.Molded > 0 || in.Damaged > 0,
		ConfirmedAt:    s.clock.Now(),
		IdempotencyKey: in.IdempotencyKey,
		Version:        1,
	})
	if err != nil {
		return domain.ObservationRecord{}, err
	}
	if record.Abnormal {
		_, _ = s.repo.CreateReviewTask(ctx, domain.ReviewTask{
			BatchID:        batchID,
			TrayID:         in.TrayID,
			SourceRecordID: record.ID,
			Reason:         "abnormal observation",
			Status:         domain.ReviewOpen,
		})
		_ = s.repo.UpdateBatchStatus(ctx, batchID, domain.BatchReviewing, "")
	} else if batch.Status == domain.BatchAllocated {
		_ = s.repo.UpdateBatchStatus(ctx, batchID, domain.BatchObserving, "")
	}
	return record, nil
}

func findTray(ctx context.Context, repo domain.BatchRepository, batchID, trayID int64) (domain.SampleTray, error) {
	trays, err := repo.ListTrays(ctx, batchID)
	if err != nil {
		return domain.SampleTray{}, err
	}
	for _, tray := range trays {
		if tray.ID == trayID {
			return tray, nil
		}
	}
	return domain.SampleTray{}, domain.NewError(domain.ErrNotFound, "sample tray not found")
}
