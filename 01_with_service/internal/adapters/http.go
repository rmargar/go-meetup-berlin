// Package adapters provides the HTTP server implementation for the consumer application.
package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"golang-meetup-berlin-ago-25/internal/app/service"
)

// HTTPServer is the HTTP server for the consumer application.
type HTTPServer struct {
	httpServer *http.Server
	service    *service.DeviceService
}

// initRouter sets up the HTTP routes and handlers.
func (s *HTTPServer) initRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/device/snapshot", s.GetDeviceSnapshot)
	return mux
}

// NewHTTPServer creates a new HTTP server instance.
func NewHTTPServer(addr string, deviceService *service.DeviceService) *HTTPServer {
	server := &HTTPServer{
		service: deviceService,
	}
	server.httpServer = &http.Server{
		Addr:    addr,
		Handler: server.initRouter(),
	}
	return server
}

// Start starts the HTTP server.
func (s *HTTPServer) Start() error {
	return s.httpServer.ListenAndServe()
}

// Stop gracefully stops the HTTP server.
func (s *HTTPServer) Stop() error {
	if s.httpServer == nil {
		return nil // Server is not running
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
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

	// Call the service to get the energy report for the device
	report, err := s.service.GetDeviceSnapshot(deviceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(report)
}

// GetAlerts handles the HTTP request to retrieve security alerts for a specific device.
func (s *HTTPServer) GetAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Call the service to get the alerts for all devices
	alerts := s.service.GetAlerts()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(alerts)
}
