package filedb_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
	"seed-germination-inspection/internal/filedb"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func newPersistentService(t *testing.T, path string) (*filedb.Repository, *app.Service, context.Context) {
	t.Helper()
	repo, err := filedb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := app.NewService(repo, fixedClock{now: time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)})
	return repo, svc, context.Background()
}

func TestFileRepositoryRestartRestoresInspectionState(t *testing.T) {
	path := t.TempDir() + "/seed.json"
	repo, svc, ctx := newPersistentService(t, path)
	batch, err := svc.CreateBatch(ctx, app.CreateBatchInput{Number: "RESTORE-001", Crop: domain.CropRice, SubmittedDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), TrayCount: 2, TrayCapacity: 100})
	if err != nil {
		t.Fatal(err)
	}
	trays, err := svc.AllocateTrays(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OpenRound(ctx, batch.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordEnvironment(ctx, batch.ID, 1, 25, 70, "env"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "observer", Germinated: 80, Molded: 1}); err != nil {
		t.Fatal(err)
	}
	tasks, err := svc.ListReviewTasks(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one review task, got %d", len(tasks))
	}
	if _, err := svc.LockReviewTask(ctx, tasks[0].ID, "reviewer-a", time.Hour); err != nil {
		t.Fatal(err)
	}
	_ = repo.Close()

	reopened, restored, restoredCtx := newPersistentService(t, path)
	defer reopened.Close()
	restoredBatch, err := restored.GetBatch(restoredCtx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restoredBatch.Number != "RESTORE-001" {
		t.Fatalf("unexpected restored batch: %+v", restoredBatch)
	}
	restoredTasks, err := restored.ListReviewTasks(restoredCtx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(restoredTasks) != 1 || restoredTasks[0].Status != domain.ReviewLocked || restoredTasks[0].LockedBy != "reviewer-a" {
		t.Fatalf("review lock was not restored: %+v", restoredTasks)
	}
}

func TestFileRepositoryConcurrentSameTrayAllowsOneConfirmedRecord(t *testing.T) {
	path := t.TempDir() + "/seed.json"
	repo, svc, ctx := newPersistentService(t, path)
	defer repo.Close()
	batch, err := svc.CreateBatch(ctx, app.CreateBatchInput{Number: "RACE-001", Crop: domain.CropRice, SubmittedDate: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), TrayCount: 1, TrayCapacity: 100})
	if err != nil {
		t.Fatal(err)
	}
	trays, err := svc.AllocateTrays(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OpenRound(ctx, batch.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordEnvironment(ctx, batch.ID, 1, 25, 70, "env"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.SubmitObservation(ctx, batch.ID, app.ObservationInput{RoundNo: 1, TrayID: trays[0].ID, Observer: "observer", Germinated: 80 + i})
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	successes, duplicates := 0, 0
	for err := range errs {
		if err == nil {
			successes++
			continue
		}
		if domain.CodeOf(err) == domain.ErrDuplicateSubmit {
			duplicates++
		}
	}
	if successes != 1 || duplicates != 1 {
		t.Fatalf("expected one success and one duplicate, got %d successes and %d duplicates", successes, duplicates)
	}
}
