package main

import (
	"context"
	"encoding/json"

	"golang-meetup-berlin-ago-25/internal/adapters"
	"golang-meetup-berlin-ago-25/internal/app/commands"
	"golang-meetup-berlin-ago-25/internal/app/dto"
	"golang-meetup-berlin-ago-25/internal/app/queries"
	"golang-meetup-berlin-ago-25/internal/domain"
	"golang-meetup-berlin-ago-25/internal/lib/mediator"
)

func main() {
	// Setup storage and dependencies
	deviceStorage := make(map[string]*dto.DeviceSnapshot)
	var alerts []domain.Alert
	var energyReports []domain.EnergyReport

	// Create the mediator and register the commands
	m := mediator.NewMediator()

	// Register command handlers
	mediator.RegisterCommand(m, commands.NewSecurityAlertsHandler(&alerts))
	mediator.RegisterCommand(m, commands.NewTemperatureAlertsHandler(&alerts))
	mediator.RegisterCommand(m, commands.NewEnergyReportHandler(&energyReports))
	mediator.RegisterCommand(m, commands.NewStoreDeviceSnapshotHandler(deviceStorage))

	// Register query handlers
	mediator.RegisterQuery(m, queries.NewGetAlertsHandler(&alerts))
	mediator.RegisterQuery(m, queries.NewGetDeviceSnapshotHandler(deviceStorage))
	mediator.RegisterQuery(m, queries.NewGetEnergyReportsHandler(&energyReports))

	snapshotProcessor := adapters.NewSnapshotProcessor(m)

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
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		panic(err)
	}

	if err := snapshotProcessor.Process(context.Background(), snapshot); err != nil {
		panic(err)
	}

}
