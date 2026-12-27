package dispatcher

import (
	"context"
	"fmt"
	"sync"
)

type HandlerFunc func(ctx context.Context, payload any) (any, error)

type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[string]HandlerFunc),
	}
}

func (d *Dispatcher) Register(action string, handler HandlerFunc) *Dispatcher {
	if handler == nil {
		panic("dispatcher: nil handler")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.handlers[action]; exists {
		panic(fmt.Sprintf("dispatcher: duplicate handler for action %q", action))
	}

	d.handlers[action] = handler
	return d
}

func (d *Dispatcher) Dispatch(ctx context.Context, operation Operation) (any, error) {
	d.mu.RLock()
	handler, exists := d.handlers[operation.Action]
	d.mu.RUnlock()

	if !exists {
		return nil, &core.HANDLER_NOT_FOUND
	}

	return handler(ctx, operation.Payload)
}
