package filedb

import "seed-germination-inspection/internal/domain"

type state struct {
	NextID       int64
	Batches      map[int64]domain.Batch
	Trays        map[int64][]domain.SampleTray
	Rounds       map[int64]map[int]domain.ObservationRound
	Environments map[int64]map[int]domain.EnvironmentReading
	Observations map[int64]map[int]map[int64]domain.ObservationRecord
	Reviews      map[int64]domain.ReviewTask
	Conclusions  map[int64]domain.InspectionConclusion
}

func newState() state {
	return state{
		NextID:       1,
		Batches:      map[int64]domain.Batch{},
		Trays:        map[int64][]domain.SampleTray{},
		Rounds:       map[int64]map[int]domain.ObservationRound{},
		Environments: map[int64]map[int]domain.EnvironmentReading{},
		Observations: map[int64]map[int]map[int64]domain.ObservationRecord{},
		Reviews:      map[int64]domain.ReviewTask{},
		Conclusions:  map[int64]domain.InspectionConclusion{},
	}
}
