package app

import (
	"context"
	"fmt"
	"time"

	"seed-germination-inspection/internal/domain"
)

func (s *Service) BuildAuditReport(ctx context.Context, batchID int64) (domain.BatchAuditReport, error) {
	batch, err := s.repo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.BatchAuditReport{}, err
	}
	trays, err := s.repo.ListTrays(ctx, batchID)
	if err != nil {
		return domain.BatchAuditReport{}, err
	}
	reviews, err := s.repo.ListReviewTasks(ctx, batchID)
	if err != nil {
		return domain.BatchAuditReport{}, err
	}
	report := domain.BatchAuditReport{
		BatchID:     batch.ID,
		BatchNumber: batch.Number,
		Status:      batch.Status,
	}
	report.AddEvent(domain.AuditEvent{
		At:       batch.SubmittedDate,
		Stage:    "batch_filing",
		Code:     "batch_filed",
		Message:  fmt.Sprintf("batch %s filed for %s with %d trays of %d seeds", batch.Number, batch.Crop, batch.TrayCount, batch.TrayCapacity),
		Severity: domain.AuditInfo,
	})
	appendTrayAuditEvents(&report, trays)
	for roundNo := 1; roundNo <= batch.InspectionDays; roundNo++ {
		if err := s.appendRoundAuditEvents(ctx, &report, batch, roundNo, trays); err != nil {
			return domain.BatchAuditReport{}, err
		}
	}
	appendReviewAuditEvents(&report, reviews)
	if conclusion, err := s.repo.GetConclusion(ctx, batchID); err == nil {
		report.AddEvent(domain.AuditEvent{
			At:       conclusion.GeneratedAt,
			Stage:    "conclusion",
			Code:     "conclusion_generated",
			Message:  fmt.Sprintf("decision %s with %.2f germination rate over %d valid seeds", conclusion.Decision, conclusion.GerminationRate, conclusion.ValidCapacity),
			Severity: domain.AuditInfo,
		})
	}
	if batch.Status == domain.BatchTerminated {
		report.AddEvent(domain.AuditEvent{
			Stage:    "termination",
			Code:     "batch_terminated",
			Message:  batch.TerminateReason,
			Severity: domain.AuditBlocked,
		})
	}
	return report, nil
}

func appendTrayAuditEvents(report *domain.BatchAuditReport, trays []domain.SampleTray) {
	if len(trays) == 0 {
		report.AddEvent(domain.AuditEvent{
			Stage:    "tray_allocation",
			Code:     "trays_not_allocated",
			Message:  "sample trays have not been allocated",
			Severity: domain.AuditBlocked,
		})
		return
	}
	report.AddEvent(domain.AuditEvent{
		Stage:    "tray_allocation",
		Code:     "trays_allocated",
		Message:  fmt.Sprintf("%d deterministic sample tray positions allocated", len(trays)),
		Severity: domain.AuditInfo,
	})
	for _, tray := range trays {
		switch {
		case tray.Damaged:
			report.AddEvent(domain.AuditEvent{
				Stage:    "tray_review",
				Code:     "tray_damaged",
				Message:  fmt.Sprintf("tray %d is damaged and excluded from valid capacity", tray.Number),
				Severity: domain.AuditWarning,
			})
		case tray.Excluded:
			report.AddEvent(domain.AuditEvent{
				Stage:    "tray_review",
				Code:     "tray_excluded",
				Message:  fmt.Sprintf("tray %d is excluded from final capacity", tray.Number),
				Severity: domain.AuditWarning,
			})
		case tray.Status == domain.TrayReview:
			report.AddEvent(domain.AuditEvent{
				Stage:    "review_queue",
				Code:     "tray_under_review",
				Message:  fmt.Sprintf("tray %d is locked from normal observation changes", tray.Number),
				Severity: domain.AuditBlocked,
			})
		}
	}
}

