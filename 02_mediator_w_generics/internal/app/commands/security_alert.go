package commands

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/domain"
	"log"
	"time"
)

// CheckSecurityAlertsCommand is the command to check security alerts
type CheckSecurityAlertsCommand struct {
	DoorLocked bool
	Motion     bool
	DeviceID   string
	Timestamp  time.Time
}
type SecurityAlertsHandler struct {
	alerts *[]domain.Alert
}

func NewSecurityAlertsHandler(alerts *[]domain.Alert) *SecurityAlertsHandler {
	return &SecurityAlertsHandler{alerts: alerts}
}

func (h *SecurityAlertsHandler) Handle(ctx context.Context, cmd CheckSecurityAlertsCommand) error {
	if cmd.Motion && !cmd.DoorLocked {
		alert := domain.Alert{
			DeviceID:  cmd.DeviceID,
			Type:      domain.SecurityAlert,
			Message:   "Motion detected with door unlocked",
			Severity:  domain.High,
			Timestamp: cmd.Timestamp,
		}
		*h.alerts = append(*h.alerts, alert)
		log.Printf("SECURITY ALERT: %s", alert.Message)
	}
	return nil
}
