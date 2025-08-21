package queries

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/domain"
)

type GetEnergyReportsQuery struct{}

type GetEnergyReportsHandler struct {
	reports *[]domain.EnergyReport
}

func NewGetEnergyReportsHandler(reports *[]domain.EnergyReport) *GetEnergyReportsHandler {
	return &GetEnergyReportsHandler{reports: reports}
}

func (h *GetEnergyReportsHandler) Handle(ctx context.Context, query GetEnergyReportsQuery) ([]domain.EnergyReport, error) {
	return *h.reports, nil
}
