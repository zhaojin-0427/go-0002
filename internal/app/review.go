package app

import (
	"context"
	"time"

	"seed-germination-inspection/internal/domain"
)

func (s *Service) LockReviewTask(ctx context.Context, taskID int64, reviewer string, ttl time.Duration) (domain.ReviewTask, error) {
	task, err := s.repo.GetReviewTask(ctx, taskID)
	if err != nil {
		return domain.ReviewTask{}, err
	}
	now := s.clock.Now()
	if task.Status == domain.ReviewLocked && task.LockExpiresAt.After(now) && task.LockedBy != reviewer {
		return domain.ReviewTask{}, domain.NewError(domain.ErrReviewLockConflict, "review task is locked by another reviewer")
	}
	task.Status = domain.ReviewLocked
	task.LockedBy = reviewer
	task.LockedAt = now
	task.LockExpiresAt = now.Add(ttl)
	return task, s.repo.UpdateReviewTask(ctx, task)
}

func (s *Service) CompleteReviewTask(ctx context.Context, taskID int64, reviewer string, decision domain.ReviewDecision, note string) (domain.ReviewTask, error) {
	task, err := s.repo.GetReviewTask(ctx, taskID)
	if err != nil {
		return domain.ReviewTask{}, err
	}
	if task.Status != domain.ReviewLocked || task.LockedBy != reviewer || task.LockExpiresAt.Before(s.clock.Now()) {
		return domain.ReviewTask{}, domain.NewError(domain.ErrReviewLockConflict, "review lock is not held by reviewer")
	}
	task.Status = domain.ReviewClosed
	task.Decision = decision
	task.Note = note
	return task, s.repo.UpdateReviewTask(ctx, task)
}
