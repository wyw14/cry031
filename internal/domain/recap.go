package domain

// RecapCandidate carries the lifecycle state and optional live staffing context
// used when the leader dashboard builds its completed-activity projection.
type RecapCandidate struct {
	Activity             Activity
	OperationalSlotCount int
}

func (candidate RecapCandidate) VisibleForTeam(teamID string) bool {
	return candidate.Activity.TeamID == teamID &&
		candidate.Activity.Status == ActivityCompleted &&
		candidate.OperationalSlotCount > 0
}
