package memory

import (
	"context"
	"sync"

	"seed-germination-inspection/internal/domain"
)

type Repository struct {
	mu           sync.Mutex
	nextID       int64
	batches      map[int64]domain.Batch
	trays        map[int64][]domain.SampleTray
	rounds       map[int64]map[int]domain.ObservationRound
	environments map[int64]map[int]domain.EnvironmentReading
	observations map[int64]map[int]map[int64]domain.ObservationRecord
	reviews      map[int64]domain.ReviewTask
	conclusions  map[int64]domain.InspectionConclusion
}

func NewRepository() *Repository {
	return &Repository{
		nextID:       1,
		batches:      map[int64]domain.Batch{},
		trays:        map[int64][]domain.SampleTray{},
		rounds:       map[int64]map[int]domain.ObservationRound{},
		environments: map[int64]map[int]domain.EnvironmentReading{},
		observations: map[int64]map[int]map[int64]domain.ObservationRecord{},
		reviews:      map[int64]domain.ReviewTask{},
		conclusions:  map[int64]domain.InspectionConclusion{},
	}
}

func (r *Repository) ListBatches(_ context.Context) ([]domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.Batch, 0, len(r.batches))
	for _, batch := range r.batches {
		out = append(out, batch)
	}
	return out, nil
}

func (r *Repository) id() int64 {
	id := r.nextID
	r.nextID++
	return id
}

func (r *Repository) CreateBatch(_ context.Context, batch domain.Batch) (domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	batch.ID = r.id()
	r.batches[batch.ID] = batch
	return batch, nil
}

func (r *Repository) GetBatch(_ context.Context, id int64) (domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	batch, ok := r.batches[id]
	if !ok {
		return domain.Batch{}, domain.NewError(domain.ErrNotFound, "batch not found")
	}
	return batch, nil
}

func (r *Repository) UpdateBatchStatus(_ context.Context, id int64, status domain.BatchStatus, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	batch, ok := r.batches[id]
	if !ok {
		return domain.NewError(domain.ErrNotFound, "batch not found")
	}
	batch.Status = status
	batch.TerminateReason = reason
	r.batches[id] = batch
	return nil
}

func (r *Repository) SaveTrays(_ context.Context, batchID int64, trays []domain.SampleTray) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	saved := make([]domain.SampleTray, len(trays))
	for i, tray := range trays {
		tray.ID = r.id()
		tray.BatchID = batchID
		saved[i] = tray
	}
	r.trays[batchID] = saved
	return nil
}

func (r *Repository) ListTrays(_ context.Context, batchID int64) ([]domain.SampleTray, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.SampleTray(nil), r.trays[batchID]...), nil
}

func (r *Repository) OpenRound(_ context.Context, round domain.ObservationRound) (domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rounds[round.BatchID] == nil {
		r.rounds[round.BatchID] = map[int]domain.ObservationRound{}
	}
	if existing, ok := r.rounds[round.BatchID][round.RoundNo]; ok {
		return existing, nil
	}
	round.ID = r.id()
	round.Opened = true
	r.rounds[round.BatchID][round.RoundNo] = round
	return round, nil
}

func (r *Repository) GetRound(_ context.Context, batchID int64, roundNo int) (domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	round, ok := r.rounds[batchID][roundNo]
	if !ok {
		return domain.ObservationRound{}, domain.NewError(domain.ErrNotFound, "observation round not found")
	}
	return round, nil
}

func (r *Repository) ListRounds(_ context.Context, batchID int64) ([]domain.ObservationRound, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rounds := r.rounds[batchID]
	out := make([]domain.ObservationRound, 0, len(rounds))
	for _, round := range rounds {
		out = append(out, round)
	}
	return out, nil
}

func (r *Repository) SaveEnvironment(_ context.Context, reading domain.EnvironmentReading) (domain.EnvironmentReading, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.environments[reading.BatchID] == nil {
		r.environments[reading.BatchID] = map[int]domain.EnvironmentReading{}
	}
	reading.ID = r.id()
	r.environments[reading.BatchID][reading.RoundNo] = reading
	return reading, nil
}

