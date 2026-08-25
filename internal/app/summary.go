package app

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (s *Service) BuildFlowSummary(ctx context.Context, batchID int64) (domain.FlowSummary, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.FlowSummary{}, err
	}
	trays, err := s.repo.ListTrays(ctx, batchID)
	if err != nil {
		return domain.FlowSummary{}, err
	}
	reviews, err := s.repo.ListReviewTasks(ctx, batchID)
	if err != nil {
		return domain.FlowSummary{}, err
	}
	summary := domain.FlowSummary{
		Batch:              batch,
		Trays:              summarizeTrays(trays),
		Reviews:            summarizeReviews(reviews),
		TerminalWriteBlock: domain.IsTerminalStatus(batch.Status),
	}
	readinessRounds := make([]domain.RoundReadinessInput, 0, batch.InspectionDays)
	for roundNo := 1; roundNo <= batch.InspectionDays; roundNo++ {
		roundSummary := domain.RoundSummary{RoundNo: roundNo}
		if round, err := s.repo.GetRound(ctx, batchID, roundNo); err == nil {
			roundSummary.Opened = round.Opened
		}
		if env, err := s.repo.GetEnvironment(ctx, batchID, roundNo); err == nil {
			roundSummary.EnvironmentRecorded = true
			roundSummary.EnvironmentValid = env.Valid
			roundSummary.EnvironmentIssue = env.AbnormalReason
		}
		records, err := s.repo.ListObservations(ctx, batchID, roundNo)
		if err != nil {
			return domain.FlowSummary{}, err
		}
		roundSummary.ObservationCount = len(records)
		roundSummary.EffectiveTrayCoverage = effectiveObservationCoverage(records, trays)
		roundSummary.Complete = roundSummary.Opened &&
			roundSummary.EnvironmentRecorded &&
			roundSummary.EnvironmentValid &&
			roundSummary.EffectiveTrayCoverage == summary.Trays.Active
		summary.Rounds = append(summary.Rounds, roundSummary)
		readinessRounds = append(readinessRounds, domain.RoundReadinessInput{
			RoundNo:             roundNo,
			Opened:              roundSummary.Opened,
			EnvironmentRecorded: roundSummary.EnvironmentRecorded,
			EnvironmentValid:    roundSummary.EnvironmentValid,
			ObservationCoverage: roundSummary.EffectiveTrayCoverage,
			RequiredCoverage:    summary.Trays.Active,
		})
	}
	if conclusion, err := s.repo.GetConclusion(ctx, batchID); err == nil {
		summary.Conclusion = &conclusion
	}
	readiness := domain.EvaluateConclusionReadiness(domain.ConclusionReadinessInput{
		Status:            batch.Status,
		Allocated:         batch.Status != domain.BatchFiled,
		ActiveTrays:       summary.Trays.Active,
		EffectiveCapacity: summary.Trays.Effective,
		OpenReviews:       summary.Reviews.Open,
		LockedReviews:     summary.Reviews.Locked,
		Rounds:            readinessRounds,
	})
	summary.ConclusionBlocked = readiness.Blockers
	summary.ConclusionReady = readiness.Ready
	return summary, nil
}

func summarizeTrays(trays []domain.SampleTray) domain.TraySummary {
	var summary domain.TraySummary
	for _, tray := range trays {
		summary.Total++
		summary.Capacity += tray.Capacity
		switch {
		case tray.Damaged:
			summary.Damaged++
		case tray.Excluded:
			summary.Excluded++
		case tray.Status == domain.TrayReview:
			summary.InReview++
		default:
			summary.Active++
			summary.Effective += tray.Capacity
		}
	}
	return summary
}

func summarizeReviews(tasks []domain.ReviewTask) domain.ReviewSummary {
	var summary domain.ReviewSummary
	for _, task := range tasks {
		switch task.Status {
		case domain.ReviewOpen:
			summary.Open++
		case domain.ReviewLocked:
			summary.Locked++
		case domain.ReviewClosed:
			summary.Closed++
		}
	}
	return summary
}

func effectiveObservationCoverage(records []domain.ObservationRecord, trays []domain.SampleTray) int {
	active := map[int64]bool{}
	for _, tray := range trays {
		if !tray.Damaged && !tray.Excluded && tray.Status != domain.TrayReview {
			active[tray.ID] = true
		}
	}
	seen := map[int64]bool{}
	for _, record := range records {
		if active[record.TrayID] {
			seen[record.TrayID] = true
		}
	}
	return len(seen)
}
