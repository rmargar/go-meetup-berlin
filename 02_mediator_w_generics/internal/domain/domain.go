package domain

import "time"

// Device represents a smart home device with unique identification
type Device struct {
	ID   string
	Type string
	Name string
}

// SensorReading represents a single sensor measurement
type SensorReading struct {
	DeviceID   string
	SensorType string
	Value      interface{}
	Unit       string
	Timestamp  time.Time
}

// EnergyMeasurement represents energy consumption or generation
type EnergyMeasurement struct {
	DeviceID       string
	ConsumptionKwh float64
	GenerationKwh  float64
	Timestamp      time.Time
}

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