func (r *Repository) GetEnvironment(_ context.Context, batchID int64, roundNo int) (domain.EnvironmentReading, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reading, ok := r.environments[batchID][roundNo]
	if !ok {
		return domain.EnvironmentReading{}, domain.NewError(domain.ErrEnvironmentMissing, "environment reading not found")
	}
	return reading, nil
}

func (r *Repository) SaveObservation(_ context.Context, record domain.ObservationRecord) (domain.ObservationRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.observations[record.BatchID] == nil {
		r.observations[record.BatchID] = map[int]map[int64]domain.ObservationRecord{}
	}
	if r.observations[record.BatchID][record.RoundNo] == nil {
		r.observations[record.BatchID][record.RoundNo] = map[int64]domain.ObservationRecord{}
	}
	existing, ok := r.observations[record.BatchID][record.RoundNo][record.TrayID]
	if ok {
		if sameObservation(existing, record) && existing.IdempotencyKey != "" && existing.IdempotencyKey == record.IdempotencyKey {
			return existing, nil
		}
		return domain.ObservationRecord{}, domain.NewError(domain.ErrDuplicateSubmit, "tray already has a confirmed observation in this round")
	}
	record.ID = r.id()
	r.observations[record.BatchID][record.RoundNo][record.TrayID] = record
	return record, nil
}

func sameObservation(a, b domain.ObservationRecord) bool {
	return a.Germinated == b.Germinated &&
		a.Molded == b.Molded &&
		a.Damaged == b.Damaged &&
		a.Abnormal == b.Abnormal &&
		a.IdempotencyKey == b.IdempotencyKey
}

func (r *Repository) ListObservations(_ context.Context, batchID int64, roundNo int) ([]domain.ObservationRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	round := r.observations[batchID][roundNo]
	out := make([]domain.ObservationRecord, 0, len(round))
	for _, record := range round {
		out = append(out, record)
	}
	return out, nil
}

func (r *Repository) CreateReviewTask(_ context.Context, task domain.ReviewTask) (domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	task.ID = r.id()
	r.reviews[task.ID] = task
	for batchID, trays := range r.trays {
		for i := range trays {
			if trays[i].ID == task.TrayID {
				trays[i].Status = domain.TrayReview
				trays[i].CurrentReviewTaskID = task.ID
				r.trays[batchID] = trays
			}
		}
	}
	return task, nil
}

func (r *Repository) GetReviewTask(_ context.Context, id int64) (domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	task, ok := r.reviews[id]
	if !ok {
		return domain.ReviewTask{}, domain.NewError(domain.ErrNotFound, "review task not found")
	}
	return task, nil
}

func (r *Repository) ListReviewTasks(_ context.Context, batchID int64) ([]domain.ReviewTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.ReviewTask
	for _, task := range r.reviews {
		if task.BatchID == batchID {
			out = append(out, task)
		}
	}
	return out, nil
}

func (r *Repository) UpdateReviewTask(_ context.Context, task domain.ReviewTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.reviews[task.ID]; !ok {
		return domain.NewError(domain.ErrNotFound, "review task not found")
	}
	r.reviews[task.ID] = task
	if task.Status == domain.ReviewClosed {
		r.applyReviewDecision(task)
	}
	return nil
}

func (r *Repository) applyReviewDecision(task domain.ReviewTask) {
	for batchID, trays := range r.trays {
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
			r.trays[batchID] = trays
		}
	}
}

func (r *Repository) SaveConclusion(_ context.Context, conclusion domain.InspectionConclusion) (domain.InspectionConclusion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conclusion.ID = r.id()
	r.conclusions[conclusion.BatchID] = conclusion
	return conclusion, nil
}

func (r *Repository) GetConclusion(_ context.Context, batchID int64) (domain.InspectionConclusion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conclusion, ok := r.conclusions[batchID]
	if !ok {
		return domain.InspectionConclusion{}, domain.NewError(domain.ErrNotFound, "conclusion not found")
	}
	return conclusion, nil
}
