package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestHealthEndpoints(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 15, 12, 0, 0, 123, time.FixedZone("test", 3*60*60))
	handler := NewHandler(func() time.Time { return now }, nil)
	for _, path := range []string{"/api/v1/health/live", "/api/v1/health/ready"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("X-Request-ID", "health-test-1")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", recorder.Code)
			}
			if recorder.Header().Get("X-Request-ID") != "health-test-1" {
				t.Fatalf("request ID = %q", recorder.Header().Get("X-Request-ID"))
			}
			wantTime := now.UTC().Format(time.RFC3339Nano)
			if recorder.Header().Get("X-Server-Time") != wantTime {
				t.Fatalf("server time = %q, want %q", recorder.Header().Get("X-Server-Time"), wantTime)
			}
			var body response
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Status != "OK" || body.ServerTime != wantTime {
				t.Fatalf("body = %+v", body)
			}
		})
	}
}

func TestHealthGeneratesRequestID(t *testing.T) {
	t.Parallel()

	handler := NewHandler(time.Now, nil)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health/live", nil)
	request.Header.Set("X-Request-ID", "invalid request id")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	requestID := recorder.Header().Get("X-Request-ID")
	if !regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`).MatchString(requestID) {
		t.Fatalf("generated request ID = %q", requestID)
	}
}

type failingChecker struct{}

func (failingChecker) PingContext(context.Context) error {
	return errors.New("sensitive database details")
}

func TestReadinessFailureUsesSafeError(t *testing.T) {
	t.Parallel()

	handler := NewHandler(time.Now, failingChecker{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil)
	request.Header.Set("X-Request-ID", "ready-test-1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
	var body struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "UNAVAILABLE" || body.Error.RequestID != "ready-test-1" {
		t.Fatalf("error body = %+v", body)
	}
	if strings.Contains(recorder.Body.String(), "sensitive database details") {
		t.Fatal("readiness exposed the dependency error")
	}
}
