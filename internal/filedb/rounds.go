package filedb

import (
	"context"

	"seed-germination-inspection/internal/domain"
)

func (r *Repository) OpenRound(_ context.Context, round domain.ObservationRound) (domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.data.Rounds[round.BatchID] == nil {
		r.data.Rounds[round.BatchID] = map[int]domain.ObservationRound{}
	}
	if existing, ok := r.data.Rounds[round.BatchID][round.RoundNo]; ok {
		return existing, nil
	}
	round.ID = r.id()
	round.Opened = true
	r.data.Rounds[round.BatchID][round.RoundNo] = round
	return round, r.persistLocked()
}

func (r *Repository) GetRound(_ context.Context, batchID int64, roundNo int) (domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	round, ok := r.data.Rounds[batchID][roundNo]
	if !ok {
		return domain.ObservationRound{}, domain.NewError(domain.ErrNotFound, "observation round not found")
	}
	return round, nil
}

func (r *Repository) ListRounds(_ context.Context, batchID int64) ([]domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.ObservationRound, 0, len(r.data.Rounds[batchID]))
	for _, round := range r.data.Rounds[batchID] {
		out = append(out, round)
	}
	return out, nil
}
