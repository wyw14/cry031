package repository

import "github.com/wyw/cry031-volunteer/internal/domain"

// validateState protects aggregate invariants for every repository adapter,
// including future retry paths that do not call the current application use case.
func validateState(state domain.State) error {
	for _, activity := range state.Activities {
		if activity.Status != domain.ActivityCancelled && activity.CancelledAt == nil {
			continue
		}
		for _, slot := range state.Slots {
			if slot.ActivityID == activity.ID && slot.Status != domain.SlotCancelled {
				return domain.ErrInvalidState
			}
		}
		for _, claim := range state.Claims {
			if claim.ActivityID != activity.ID {
				continue
			}
			if claim.Status == domain.ClaimActive || claim.Status == domain.ClaimWaitlisted {
				return domain.ErrInvalidState
			}
		}
	}
	return nil
}
