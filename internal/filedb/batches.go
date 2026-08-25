package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) GetBatch(_ context.Context, id int64) (domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	batch, ok := r.data.Batches[id]
	if !ok {
		return domain.Batch{}, domain.NewError(domain.ErrNotFound, "batch not found")
	}
	return batch, nil
}

func (r *Repository) ListBatches(_ context.Context) ([]domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.Batch, 0, len(r.data.Batches))
	for _, batch := range r.data.Batches {
		out = append(out, batch)
	}
	return out, nil
}

func (r *Repository) UpdateBatchStatus(_ context.Context, id int64, status domain.BatchStatus, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	batch, ok := r.data.Batches[id]
	if !ok {
		return domain.NewError(domain.ErrNotFound, "batch not found")
	}
	batch.Status = status
	batch.TerminateReason = reason
	r.data.Batches[id] = batch
	return r.persistLocked()
}
