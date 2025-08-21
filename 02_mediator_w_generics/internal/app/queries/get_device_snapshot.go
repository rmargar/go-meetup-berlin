package queries

import (
	"context"
	"fmt"
	"golang-meetup-berlin-ago-25/internal/app/dto"
)

type GetDeviceSnapshotQuery struct {
	DeviceID string
}

type GetDeviceSnapshotHandler struct {
	storage map[string]*dto.DeviceSnapshot
}

func NewGetDeviceSnapshotHandler(storage map[string]*dto.DeviceSnapshot) *GetDeviceSnapshotHandler {
	return &GetDeviceSnapshotHandler{storage: storage}
}

func (h *GetDeviceSnapshotHandler) Handle(ctx context.Context, query GetDeviceSnapshotQuery) (*dto.DeviceSnapshot, error) {
	snapshot, exists := h.storage[query.DeviceID]
	if !exists {
		return nil, fmt.Errorf("device %s not found", query.DeviceID)
	}
	return snapshot, nil
}
