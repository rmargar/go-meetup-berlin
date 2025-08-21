package dto

import "time"

// DeviceSnapshot represents the complete state snapshot from a device at a point in time
// This is a DTO that matches the JSON structure from the IoT device
type DeviceSnapshot struct {
	DeviceID     string             `json:"device_id"`
	Measurements SensorMeasurements `json:"measurements"`
	Energy       Energy             `json:"energy"`
	Timestamp    time.Time          `json:"timestamp"`
}

// SensorMeasurements represents the measurements of a multisensor device at a given-time.
type SensorMeasurements struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
	Motion      bool    `json:"motion"`
	DoorLocked  bool    `json:"door_locked"`
}

// Energy represents the solar energy consumed and generated in Kwh.
type Energy struct {
	ConsumptionKwh     float64 `json:"consumption_kwh"`
	SolarGenerationKwh float64 `json:"solar_generation_kwh"`
}
