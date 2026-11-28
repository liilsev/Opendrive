package opendrive

import (
	"errors"
	"testing"
)

func TestSelectUploadDestination(t *testing.T) {
	candidates := []StorageCandidate{
		{ID: "small", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 100},
		{ID: "large", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 1000},
		{ID: "disabled", Enabled: false, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 9000},
		{ID: "unknown", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: false},
	}
	got, err := SelectUploadDestination(candidates, RouteRequest{SizeBytes: 50})
	if err != nil {
		t.Fatal(err)
	}
	if got.StorageID != "large" {
		t.Fatalf("got %q, want large", got.StorageID)
	}
}

func TestPreferredDestinationWins(t *testing.T) {
	candidates := []StorageCandidate{
		{ID: "a", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 100},
		{ID: "b", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 1000},
	}
	got, err := SelectUploadDestination(candidates, RouteRequest{SizeBytes: 50, PreferredID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if got.StorageID != "a" {
		t.Fatalf("got %q, want a", got.StorageID)
	}
}

func TestRejectsIneligiblePreferredDestination(t *testing.T) {
	_, err := SelectUploadDestination([]StorageCandidate{
		{ID: "a", Enabled: true, Healthy: false, CanUpload: true, CapacityKnown: true, FreeBytes: 100},
	}, RouteRequest{SizeBytes: 1, PreferredID: "a"})
	if !errors.Is(err, ErrPreferredStorage) {
		t.Fatalf("got %v, want ErrPreferredStorage", err)
	}
}

func TestUnknownCapacityRequiresOptIn(t *testing.T) {
	candidates := []StorageCandidate{{ID: "a", Enabled: true, Healthy: true, CanUpload: true}}
	_, err := SelectUploadDestination(candidates, RouteRequest{SizeBytes: 1})
	if !errors.Is(err, ErrNoEligibleStorage) {
		t.Fatalf("got %v, want ErrNoEligibleStorage", err)
	}
	got, err := SelectUploadDestination(candidates, RouteRequest{SizeBytes: 1, AllowUnknownCap: true})
	if err != nil || got.StorageID != "a" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestRejectsInsufficientCapacityAndNegativeSize(t *testing.T) {
	candidates := []StorageCandidate{{ID: "a", Enabled: true, Healthy: true, CanUpload: true, CapacityKnown: true, FreeBytes: 5}}
	_, err := SelectUploadDestination(candidates, RouteRequest{SizeBytes: 6})
	if !errors.Is(err, ErrNoEligibleStorage) {
		t.Fatalf("got %v, want ErrNoEligibleStorage", err)
	}
	_, err = SelectUploadDestination(candidates, RouteRequest{SizeBytes: -1})
	if !errors.Is(err, ErrInvalidSize) {
		t.Fatalf("got %v, want ErrInvalidSize", err)
	}
}
