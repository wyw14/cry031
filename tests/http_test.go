package tests

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wyw/cry031-volunteer/internal/application"
	"github.com/wyw/cry031-volunteer/internal/domain"
	"github.com/wyw/cry031-volunteer/internal/repository"
	"github.com/wyw/cry031-volunteer/internal/service"
	httptransport "github.com/wyw/cry031-volunteer/internal/transport/http"
	"go.uber.org/zap"
)

func testRouter(t *testing.T) http.Handler {
	now := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	store := repository.NewMemoryStore(repository.DemoState(now))
	engine := application.NewEngine(store, service.FixedClock{Time: now}, &service.LocalNotifier{})
	attachments := service.LocalFileStore{Root: t.TempDir(), MaxBytes: 5 << 20}
	return httptransport.NewRouter(engine, attachments, zap.NewNop(), 5*time.Second, func() bool { return true })
}

func TestHealthAndDiscoveryEndpoints(t *testing.T) {
	router := testRouter(t)
	for _, path := range []string{"/healthz", "/readyz", "/api/v1/catalog", "/api/v1/discovery/teams?page=1&page_size=10"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, body=%s", path, res.Code, res.Body.String())
		}
		if path == "/api/v1/discovery/teams?page=1&page_size=10" && strings.Contains(res.Body.String(), "RIVER-2026") {
			t.Fatal("discovery endpoint leaked invite code")
		}
	}
}

func TestActivityCreationRequiresManager(t *testing.T) {
	router := testRouter(t)
	body := `{"team_id":"team-riverside","title":"周末服务","description":"test","start_at":"2026-08-20T09:00:00Z","end_at":"2026-08-20T10:00:00Z","location":"服务站"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/activities", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "u-volunteer")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("member create status = %d, body=%s", res.Code, res.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/activities", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "u-captain")
	req.Header.Set("X-User-Role", "captain")
	res = httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("captain create status = %d, body=%s", res.Code, res.Body.String())
	}
}

func TestValidationErrorIncludesRequestIDAndFields(t *testing.T) {
	router := testRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/activities", strings.NewReader(`{"team_id":""}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "request-test-1")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("validation status = %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), "request-test-1") || !strings.Contains(res.Body.String(), "TeamID") {
		t.Fatalf("validation response lacks request metadata: %s", res.Body.String())
	}
}

func TestUnknownSortReturnsStableClientError(t *testing.T) {
	router := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/discovery/teams?sort=unsafe", nil)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "invalid_filter") {
		t.Fatalf("unexpected sort response %d: %s", res.Code, res.Body.String())
	}
}

func TestRoleHeaderCannotEscalateProfileAccess(t *testing.T) {
	router := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/u-captain/records", nil)
	req.Header.Set("X-User-ID", "u-volunteer")
	req.Header.Set("X-User-Role", "admin")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("spoofed admin status = %d, body=%s", res.Code, res.Body.String())
	}
}

func TestAttachmentUploadReturnsOpaqueLocalToken(t *testing.T) {
	router := testRouter(t)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "现场记录.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("png-data"))
	_ = writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-User-ID", "u-volunteer")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || !strings.Contains(res.Body.String(), "attachment_token") {
		t.Fatalf("upload status = %d, body=%s", res.Code, res.Body.String())
	}
}

type pairedSnapshotStore struct {
	inner    *repository.MemoryStore
	mu       sync.Mutex
	arrivals int
	release  chan struct{}
}

func newPairedSnapshotStore(inner *repository.MemoryStore) *pairedSnapshotStore {
	return &pairedSnapshotStore{inner: inner, release: make(chan struct{})}
}

func (s *pairedSnapshotStore) Snapshot(ctx context.Context) (domain.State, error) {
	state, err := s.inner.Snapshot(ctx)
	if err != nil {
		return domain.State{}, err
	}
	s.mu.Lock()
	wait := s.arrivals < 2
	if wait {
		s.arrivals++
		if s.arrivals == 2 {
			close(s.release)
		}
	}
	s.mu.Unlock()
	if wait {
		select {
		case <-s.release:
		case <-ctx.Done():
			return domain.State{}, ctx.Err()
		}
	}
	return state, nil
}

func (s *pairedSnapshotStore) Commit(ctx context.Context, version uint64, state domain.State, events []domain.AuditEvent) error {
	return s.inner.Commit(ctx, version, state, events)
}

