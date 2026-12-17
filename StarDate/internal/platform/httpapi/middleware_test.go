package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHeadersAndSafeError(t *testing.T) {
	t.Parallel()

	handler := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if MetadataFor(r).RequestID != "request-1" {
			t.Errorf("request ID was not propagated")
		}
		if err := WriteError(w, r, http.StatusBadRequest, CodeValidationFailed); err != nil {
			t.Errorf("write error: %v", err)
		}
	}), Headers)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	request.Header.Set("X-Request-ID", "request-1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	if recorder.Header().Get("X-Request-ID") != "request-1" {
		t.Fatalf("request ID = %q", recorder.Header().Get("X-Request-ID"))
	}
	serverTime := recorder.Header().Get("X-Server-Time")
	if _, err := time.Parse(time.RFC3339Nano, serverTime); err != nil {
		t.Fatalf("server time = %q: %v", serverTime, err)
	}
	var body errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != CodeValidationFailed || body.Error.RequestID != "request-1" || body.Error.ServerTime == "" {
		t.Fatalf("error body = %+v", body)
	}
}

func TestBodyLimit(t *testing.T) {
	t.Parallel()

	handler := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if IsBodyTooLarge(err) {
			if writeErr := WriteError(w, r, http.StatusRequestEntityTooLarge, CodePayloadTooLarge); writeErr != nil {
				t.Errorf("write error: %v", writeErr)
			}
			return
		}
		if err != nil {
			if writeErr := WriteError(w, r, http.StatusBadRequest, CodeValidationFailed); writeErr != nil {
				t.Errorf("write error: %v", writeErr)
			}
		}
	}), Headers, BodyLimit(4))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/test", strings.NewReader("12345"))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", recorder.Code)
	}
	var body errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != CodePayloadTooLarge {
		t.Fatalf("error code = %q", body.Error.Code)
	}

	streamingRequest := httptest.NewRequest(http.MethodPost, "/api/v1/test", strings.NewReader("12345"))
	streamingRequest.ContentLength = -1
	streamingRecorder := httptest.NewRecorder()
	handler.ServeHTTP(streamingRecorder, streamingRequest)
	if streamingRecorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("streaming status = %d, want 413", streamingRecorder.Code)
	}
}

func TestLoggingOmitsSensitivePayload(t *testing.T) {
	t.Parallel()

	canaries := []string{"1990-07-15", "person@example.com", "secret-token", "private-message"}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/test", func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			t.Errorf("read body: %v", err)
		}
		if err := WriteError(w, r, http.StatusBadRequest, CodeValidationFailed); err != nil {
			t.Errorf("write error: %v", err)
		}
	})
	mux.HandleFunc("/", NotFound)
	handler := Chain(mux, Headers, Logging(logger), Recovery(logger), BodyLimit(1024))

	request := httptest.NewRequest(http.MethodPost, "/api/v1/test?dob=1990-07-15&email=person@example.com&message=private-message", strings.NewReader("private-message"))
	request.Header.Set("Authorization", "Bearer secret-token")
	request.Header.Set("X-Email", "person@example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	unknown := httptest.NewRequest(http.MethodGet, "/private-message", nil)
	unknown.Header.Set("X-Request-ID", "unknown-1")
	handler.ServeHTTP(httptest.NewRecorder(), unknown)

	output := logs.String()
	for _, canary := range canaries {
		if strings.Contains(output, canary) {
			t.Fatalf("logs contain sensitive canary %q: %s", canary, output)
		}
	}
	if !strings.Contains(output, `"route":"POST /api/v1/test"`) || !strings.Contains(output, `"request_id":"unknown-1"`) {
		t.Fatalf("logs miss safe request metadata: %s", output)
	}
}

func TestRecoveryUsesSafeErrorAndLog(t *testing.T) {
	t.Parallel()

	const canary = "private-message"
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(canary)
	}), Headers, Logging(logger), Recovery(logger))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	request.Header.Set("X-Request-ID", "panic-1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), canary) || strings.Contains(logs.String(), canary) {
		t.Fatal("panic details leaked into response or logs")
	}
	if !strings.Contains(logs.String(), `"msg":"http request panic"`) || !strings.Contains(logs.String(), `"status":500`) {
		t.Fatalf("safe panic log is missing: %s", logs.String())
	}
}

func TestWriteResponseFallback(t *testing.T) {
	t.Parallel()

	metadata := Metadata{RequestID: "marshal-1", ServerTime: time.Now().UTC()}
	recorder := httptest.NewRecorder()
	if err := WriteResponse(recorder, http.StatusOK, metadata, make(chan int)); err == nil {
		t.Fatal("WriteResponse accepted an unsupported payload")
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	var body errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != CodeInternal || body.Error.RequestID != "marshal-1" {
		t.Fatalf("error body = %+v", body)
	}
}
