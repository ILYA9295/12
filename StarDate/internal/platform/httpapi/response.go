package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"
)

type ErrorCode string

const (
	CodeInternal         ErrorCode = "INTERNAL"
	CodeUnauthenticated  ErrorCode = "UNAUTHENTICATED"
	CodeForbidden        ErrorCode = "FORBIDDEN"
	CodeNotFound         ErrorCode = "NOT_FOUND"
	CodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	CodeConflict         ErrorCode = "CONFLICT"
	CodeRateLimited      ErrorCode = "RATE_LIMITED"
	CodeUnavailable      ErrorCode = "UNAVAILABLE"
	CodePayloadTooLarge  ErrorCode = "PAYLOAD_TOO_LARGE"
	CodeMethodNotAllowed ErrorCode = "METHOD_NOT_ALLOWED"
)

type Metadata struct {
	RequestID  string
	ServerTime time.Time
}

type errorResponse struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code       ErrorCode `json:"code"`
	RequestID  string    `json:"request_id"`
	ServerTime string    `json:"server_time"`
}

type metadataContextKey struct{}

var (
	requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	requestCounter   atomic.Uint64
)

func MetadataFor(r *http.Request) Metadata {
	if r == nil {
		return Metadata{RequestID: newRequestID(time.Now().UTC()), ServerTime: time.Now().UTC()}
	}
	if metadata, ok := r.Context().Value(metadataContextKey{}).(Metadata); ok {
		return metadata
	}
	requestID := r.Header.Get("X-Request-ID")
	if !requestIDPattern.MatchString(requestID) {
		requestID = newRequestID(time.Now().UTC())
	}
	return Metadata{RequestID: requestID, ServerTime: time.Now().UTC()}
}

func withMetadata(ctx context.Context, metadata Metadata) context.Context {
	return context.WithValue(ctx, metadataContextKey{}, metadata)
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code ErrorCode) error {
	return WriteErrorWithMetadata(w, status, code, MetadataFor(r))
}

func WriteErrorWithMetadata(w http.ResponseWriter, status int, code ErrorCode, metadata Metadata) error {
	return WriteResponse(w, status, metadata, errorResponse{Error: errorDetails{
		Code:       code,
		RequestID:  metadata.RequestID,
		ServerTime: metadata.ServerTime.UTC().Format(time.RFC3339Nano),
	}})
}

func WriteResponse(w http.ResponseWriter, status int, metadata Metadata, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		fallback, fallbackErr := json.Marshal(errorResponse{Error: errorDetails{
			Code:       CodeInternal,
			RequestID:  metadata.RequestID,
			ServerTime: metadata.ServerTime.UTC().Format(time.RFC3339Nano),
		}})
		if fallbackErr != nil {
			return errors.Join(err, fallbackErr)
		}
		return errors.Join(err, writeBytes(w, http.StatusInternalServerError, metadata, fallback))
	}
	return writeBytes(w, status, metadata, body)
}

func writeBytes(w http.ResponseWriter, status int, metadata Metadata, body []byte) error {
	serverTime := metadata.ServerTime.UTC()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", metadata.RequestID)
	w.Header().Set("X-Server-Time", serverTime.Format(time.RFC3339Nano))
	w.WriteHeader(status)
	_, err := w.Write(body)
	return err
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	if err := WriteError(w, r, http.StatusNotFound, CodeNotFound); err != nil {
		return
	}
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	if err := WriteError(w, r, http.StatusMethodNotAllowed, CodeMethodNotAllowed); err != nil {
		return
	}
}

func newRequestID(now time.Time) string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err == nil {
		return hex.EncodeToString(value[:])
	}
	return strconv.FormatInt(now.UnixNano(), 10) + "-" + strconv.FormatUint(requestCounter.Add(1), 10)
}