func (s *Service) appendRoundAuditEvents(ctx context.Context, report *domain.BatchAuditReport, batch domain.Batch, roundNo int, trays []domain.SampleTray) error {
	round, roundErr := s.repo.GetRound(ctx, batch.ID, roundNo)
	if roundErr != nil || !round.Opened {
		report.MissingRounds = append(report.MissingRounds, roundNo)
		report.AddEvent(domain.AuditEvent{
			Stage:    "round",
			Code:     "round_not_opened",
			Message:  fmt.Sprintf("round %d has not been opened", roundNo),
			Severity: domain.AuditBlocked,
		})
		return nil
	}
	report.AddEvent(domain.AuditEvent{
		At:       round.OpenedAt,
		Stage:    "round",
		Code:     "round_opened",
		Message:  fmt.Sprintf("round %d opened for observation", roundNo),
		Severity: domain.AuditInfo,
	})
	env, envErr := s.repo.GetEnvironment(ctx, batch.ID, roundNo)
	if envErr != nil {
		report.MissingRounds = append(report.MissingRounds, roundNo)
		report.AddEvent(domain.AuditEvent{
			Stage:    "environment",
			Code:     "environment_missing",
			Message:  fmt.Sprintf("round %d has no environment reading", roundNo),
			Severity: domain.AuditBlocked,
		})
	} else if !env.Valid {
		report.AbnormalRounds = append(report.AbnormalRounds, roundNo)
		report.AddEvent(domain.AuditEvent{
			At:       env.RecordedAt,
			Stage:    "environment",
			Code:     "environment_abnormal",
			Message:  fmt.Sprintf("round %d abnormal environment: %s", roundNo, env.AbnormalReason),
			Severity: domain.AuditBlocked,
		})
	} else {
		report.AddEvent(domain.AuditEvent{
			At:       env.RecordedAt,
			Stage:    "environment",
			Code:     "environment_valid",
			Message:  fmt.Sprintf("round %d environment accepted at %.1f C and %.1f%% humidity", roundNo, env.Temperature, env.Humidity),
			Severity: domain.AuditInfo,
		})
	}
	records, err := s.repo.ListObservations(ctx, batch.ID, roundNo)
	if err != nil {
		return err
	}
	report.ObservationRecords += len(records)
	coverage := effectiveObservationCoverage(records, trays)
	if coverage < activeTrayCount(trays) {
		report.AddEvent(domain.AuditEvent{
			Stage:    "observation",
			Code:     "observation_incomplete",
			Message:  fmt.Sprintf("round %d has %d of %d active trays observed", roundNo, coverage, activeTrayCount(trays)),
			Severity: domain.AuditBlocked,
		})
		return nil
	}
	report.AddEvent(domain.AuditEvent{
		At:       latestObservationTime(records),
		Stage:    "observation",
		Code:     "observation_complete",
		Message:  fmt.Sprintf("round %d has confirmed observations for all active trays", roundNo),
		Severity: domain.AuditInfo,
	})
	return nil
}

func appendReviewAuditEvents(report *domain.BatchAuditReport, reviews []domain.ReviewTask) {
	for _, task := range reviews {
		switch task.Status {
		case domain.ReviewOpen:
			report.OpenReviewTasks++
			report.AddEvent(domain.AuditEvent{
				Stage:    "review_queue",
				Code:     "review_open",
				Message:  fmt.Sprintf("review task %d remains open: %s", task.ID, task.Reason),
				Severity: domain.AuditBlocked,
			})
		case domain.ReviewLocked:
			report.LockedReviewTasks++
			report.AddEvent(domain.AuditEvent{
				At:       task.LockedAt,
				Stage:    "review_queue",
				Code:     "review_locked",
				Message:  fmt.Sprintf("review task %d locked by %s until %s", task.ID, task.LockedBy, task.LockExpiresAt.Format(time.RFC3339)),
				Severity: domain.AuditBlocked,
			})
		case domain.ReviewClosed:
			report.ClosedReviewTasks++
			report.AddEvent(domain.AuditEvent{
				Stage:    "review_queue",
				Code:     "review_closed",
				Message:  fmt.Sprintf("review task %d closed with decision %s", task.ID, task.Decision),
				Severity: domain.AuditInfo,
			})
		}
	}
}

func activeTrayCount(trays []domain.SampleTray) int {
	active := 0
	for _, tray := range trays {
		if !tray.Damaged && !tray.Excluded && tray.Status != domain.TrayReview {
			active++
		}
	}
	return active
}

func latestObservationTime(records []domain.ObservationRecord) time.Time {
	var latest time.Time
	for _, record := range records {
		if record.ConfirmedAt.After(latest) {
			latest = record.ConfirmedAt
		}
	}
	return latest
}
