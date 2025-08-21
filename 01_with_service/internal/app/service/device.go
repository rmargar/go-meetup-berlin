package service

import (
	"context"
	"fmt"
	"golang-meetup-berlin-ago-25/internal/app/dto"
	"golang-meetup-berlin-ago-25/internal/domain"
	"log"
	"time"
)

// DeviceService handles all device-related operations in a single service
type DeviceService struct {
	// In a real application, these would be actual repositories/databases
	deviceStorage map[string]*dto.DeviceSnapshot
	alertStorage  []domain.Alert
	energyReports []domain.EnergyReport
}

type Alert struct {
	DeviceID  string
	AlertType string
	Message   string
	Timestamp time.Time
}

type EnergyReport struct {
	DeviceID  string
	NetEnergy float64 // positive = generating, negative = consuming
	Timestamp time.Time
}

func NewDeviceService() *DeviceService {
	return &DeviceService{
		deviceStorage: make(map[string]*dto.DeviceSnapshot),
		alertStorage:  make([]domain.Alert, 0),
		energyReports: make([]domain.EnergyReport, 0),
	}
}

// ProcessDeviceData handles the complete workflow for processing device data
func (s *DeviceService) ProcessDeviceData(ctx context.Context, snapshot dto.DeviceSnapshot) error {

	// Store the device snapshot
	if err := s.storeDeviceSnapshot(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to store device snapshot: %w", err)
	}

	// Check for security alerts
	if err := s.checkSecurityAlerts(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to process security alerts: %w", err)
	}

	// Check for temperature alerts
	if err := s.checkTemperatureAlerts(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to process temperature alerts: %w", err)
	}

	// Calculate and store energy report
	if err := s.calculateEnergyReport(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to process energy report: %w", err)
	}

	log.Printf("Successfully processed data for device %s", snapshot.DeviceID)
	return nil
}

func (s *DeviceService) storeDeviceSnapshot(ctx context.Context, snapshot dto.DeviceSnapshot) error {
	log.Printf("Storing device snapshot for %s", snapshot.DeviceID)
	s.deviceStorage[snapshot.DeviceID] = &snapshot
	return nil
}

func (s *DeviceService) checkSecurityAlerts(ctx context.Context, snapshot dto.DeviceSnapshot) error {
	if snapshot.Measurements.Motion && !snapshot.Measurements.DoorLocked {
		alert := domain.Alert{
			DeviceID:  snapshot.DeviceID,
			Type:      domain.SecurityAlert,
			Message:   "Motion detected with door unlocked",
			Severity:  domain.High,
			Timestamp: snapshot.Timestamp,
		}
		s.alertStorage = append(s.alertStorage, alert)
		log.Printf("SECURITY ALERT: %s", alert.Message)
	}
	return nil
}

func (s *DeviceService) checkTemperatureAlerts(ctx context.Context, snapshot dto.DeviceSnapshot) error {
	if snapshot.Measurements.Temperature > 30.0 {
		alert := domain.Alert{
			DeviceID:  snapshot.DeviceID,
			Type:      domain.TemperatureAlert,
			Message:   fmt.Sprintf("High temperature detected: %.1f°C", snapshot.Measurements.Temperature),
			Severity:  domain.Medium,
			Timestamp: snapshot.Timestamp,
		}
		s.alertStorage = append(s.alertStorage, alert)
		log.Printf("TEMPERATURE ALERT: %s", alert.Message)
	}
	return nil
}

func (s *DeviceService) calculateEnergyReport(ctx context.Context, snapshot dto.DeviceSnapshot) error {
	netEnergy := snapshot.Energy.SolarGenerationKwh - snapshot.Energy.ConsumptionKwh
	report := domain.EnergyReport{
		DeviceID:     snapshot.DeviceID,
		NetEnergyKwh: netEnergy,
		Period:       snapshot.Timestamp,
	}
	s.energyReports = append(s.energyReports, report)

	if netEnergy > 0 {
		log.Printf("Energy report: Device %s is generating %.1f kWh net energy", snapshot.DeviceID, netEnergy)
	} else {
		log.Printf("Energy report: Device %s is consuming %.1f kWh net energy", snapshot.DeviceID, -netEnergy)
	}
	return nil
}

// GetDeviceSnapshot retrieves a stored device snapshot
func (s *DeviceService) GetDeviceSnapshot(deviceID string) (*dto.DeviceSnapshot, error) {
	snapshot, exists := s.deviceStorage[deviceID]
	if !exists {
		return nil, fmt.Errorf("device %s not found", deviceID)
	}
	return snapshot, nil
}

// GetAlerts retrieves all alerts
func (s *DeviceService) GetAlerts() []domain.Alert {
	return s.alertStorage
}

// GetEnergyReports retrieves all energy reports
func (s *DeviceService) GetEnergyReports() []domain.EnergyReport {
	return s.energyReports
}
