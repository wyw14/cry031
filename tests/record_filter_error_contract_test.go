package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServiceRecordFilterErrorContract010(t *testing.T) {
	router := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/u-volunteer/records?sort=duration_asc", nil)
	req.Header.Set("X-User-ID", "u-volunteer")
	req.Header.Set("X-Request-ID", "record-filter-contract-010")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)
	body := res.Body.String()
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid record sort status=%d body=%s", res.Code, body)
	}
	for _, required := range []string{"invalid_filter", "record-filter-contract-010", "\"sort\""} {
		if !strings.Contains(body, required) {
			t.Fatalf("filter error missing %q: %s", required, body)
		}
	}
}
