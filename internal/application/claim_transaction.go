package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw/cry031-volunteer/internal/domain"
)

func (e *Engine) transactClaim(ctx context.Context, actor Actor, meta RequestMeta, slotID string, fn func(*domain.State, time.Time) error) error {
	before, err := e.store.Snapshot(ctx)
	if err != nil {
		return err
	}
	now := e.clock.Now().UTC()
	attempted, err := cloneClaimState(before)
	if err != nil {
		return err
	}
	if err := fn(&attempted, now); err != nil {
		return err
	}
	event := domain.AuditEvent{ID: newID("audit"), ActorID: actor.UserID, Action: "claim_slot", RequestID: meta.RequestID, CreatedAt: now}
	attempted.Audit = append(attempted.Audit, event)
	if err := e.store.Commit(ctx, before.Version, attempted, []domain.AuditEvent{event}); err == nil {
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
	if err := mergeDisjointClaimAttempt(before, attempted, &latest, slotID); err != nil {
		return err
	}
	latest.Audit = append(latest.Audit, event)
	return e.store.Commit(ctx, latest.Version, latest, []domain.AuditEvent{event})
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

func mergeDisjointClaimAttempt(before, attempted domain.State, latest *domain.State, slotID string) error {
	added := 0
	for claimID, claim := range attempted.Claims {
		if _, existed := before.Claims[claimID]; existed {
			continue
		}
		if claim.SlotID != slotID {
			return domain.ErrConflict
		}
		latest.Claims[claimID] = claim
		added++
	}
	if added != 1 {
		return domain.ErrConflict
	}
	latest.Slots[slotID] = attempted.Slots[slotID]
	for noticeID, notice := range attempted.Notices {
		if _, existed := before.Notices[noticeID]; !existed {
			latest.Notices[noticeID] = notice
		}
	}
	for key, claimID := range attempted.Idempotency {
		if before.Idempotency[key] != claimID {
			latest.Idempotency[key] = claimID
		}
	}
	return nil
}
