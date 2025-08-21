package mediator

import (
	"context"
	"fmt"
	"reflect"
)

// CommandHandler handles a command request (no response besides error).
type CommandHandler[C any] interface {
	Handle(ctx context.Context, cmd C) error
}

// QueryHandler handles a query request and returns a response.
type QueryHandler[Q any, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}

// Mediator is the main struct that holds command and query handlers
type Mediator struct {
	commandHandlers map[reflect.Type]any
	queryHandlers   map[reflect.Type]any
}

// NewMediator creates a new instance of Mediator
func NewMediator() *Mediator {
	return &Mediator{
		commandHandlers: make(map[reflect.Type]any),
		queryHandlers:   make(map[reflect.Type]any),
	}
}

// RegisterCommand registers a command handler for a specific command type
func RegisterCommand[C any](
	m *Mediator,
	handler CommandHandler[C],
) {
	var zero C
	reqType := reflect.TypeOf(zero)
	m.commandHandlers[reqType] = handler
}

// RegisterQuery register a query handler for a specific query type
func RegisterQuery[Q any, R any](
	m *Mediator,
	handler QueryHandler[Q, R],
) {
	var zero Q
	reqType := reflect.TypeOf(zero)
	m.queryHandlers[reqType] = handler
}

// SendCommand sends a command to the appropriate handler
func SendCommand[C any](
	m *Mediator,
	ctx context.Context,
	cmd C,
) error {
	reqType := reflect.TypeOf(cmd)

	handler, exists := m.commandHandlers[reqType]
	if !exists {
		return fmt.Errorf("no command handler registered for %v", reqType)
	}

	typedHandler, ok := handler.(CommandHandler[C])
	if !ok {
		return fmt.Errorf("command handler type mismatch for %v", reqType)
	}

	return typedHandler.Handle(ctx, cmd)
}

// SendQuery sends a query
func SendQuery[Q any, R any](
	m *Mediator,
	ctx context.Context,
	query Q,
) (R, error) {
	var zero R
	queryType := reflect.TypeOf(query)

	handler, exists := m.queryHandlers[queryType]
	if !exists {
		return zero, fmt.Errorf("no query handler registered for %v", queryType)
	}

	typedHandler, ok := handler.(QueryHandler[Q, R])
	if !ok {
		return zero, fmt.Errorf("query handler type mismatch for %v", queryType)
	}

	return typedHandler.Handle(ctx, query)
}
