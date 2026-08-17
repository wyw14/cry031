package tests

import (
	"context"
	"testing"
	"time"

	"github.com/wyw/cry031-volunteer/internal/application"
	"github.com/wyw/cry031-volunteer/internal/domain"
	"github.com/wyw/cry031-volunteer/internal/repository"
	"github.com/wyw/cry031-volunteer/internal/service"
)

func TestCompletedActivityWithoutSlotsRemainsInDashboard011(t *testing.T) {
	now := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	state := repository.DemoState(now)
	const completedActivityID = "activity-cleanup"
	for slotID, slot := range state.Slots {
		if slot.ActivityID == completedActivityID {
			delete(state.Slots, slotID)
		}
	}

	store := repository.NewMemoryStore(state)
	engine := application.NewEngine(store, service.FixedClock{Time: now}, &service.LocalNotifier{})
	dashboard, err := engine.LeaderDashboard(context.Background(), application.Actor{
		UserID: "u-captain",
		Role:   domain.RoleCaptain,
	}, "team-riverside")
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range dashboard.CompletedRecaps {
		if activity.ID == completedActivityID {
			return
		}
	}
	t.Fatalf("completed activity %q disappeared after its operational slots were archived", completedActivityID)
}
