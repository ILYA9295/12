package health

import (
	"context"
	"net/http"
	"time"

	"stardate.app/backend/internal/platform/httpapi"
)

type ReadinessChecker interface {
	PingContext(context.Context) error
}

type Handler struct {
	now       func() time.Time
	readiness ReadinessChecker
}

type response struct {
	Status     string `json:"status"`
	ServerTime string `json:"server_time"`
}

func NewHandler(now func() time.Time, readiness ReadinessChecker) http.Handler {
	handler := &Handler{now: now, readiness: readiness}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health/live", handler.serveLive)
	mux.HandleFunc("GET /api/v1/health/ready", handler.serveReady)
	mux.HandleFunc("/", httpapi.NotFound)
	return mux
}

func (h *Handler) serveLive(w http.ResponseWriter, r *http.Request) {
	metadata := h.metadata(r)
	if err := httpapi.WriteResponse(w, http.StatusOK, metadata, response{
		Status:     "OK",
		ServerTime: metadata.ServerTime.Format(time.RFC3339Nano),
	}); err != nil {
		return
	}
}

func (h *Handler) serveReady(w http.ResponseWriter, r *http.Request) {
	metadata := h.metadata(r)
	if h.readiness != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.readiness.PingContext(ctx); err != nil {
			if err := httpapi.WriteErrorWithMetadata(w, http.StatusServiceUnavailable, httpapi.CodeUnavailable, metadata); err != nil {
				return
			}
			return
		}
	}
	if err := httpapi.WriteResponse(w, http.StatusOK, metadata, response{
		Status:     "OK",
		ServerTime: metadata.ServerTime.Format(time.RFC3339Nano),
	}); err != nil {
		return
	}
}

func (h *Handler) metadata(r *http.Request) httpapi.Metadata {
	metadata := httpapi.MetadataFor(r)
	metadata.ServerTime = h.now().UTC()
	return metadata
}
