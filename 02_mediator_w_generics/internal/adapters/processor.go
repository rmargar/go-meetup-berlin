package adapters

import (
	"context"
	"golang-meetup-berlin-ago-25/internal/app/commands"
	"golang-meetup-berlin-ago-25/internal/app/dto"
	"golang-meetup-berlin-ago-25/internal/lib/mediator"
)

type SnapshotProcessor struct {
	mediator *mediator.Mediator
}

func NewSnapshotProcessor(mediator *mediator.Mediator) *SnapshotProcessor {
	return &SnapshotProcessor{mediator: mediator}
}

func (p *SnapshotProcessor) Process(ctx context.Context, snapshot dto.DeviceSnapshot) error {
	// Save the snapshot using the mediator
	err := mediator.SendCommand(p.mediator, ctx, snapshot)
	if err != nil {
		return err
	}

	//

	err = mediator.SendCommand(p.mediator, ctx, commands.CheckSecurityAlertsCommand{
		DoorLocked: snapshot.Measurements.DoorLocked,
		DeviceID:   snapshot.DeviceID,
	})
	if err != nil {
		return err
	}

	// Run other commands as needed

	return nil

}
