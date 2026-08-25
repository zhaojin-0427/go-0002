package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) SaveObservation(_ context.Context, record domain.ObservationRecord) (domain.ObservationRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.data.Observations[record.BatchID] == nil {
		r.data.Observations[record.BatchID] = map[int]map[int64]domain.ObservationRecord{}
	}
	if r.data.Observations[record.BatchID][record.RoundNo] == nil {
		r.data.Observations[record.BatchID][record.RoundNo] = map[int64]domain.ObservationRecord{}
	}
	existing, ok := r.data.Observations[record.BatchID][record.RoundNo][record.TrayID]
	if ok {
		if sameObservation(existing, record) && existing.IdempotencyKey != "" && existing.IdempotencyKey == record.IdempotencyKey {
			return existing, nil
		}
		return domain.ObservationRecord{}, domain.NewError(domain.ErrDuplicateSubmit, "tray already has a confirmed observation in this round")
	}
	record.ID = r.id()
	r.data.Observations[record.BatchID][record.RoundNo][record.TrayID] = record
	return record, r.persistLocked()
}

func (r *Repository) ListObservations(_ context.Context, batchID int64, roundNo int) ([]domain.ObservationRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	round := r.data.Observations[batchID][roundNo]
	out := make([]domain.ObservationRecord, 0, len(round))
	for _, record := range round {
		out = append(out, record)
	}
	return out, nil
}

func sameObservation(a, b domain.ObservationRecord) bool {
	return a.Germinated == b.Germinated &&
		a.Molded == b.Molded &&
		a.Damaged == b.Damaged &&
		a.Abnormal == b.Abnormal &&
		a.IdempotencyKey == b.IdempotencyKey
}
