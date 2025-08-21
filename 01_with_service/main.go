package main

import (
	"context"
	"encoding/json"
	"golang-meetup-berlin-ago-25/internal/app/dto"
	service2 "golang-meetup-berlin-ago-25/internal/app/service"
)

func main() {
	raw := []byte(`{
		"device_id": "hub-001",
		"measurements": {
			"temperature": 29.5,
			"humidity": 70,
			"motion": true,
			"door_locked": false
		},
		"energy": {
			"consumption_kwh": 12.3,
			"solar_generation": 15.0
		},
		"timestamp": "2025-08-18T23:10:00Z"
	}`)

	var snapshot dto.DeviceSnapshot
	_ = json.Unmarshal(raw, &snapshot)

	service := service2.NewDeviceService()

	err := service.ProcessDeviceData(context.Background(), snapshot)
	if err != nil {
		panic(err)
	}

	// Simulate a query to get the alerts for the device
	alerts := service.GetAlerts()
	for _, alert := range alerts {
		println("Alert:", alert.Type, "-", alert.Message, "at", alert.Timestamp.String())
	}

}
