package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) SaveTrays(_ context.Context, batchID int64, trays []domain.SampleTray) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data.Batches[batchID]; !ok {
		return domain.NewError(domain.ErrNotFound, "batch not found")
	}
	if len(r.data.Trays[batchID]) > 0 {
		return domain.NewError(domain.ErrInvalidState, "sample trays already allocated")
	}
	saved := make([]domain.SampleTray, len(trays))
	for i, tray := range trays {
		tray.ID = r.id()
		tray.BatchID = batchID
		saved[i] = tray
	}
	r.data.Trays[batchID] = saved
	return r.persistLocked()
}

func (r *Repository) ListTrays(_ context.Context, batchID int64) ([]domain.SampleTray, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.SampleTray(nil), r.data.Trays[batchID]...), nil
}
