package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) CreateReviewTask(_ context.Context, task domain.ReviewTask) (domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	task.ID = r.id()
	r.data.Reviews[task.ID] = task
	for batchID, trays := range r.data.Trays {
		for i := range trays {
			if trays[i].ID == task.TrayID {
				trays[i].Status = domain.TrayReview
				trays[i].CurrentReviewTaskID = task.ID
				r.data.Trays[batchID] = trays
			}
		}
	}
	return task, r.persistLocked()
}

func (r *Repository) GetReviewTask(_ context.Context, id int64) (domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	task, ok := r.data.Reviews[id]
	if !ok {
		return domain.ReviewTask{}, domain.NewError(domain.ErrNotFound, "review task not found")
	}
	return task, nil
}

func (r *Repository) ListReviewTasks(_ context.Context, batchID int64) ([]domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.ReviewTask
	for _, task := range r.data.Reviews {
		if task.BatchID == batchID {
			out = append(out, task)
		}
	}
	return out, nil
}

func (r *Repository) UpdateReviewTask(_ context.Context, task domain.ReviewTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data.Reviews[task.ID]; !ok {
		return domain.NewError(domain.ErrNotFound, "review task not found")
	}
	r.data.Reviews[task.ID] = task
	if task.Status == domain.ReviewClosed {
		r.applyReviewDecision(task)
	}
	return r.persistLocked()
}

func (r *Repository) applyReviewDecision(task domain.ReviewTask) {
	for batchID, trays := range r.data.Trays {
		for i := range trays {
			if trays[i].ID != task.TrayID {
				continue
			}
			trays[i].CurrentReviewTaskID = 0
			switch task.Decision {
			case domain.ReviewDamage:
				trays[i].Status = domain.TrayDamaged
				trays[i].Damaged = true
			case domain.ReviewExclude:
				trays[i].Status = domain.TrayExcluded
				trays[i].Excluded = true
			default:
				trays[i].Status = domain.TrayActive
			}
			r.data.Trays[batchID] = trays
		}
	}
}
