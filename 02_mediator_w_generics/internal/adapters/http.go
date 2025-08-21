// Package adapters provides the HTTP server implementation for the consumer application.
package adapters

import (
	"context"
	"encoding/json"
	"golang-meetup-berlin-ago-25/internal/app/dto"
	"golang-meetup-berlin-ago-25/internal/app/queries"
	"golang-meetup-berlin-ago-25/internal/domain"
	"golang-meetup-berlin-ago-25/internal/lib/mediator"
	"net/http"
	"time"
)

// HTTPServer is the HTTP server for the consumer application.
type HTTPServer struct {
	*http.Server
	m *mediator.Mediator
}

// initRouter sets up the HTTP routes and handlers.
func (s *HTTPServer) initRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/device/snapshot", s.GetDeviceSnapshot)
	return mux
}

// NewHTTPServer creates a new HTTP server instance.
func NewHTTPServer(addr string, mediator *mediator.Mediator) *HTTPServer {
	server := &HTTPServer{
		m: mediator,
	}
	server.Server = &http.Server{
		Addr:    addr,
		Handler: server.initRouter(),
	}
	return server
}

// Start starts the HTTP server.
func (s *HTTPServer) Start() error {
	return s.ListenAndServe()
}

// Stop gracefully stops the HTTP server.
func (s *HTTPServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.Shutdown(ctx)
}

// GetDeviceSnapshot handles the HTTP request to retrieve energy reports for a specific device.
func (s *HTTPServer) GetDeviceSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract device ID from the query parameters
	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		http.Error(w, "missing device_id parameter", http.StatusBadRequest)
		return
	}

	snapshot, err := mediator.SendQuery[queries.GetDeviceSnapshotQuery, *dto.DeviceSnapshot](
		s.m,
		r.Context(),
		queries.GetDeviceSnapshotQuery{DeviceID: deviceID},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(snapshot)
}

// GetAlerts handles the HTTP request to retrieve security alerts for a specific device.
func (s *HTTPServer) GetAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	alerts, err := mediator.SendQuery[queries.GetAlertsQuery, []domain.Alert](
		s.m,
		r.Context(),
		queries.GetAlertsQuery{},
	)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(alerts)
}
