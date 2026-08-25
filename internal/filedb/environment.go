package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) SaveEnvironment(_ context.Context, reading domain.EnvironmentReading) (domain.EnvironmentReading, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.data.Environments[reading.BatchID] == nil {
		r.data.Environments[reading.BatchID] = map[int]domain.EnvironmentReading{}
	}
	if existing, ok := r.data.Environments[reading.BatchID][reading.RoundNo]; ok {
		reading.ID = existing.ID
	} else {
		reading.ID = r.id()
	}
	r.data.Environments[reading.BatchID][reading.RoundNo] = reading
	return reading, r.persistLocked()
}

func (r *Repository) GetEnvironment(_ context.Context, batchID int64, roundNo int) (domain.EnvironmentReading, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reading, ok := r.data.Environments[batchID][roundNo]
	if !ok {
		return domain.EnvironmentReading{}, domain.NewError(domain.ErrEnvironmentMissing, "environment reading not found")
	}
	return reading, nil
}
