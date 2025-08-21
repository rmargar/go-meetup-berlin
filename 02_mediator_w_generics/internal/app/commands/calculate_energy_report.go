package commands

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/domain"
	"log"
	"time"
)

type CalculateEnergyReportCommand struct {
	ConsumptionKwh     float64
	SolarGenerationKwh float64
	DeviceID           string
	Timestamp          time.Time
}
type EnergyReportHandler struct {
	reports *[]domain.EnergyReport
}

func NewEnergyReportHandler(reports *[]domain.EnergyReport) *EnergyReportHandler {
	return &EnergyReportHandler{reports: reports}
}

func (h *EnergyReportHandler) Handle(ctx context.Context, cmd CalculateEnergyReportCommand) error {
	netEnergy := cmd.SolarGenerationKwh - cmd.ConsumptionKwh
	report := domain.EnergyReport{
		DeviceID:     cmd.DeviceID,
		NetEnergyKwh: netEnergy,
		Period:       cmd.Timestamp,
	}
	*h.reports = append(*h.reports, report)

	if netEnergy > 0 {
		log.Printf("Energy report: Device %s is generating %.1f kWh net energy", cmd.DeviceID, netEnergy)
	} else {
		log.Printf("Energy report: Device %s is consuming %.1f kWh net energy", cmd.DeviceID, -netEnergy)
	}
	return nil
}