func TestClaimSchedulingRegression009(t *testing.T) {
	now := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	state := repository.DemoState(now)
	state.Activities["activity-overlap-a"] = domain.Activity{ID: "activity-overlap-a", TeamID: "team-riverside", Title: "上午助餐配送", Status: domain.ActivityPublished, StartAt: now.Add(72 * time.Hour), EndAt: now.Add(75 * time.Hour), Location: "滨河社区", CreatedBy: "u-captain", CreatedAt: now}
	state.Activities["activity-overlap-b"] = domain.Activity{ID: "activity-overlap-b", TeamID: "team-riverside", Title: "午间长者陪诊", Status: domain.ActivityPublished, StartAt: now.Add(74 * time.Hour), EndAt: now.Add(77 * time.Hour), Location: "社区医院", CreatedBy: "u-captain", CreatedAt: now}
	state.Slots["slot-overlap-a"] = domain.RoleSlot{ID: "slot-overlap-a", ActivityID: "activity-overlap-a", Name: "配送员", Capacity: 1, Status: domain.SlotOpen}
	state.Slots["slot-overlap-b"] = domain.RoleSlot{ID: "slot-overlap-b", ActivityID: "activity-overlap-b", Name: "陪诊员", Capacity: 1, Status: domain.SlotOpen}

	inner := repository.NewMemoryStore(state)
	store := newPairedSnapshotStore(inner)
	engine := application.NewEngine(store, service.FixedClock{Time: now}, &service.LocalNotifier{})
	actor := application.Actor{UserID: "u-volunteer", Role: domain.RoleMember}
	type claimOutcome struct {
		claim domain.Claim
		err   error
	}
	outcomes := make(chan claimOutcome, 2)
	var wg sync.WaitGroup
	for _, slotID := range []string{"slot-overlap-a", "slot-overlap-b"} {
		wg.Add(1)
		go func(slotID string) {
			defer wg.Done()
			claim, err := engine.ClaimSlot(context.Background(), actor, application.RequestMeta{RequestID: "overlap-claim-" + slotID}, slotID)
			outcomes <- claimOutcome{claim: claim, err: err}
		}(slotID)
	}
	wg.Wait()
	close(outcomes)

	succeeded := 0
	scheduleConflicts := 0
	for outcome := range outcomes {
		switch {
		case outcome.err == nil && outcome.claim.Status == domain.ClaimActive:
			succeeded++
		case errors.Is(outcome.err, domain.ErrScheduleConflict):
			scheduleConflicts++
		default:
			t.Fatalf("unexpected concurrent claim outcome: claim=%+v err=%v", outcome.claim, outcome.err)
		}
	}
	if succeeded != 1 || scheduleConflicts != 1 {
		t.Fatalf("overlapping claims succeeded=%d schedule_conflicts=%d", succeeded, scheduleConflicts)
	}

	persisted, err := inner.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	active := 0
	filled := 0
	claimedActivity := ""
	for _, claim := range persisted.Claims {
		if claim.UserID == actor.UserID && claim.Status == domain.ClaimActive {
			active++
			claimedActivity = claim.ActivityID
		}
	}
	for _, slotID := range []string{"slot-overlap-a", "slot-overlap-b"} {
		if persisted.Slots[slotID].Status == domain.SlotFilled {
			filled++
		}
	}
	if active != 1 || filled != 1 {
		t.Fatalf("persisted active claims=%d filled slots=%d", active, filled)
	}

	targetActivity, targetSlot := "activity-overlap-a", "slot-overlap-a"
	if claimedActivity == targetActivity {
		targetActivity, targetSlot = "activity-overlap-b", "slot-overlap-b"
	}
	tampered := persisted
	tampered.Claims["claim-overlap-bypass"] = domain.Claim{ID: "claim-overlap-bypass", SlotID: targetSlot, ActivityID: targetActivity, UserID: actor.UserID, Status: domain.ClaimActive, ClaimedAt: now}
	target := tampered.Slots[targetSlot]
	target.Status = domain.SlotFilled
	tampered.Slots[targetSlot] = target
	if err := inner.Commit(context.Background(), tampered.Version, tampered, nil); !errors.Is(err, domain.ErrScheduleConflict) {
		t.Fatalf("repository accepted overlapping active claim: %v", err)
	}
}
