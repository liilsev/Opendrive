// Package opendrive contains product-level policies that are independent of
// individual storage drivers. The package intentionally has no driver or DB
// dependency so its decisions can be tested without provider credentials.
package opendrive

import (
	"errors"
	"sort"
	"strings"
)

// StorageCandidate describes the verified facts needed to select an upload
// destination. FreeBytes must be a fresh, non-negative observation when known.
// Unknown capacity is not treated as unlimited capacity.
type StorageCandidate struct {
	ID             string
	Provider       string
	MountPath      string
	Enabled        bool
	Healthy        bool
	CanUpload      bool
	FreeBytes      int64
	CapacityKnown  bool
	UserPriority   int
	SupportsDirect bool
}

// RouteRequest describes a single upload placement decision.
type RouteRequest struct {
	SizeBytes       int64
	PreferredID     string
	AllowUnknownCap bool
}

// RouteDecision records the selected destination and why it was eligible.
type RouteDecision struct {
	StorageID string
	Reason    string
}

var (
	ErrInvalidSize       = errors.New("upload size must not be negative")
	ErrNoEligibleStorage = errors.New("no eligible storage destination")
	ErrPreferredStorage  = errors.New("preferred storage is not eligible")
)

// SelectUploadDestination chooses one connected storage without moving or
// copying existing data. A valid explicit preference wins. Otherwise, the
// candidate with the greatest remaining capacity is selected; ties use
// user priority, then stable ID ordering. Unknown capacity is excluded unless
// the caller explicitly opts in.
func SelectUploadDestination(candidates []StorageCandidate, req RouteRequest) (RouteDecision, error) {
	if req.SizeBytes < 0 {
		return RouteDecision{}, ErrInvalidSize
	}

	eligible := make([]StorageCandidate, 0, len(candidates))
	for _, c := range candidates {
		if !c.Enabled || !c.Healthy || !c.CanUpload || strings.TrimSpace(c.ID) == "" {
			continue
		}
		if c.CapacityKnown {
			if c.FreeBytes < req.SizeBytes || c.FreeBytes < 0 {
				continue
			}
		} else if !req.AllowUnknownCap {
			continue
		}
		eligible = append(eligible, c)
	}

	if req.PreferredID != "" {
		for _, c := range eligible {
			if c.ID == req.PreferredID {
				return RouteDecision{StorageID: c.ID, Reason: "eligible user-selected destination"}, nil
			}
		}
		return RouteDecision{}, ErrPreferredStorage
	}
	if len(eligible) == 0 {
		return RouteDecision{}, ErrNoEligibleStorage
	}

	sort.Slice(eligible, func(i, j int) bool {
		a, b := eligible[i], eligible[j]
		if a.CapacityKnown != b.CapacityKnown {
			return a.CapacityKnown
		}
		if a.FreeBytes != b.FreeBytes {
			return a.FreeBytes > b.FreeBytes
		}
		if a.UserPriority != b.UserPriority {
			return a.UserPriority < b.UserPriority
		}
		return a.ID < b.ID
	})
	return RouteDecision{StorageID: eligible[0].ID, Reason: "largest verified free capacity"}, nil
}
