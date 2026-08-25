package app_test

import (
	"context"
	"testing"
	"time"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
	"seed-germination-inspection/internal/memory"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func newService() (*app.Service, context.Context) {
	return app.NewService(memory.NewRepository(), fixedClock{now: time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)}), context.Background()
}

func createAllocatedBatch(t *testing.T, svc *app.Service, ctx context.Context) (domain.Batch, []domain.SampleTray) {
	t.Helper()
	batch, err := svc.CreateBatch(ctx, app.CreateBatchInput{Number: "B-001", Crop: domain.CropRice, SubmittedDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), TrayCount: 2, TrayCapacity: 100})
	if err != nil {
		t.Fatal(err)
	}
	trays, err := svc.AllocateTrays(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	return batch, trays
}

func openRound(t *testing.T, svc *app.Service, ctx context.Context, batchID int64, roundNo int) {
	t.Helper()
	if _, err := svc.OpenRound(ctx, batchID, roundNo); err != nil {
		t.Fatal(err)
	}
}

func openRoundWithEnvironment(t *testing.T, svc *app.Service, ctx context.Context, batchID int64, roundNo int) {
	t.Helper()
	openRound(t, svc, ctx, batchID, roundNo)
	if _, err := svc.RecordEnvironment(ctx, batchID, roundNo, 25, 70, "env"); err != nil {
		t.Fatal(err)
	}
}

func openAllRoundsWithEnvironment(t *testing.T, svc *app.Service, ctx context.Context, batch domain.Batch) {
	t.Helper()
	for roundNo := 1; roundNo <= batch.InspectionDays; roundNo++ {
		openRoundWithEnvironment(t, svc, ctx, batch.ID, roundNo)
	}
}

func TestAllocateTraysIsDeterministic(t *testing.T) {
	svc, ctx := newService()
	_, trays := createAllocatedBatch(t, svc, ctx)
	if got := trays[0].GreenhouseArea; got != "A1" {
		t.Fatalf("unexpected greenhouse area %q", got)
	}
	if trays[1].Number != 2 || trays[1].Slot != 2 {
		t.Fatalf("unexpected second tray allocation: %+v", trays[1])
	}
}

func TestEnvironmentOutOfRangeBlocksObservation(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openRound(t, svc, ctx, batch.ID, 1)
	if _, err := svc.RecordEnvironment(ctx, batch.ID, 1, 99, 70, "env"); err != nil {
		t.Fatal(err)
	}
	_, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "o1", Germinated: 10})
	if domain.CodeOf(err) != domain.ErrEnvironmentInvalid {
		t.Fatalf("expected environment invalid, got %v", err)
	}
}

func TestMissingEnvironmentBlocksObservation(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openRound(t, svc, ctx, batch.ID, 1)
	_, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "o1", Germinated: 10})
	if domain.CodeOf(err) != domain.ErrEnvironmentMissing {
		t.Fatalf("expected missing environment, got %v", err)
	}
}

func TestIdempotentObservationReturnsExistingRecord(t *testing.T) {
	svc, ctx := newService()
	batch, trays := createAllocatedBatch(t, svc, ctx)
	openRoundWithEnvironment(t, svc, ctx, batch.ID, 1)
	input := app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "o1", Germinated: 10, IdempotencyKey: "same"}
	first, err := svc.SubmitObservation(ctx, batch.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.SubmitObservation(ctx, batch.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same record ID, got %d and %d", first.ID, second.ID)
	}
}
