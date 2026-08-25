package app_test

import (
	"testing"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
)

func TestPassedConclusion(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openAllRoundsWithEnvironment(t, svc, ctx, batch)
	for _, tray := range trays {
		if _, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: batch.InspectionDays, TrayID: tray.ID, Observer: "o", Germinated: 90}); err != nil {
			t.Fatal(err)
		}
	}
	conclusion, err := svc.GenerateConclusion(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if conclusion.Decision != domain.ConclusionPassed {
		t.Fatalf("expected passed conclusion, got %s", conclusion.Decision)
	}
}

func TestLowRateConclusion(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openAllRoundsWithEnvironment(t, svc, ctx, batch)
	for _, tray := range trays {
		if _, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: batch.InspectionDays, TrayID: tray.ID, Observer: "o", Germinated: 10}); err != nil {
			t.Fatal(err)
		}
	}
	conclusion, err := svc.GenerateConclusion(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if conclusion.Decision != domain.ConclusionLowRate {
		t.Fatalf("expected low-rate conclusion, got %s", conclusion.Decision)
	}
}

func TestTerminateBlocksWrites(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	if err := svc.TerminateBatch(ctx, batch.ID, "manual stop"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordEnvironment(ctx, batch.ID, 1, 25, 70, "env"); domain.CodeOf(err) != domain.ErrInvalidState {
		t.Fatalf("expected terminal write rejection, got %v", err)
	}
	if _, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "o", Germinated: 1}); domain.CodeOf(err) != domain.ErrInvalidState {
		t.Fatalf("expected terminal observation rejection, got %v", err)
	}
}
