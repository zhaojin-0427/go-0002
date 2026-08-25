package app

import (
	"context"
	"fmt"

	"seed-germination-inspection/internal/domain"
)

func (s *Service) TerminateBatch(ctx context.Context, batchID int64, reason string) error {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return err
	}
	if batch.Status == domain.BatchClosed || batch.Status == domain.BatchTerminated {
		return domain.NewError(domain.ErrInvalidState, "batch is terminal")
	}
	return s.repo.UpdateBatchStatus(ctx, batchID, domain.BatchTerminated, reason)
}

func (s *Service) GenerateConclusion(ctx context.Context, batchID int64) (domain.InspectionConclusion, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.InspectionConclusion{}, err
	}
	if batch.Status == domain.BatchTerminated {
		return domain.InspectionConclusion{}, domain.NewError(domain.ErrInvalidState, "batch was terminated")
	}
	if batch.Status == domain.BatchClosed {
		return s.repo.GetConclusion(ctx, batchID)
	}
	for roundNo := 1; roundNo <= batch.InspectionDays; roundNo++ {
		round, err := s.repo.GetRound(ctx, batchID, roundNo)
		if err != nil || !round.Opened {
			return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "all inspection rounds must be opened")
		}
		env, err := s.repo.GetEnvironment(ctx, batchID, roundNo)
		if err != nil {
			return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "all inspection rounds require environment readings")
		}
		if !env.Valid {
			return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "abnormal environment reading blocks conclusion")
		}
	}
	trays, err := s.repo.ListTrays(ctx, batchID)
	if err != nil {
		return domain.InspectionConclusion{}, err
	}
	records, err := s.repo.ListObservations(ctx, batchID, batch.InspectionDays)
	if err != nil {
		return domain.InspectionConclusion{}, err
	}
	byTray := map[int64]domain.ObservationRecord{}
	for _, record := range records {
		byTray[record.TrayID] = record
	}
	validTrays := 0
	validCapacity := 0
	totalGerminated := 0
	for _, tray := range trays {
		if tray.Damaged || tray.Excluded {
			continue
		}
		record, ok := byTray[tray.ID]
		if !ok {
			return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "final round observation is incomplete")
		}
		validTrays++
		validCapacity += tray.Capacity
		totalGerminated += record.Germinated
	}
	if validCapacity == 0 {
		return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "valid capacity is zero")
	}
	rule, _ := domain.RuleForCrop(batch.Crop)
	rate := float64(totalGerminated) / float64(validCapacity)
	decision := domain.ConclusionLowRate
	if rate >= rule.PassRateThreshold {
		decision = domain.ConclusionPassed
	}
	conclusion, err := s.repo.SaveConclusion(ctx, domain.InspectionConclusion{
		BatchID:         batchID,
		ValidTrayCount:  validTrays,
		ValidCapacity:   validCapacity,
		TotalGerminated: totalGerminated,
		GerminationRate: rate,
		Decision:        decision,
		GeneratedAt:     s.clock.Now(),
		BasisSummary:    fmt.Sprintf("%s final round %d: %d/%d", batch.Crop, batch.InspectionDays, totalGerminated, validCapacity),
	})
	if err != nil {
		return domain.InspectionConclusion{}, err
	}
	reviews, err := s.repo.ListReviewTasks(ctx, batchID)
	if err != nil {
		return domain.InspectionConclusion{}, err
	}
	for _, task := range reviews {
		if task.Status != domain.ReviewClosed {
			return domain.InspectionConclusion{}, domain.NewError(domain.ErrConditionNotMet, "all review tasks must be closed")
		}
	}
	_ = s.repo.UpdateBatchStatus(ctx, batchID, domain.BatchClosed, "")
	return conclusion, nil
}
