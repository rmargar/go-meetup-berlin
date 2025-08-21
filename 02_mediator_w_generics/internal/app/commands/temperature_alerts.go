package commands

import (
	"context"
	"fmt"
	"golang-meetup-berlin-ago-25/internal/domain"
	"log"
	"time"
)

type CheckTemperatureAlertsCommand struct {
	DeviceID    string
	Temperature float64
	Timestamp   time.Time
}

type TemperatureAlertsHandler struct {
	alerts *[]domain.Alert
}

func NewTemperatureAlertsHandler(alerts *[]domain.Alert) *TemperatureAlertsHandler {
	return &TemperatureAlertsHandler{alerts: alerts}
}

func (h *TemperatureAlertsHandler) Handle(ctx context.Context, cmd CheckTemperatureAlertsCommand) error {
	if cmd.Temperature > 30.0 {
		alert := domain.Alert{
			DeviceID:  cmd.DeviceID,
			Type:      domain.TemperatureAlert,
			Message:   fmt.Sprintf("High temperature detected: %.1f°C", cmd.Temperature),
			Severity:  domain.Medium,
			Timestamp: cmd.Timestamp,
		}
		*h.alerts = append(*h.alerts, alert)
		log.Printf("TEMPERATURE ALERT: %s", alert.Message)
	}
	return nil
}
