package domain

import "time"

// Alert represents a domain alert/notification
type Alert struct {
	ID        string
	DeviceID  string
	Type      AlertType
	Message   string
	Severity  AlertSeverity
	Timestamp time.Time
}

type AlertType string

const (
	SecurityAlert    AlertType = "SECURITY"
	TemperatureAlert AlertType = "TEMPERATURE"
	EnergyAlert      AlertType = "ENERGY"
)

type AlertSeverity string

const (
	Low      AlertSeverity = "LOW"
	Medium   AlertSeverity = "MEDIUM"
	High     AlertSeverity = "HIGH"
	Critical AlertSeverity = "CRITICAL"
)

// EnergyReport represents aggregated energy data
type EnergyReport struct {
	DeviceID     string
	NetEnergyKwh float64 // positive = generating, negative = consuming
	Period       time.Time
}
