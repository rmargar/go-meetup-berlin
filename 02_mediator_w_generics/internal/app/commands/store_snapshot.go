package commands

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/app/dto"
)

type StoreDeviceSnapshot struct {
	dto.DeviceSnapshot
}

type StoreDeviceSnapshotHandler struct {
	storage map[string]*dto.DeviceSnapshot
}

func NewStoreDeviceSnapshotHandler(storage map[string]*dto.DeviceSnapshot) *StoreDeviceSnapshotHandler {
	return &StoreDeviceSnapshotHandler{storage: storage}
}

func (h *StoreDeviceSnapshotHandler) Handle(ctx context.Context, cmd StoreDeviceSnapshot) error {
	h.storage[cmd.DeviceID] = &cmd.DeviceSnapshot
	return nil
}
