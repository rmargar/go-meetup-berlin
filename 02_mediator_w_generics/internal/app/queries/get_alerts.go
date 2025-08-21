package queries

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/domain"
)

type GetAlertsQuery struct{}

type GetAlertsHandler struct {
	alerts *[]domain.Alert
}

func NewGetAlertsHandler(alerts *[]domain.Alert) *GetAlertsHandler {
	return &GetAlertsHandler{alerts: alerts}
}

func (h *GetAlertsHandler) Handle(ctx context.Context, query GetAlertsQuery) ([]domain.Alert, error) {
	return *h.alerts, nil
}
