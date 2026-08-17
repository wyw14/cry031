package domain

import "sort"

type scheduledClaim struct {
	claim    Claim
	activity Activity
}

func ClaimOccupiesSchedule(status ClaimStatus) bool {
	return status == ClaimActive || status == ClaimCheckedIn
}

func ValidateClaimAvailability(state State, userID string, candidate Activity) error {
	for _, claim := range state.Claims {
		if claim.UserID != userID || !ClaimOccupiesSchedule(claim.Status) {
			continue
		}
		existing, ok := state.Activities[claim.ActivityID]
		if !ok {
			continue
		}
		if candidate.WindowOverlaps(existing) {
			return ErrScheduleConflict
		}
	}
	return nil
}

func ValidateClaimSchedule(state State) error {
	byVolunteer := make(map[string][]scheduledClaim)
	for _, claim := range state.Claims {
		if !ClaimOccupiesSchedule(claim.Status) {
			continue
		}
		activity, ok := state.Activities[claim.ActivityID]
		if !ok {
			continue
		}
		byVolunteer[claim.UserID] = append(byVolunteer[claim.UserID], scheduledClaim{claim: claim, activity: activity})
	}

	for _, schedule := range byVolunteer {
		sort.Slice(schedule, func(i, j int) bool {
			if schedule[i].activity.StartAt.Equal(schedule[j].activity.StartAt) {
				if schedule[i].activity.EndAt.Equal(schedule[j].activity.EndAt) {
					return schedule[i].claim.ID < schedule[j].claim.ID
				}
				return schedule[i].activity.EndAt.Before(schedule[j].activity.EndAt)
			}
			return schedule[i].activity.StartAt.Before(schedule[j].activity.StartAt)
		})
		for current := 0; current < len(schedule); current++ {
			for next := current + 1; next < len(schedule); next++ {
				if !schedule[next].activity.StartAt.Before(schedule[current].activity.EndAt) {
					break
				}
				if schedule[current].activity.WindowOverlaps(schedule[next].activity) {
					return ErrScheduleConflict
				}
			}
		}
	}
	return nil
}
