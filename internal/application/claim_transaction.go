package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw/cry031-volunteer/internal/domain"
)

func (e *Engine) transactClaim(ctx context.Context, actor Actor, meta RequestMeta, slotID string, fn func(*domain.State, time.Time) error) error {
	for attempt := 0; attempt < 3; attempt++ {
		before, err := e.store.Snapshot(ctx)
		if err != nil {
			return err
		}
		now := e.clock.Now().UTC()
		candidate, err := cloneClaimState(before)
		if err != nil {
			return err
		}
		if err := fn(&candidate, now); err != nil {
			return err
		}
		event := domain.AuditEvent{ID: newID("audit"), ActorID: actor.UserID, Action: "claim_slot", RequestID: meta.RequestID, CreatedAt: now}
		candidate.Audit = append(candidate.Audit, event)
		if err := e.store.Commit(ctx, before.Version, candidate, []domain.AuditEvent{event}); err == nil {
			return nil
		} else if !errors.Is(err, domain.ErrConflict) {
			return err
		}

		latest, err := e.store.Snapshot(ctx)
		if err != nil {
			return err
		}
		if claimSlotChanged(before, latest, slotID) {
			return domain.ErrConflict
		}
	}
	return domain.ErrConflict
}

func cloneClaimState(state domain.State) (domain.State, error) {
	data, err := json.Marshal(state)
	if err != nil {
		return domain.State{}, err
	}
	var cloned domain.State
	if err := json.Unmarshal(data, &cloned); err != nil {
		return domain.State{}, err
	}
	return cloned, nil
}

func claimSlotChanged(before, current domain.State, slotID string) bool {
	beforeSlot, beforeOK := before.Slots[slotID]
	currentSlot, currentOK := current.Slots[slotID]
	if beforeOK != currentOK || beforeSlot != currentSlot {
		return true
	}
	for claimID, claim := range before.Claims {
		if claim.SlotID != slotID {
			continue
		}
		currentClaim, ok := current.Claims[claimID]
		if !ok || currentClaim != claim {
			return true
		}
	}
	for claimID, claim := range current.Claims {
		if claim.SlotID != slotID {
			continue
		}
		beforeClaim, ok := before.Claims[claimID]
		if !ok || beforeClaim != claim {
			return true
		}
	}
	return false
}
