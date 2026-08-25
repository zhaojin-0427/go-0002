package domain_test

import (
	"testing"

	"seed-germination-inspection/internal/domain"
)

func TestCropRulesExposeFixedPublicCrops(t *testing.T) {
	for _, crop := range []domain.CropKind{domain.CropRice, domain.CropWheat, domain.CropCorn} {
		if rule, ok := domain.RuleForCrop(crop); !ok || rule.InspectionDays <= 0 || rule.PassRateThreshold <= 0 {
			t.Fatalf("missing usable crop rule for %s", crop)
		}
	}
}

func TestBatchStateMachineRejectsTerminalWrites(t *testing.T) {
	if domain.CanTransition(domain.BatchTerminated, domain.BatchObserving) {
		t.Fatal("terminated batch must not transition back to writable state")
	}
	if !domain.CanTransition(domain.BatchFiled, domain.BatchAllocated) {
		t.Fatal("filed batch should be allocatable")
	}
}

func TestObservationValidationRejectsCapacityOverflow(t *testing.T) {
	tray := domain.SampleTray{Capacity: 10, Status: domain.TrayActive}
	if err := domain.ValidateObservation(tray, 8, 2, 1); domain.CodeOf(err) != domain.ErrInvalidObservation {
		t.Fatalf("expected invalid observation, got %v", err)
	}
}
