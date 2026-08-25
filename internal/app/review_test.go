package app_test

import (
	"testing"
	"time"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
)

func TestDuplicateTrayObservationConflicts(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openRoundWithEnvironment(t, svc, ctx, batch.ID, 1)
	_, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "a", Germinated: 10})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "b", Germinated: 11})
	if domain.CodeOf(err) != domain.ErrDuplicateSubmit {
		t.Fatalf("expected duplicate submit, got %v", err)
	}
}

func TestReviewLockConflict(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openRoundWithEnvironment(t, svc, ctx, batch.ID, 1)
	_, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "a", Germinated: 10, Molded: 1})
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := svc.ListReviewTasks(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.LockReviewTask(ctx, tasks[0].ID, "reviewer-a", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.LockReviewTask(ctx, task.ID, "reviewer-b", time.Hour)
	if domain.CodeOf(err) != domain.ErrReviewLockConflict {
		t.Fatalf("expected review lock conflict, got %v", err)
	}
}

func TestReviewDamageExcludesTrayFromConclusionCapacity(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openAllRoundsWithEnvironment(t, svc, ctx, batch)
	_, _ = svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "a", Germinated: 10, Molded: 1})
	tasks, _ := svc.ListReviewTasks(ctx, batch.ID)
	task, _ := svc.LockReviewTask(ctx, tasks[0].ID, "reviewer-a", time.Hour)
	if _, err := svc.CompleteReviewTask(ctx, task.ID, "reviewer-a", domain.ReviewDamage, "damaged"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: batch.InspectionDays, TrayID: trays[1].ID, Observer: "b", Germinated: 90}); err != nil {
		t.Fatal(err)
	}
	conclusion, err := svc.GenerateConclusion(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if conclusion.ValidCapacity != 100 {
		t.Fatalf("expected damaged tray capacity excluded, got %d", conclusion.ValidCapacity)
	}
}
