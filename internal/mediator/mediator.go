package mediator

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// Generic Interface for any system message or action
type Event interface{}

// Handler defines the function thats process an specific event
type Handler[E Event] func(ctx context.Context, event E) error

type Mediator struct {
	mu       sync.RWMutex
	handlers map[reflect.Type][]any
}

// Create a Mediator's Instance
func New() *Mediator {
	return &Mediator{
		handlers: make(map[reflect.Type][]any),
	}
}

func Register[E Event](m *Mediator, handler Handler[E]) {
	m.mu.Lock()
	defer m.mu.Unlock()

	eventType := reflect.TypeOf((*E)(nil)).Elem()

	m.handlers[eventType] = append(m.handlers[eventType], handler)
}

func Publish[E Event](ctx context.Context, m *Mediator, event E) error {
	m.mu.RLock()
	eventType := reflect.TypeOf(event)

	handlers, exists := m.handlers[eventType]

	if !exists {
		m.mu.RUnlock()

		return nil // Without handlers, return clean
	}

	execHandlers := make([]any, len(handlers))
	copy(execHandlers, handlers)

	m.mu.RUnlock()

	for _, h := range execHandlers {
		handler := h.(Handler[E])
		if err := handler(ctx, event); err != nil {
			return fmt.Errorf("Error executing handler for event %v: %w", eventType, err)
		}
	}

	return nil
}
