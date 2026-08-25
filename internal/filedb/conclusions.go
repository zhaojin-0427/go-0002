package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) SaveConclusion(_ context.Context, conclusion domain.InspectionConclusion) (domain.InspectionConclusion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.data.Conclusions[conclusion.BatchID]; ok {
		conclusion.ID = existing.ID
	} else {
		conclusion.ID = r.id()
	}
	r.data.Conclusions[conclusion.BatchID] = conclusion
	return conclusion, r.persistLocked()
}

func (r *Repository) GetConclusion(_ context.Context, batchID int64) (domain.InspectionConclusion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conclusion, ok := r.data.Conclusions[batchID]
	if !ok {
		return domain.InspectionConclusion{}, domain.NewError(domain.ErrNotFound, "conclusion not found")
	}
	return conclusion, nil
}
