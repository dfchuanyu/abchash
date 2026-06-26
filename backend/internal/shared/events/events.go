package events

import (
	"context"
	"encoding/json"
	"sync"
)

// Event represents an application event
type Event struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// Handler is an event handler function
type Handler func(ctx context.Context, event Event) error

// EventBus manages event subscriptions and publishing
type EventBus struct {
	handlers map[string][]Handler
	mu       sync.RWMutex
}

var bus *EventBus

func init() {
	bus = &EventBus{
		handlers: make(map[string][]Handler),
	}
}

// Subscribe registers a handler for an event type
func Subscribe(eventType string, handler Handler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

// Publish publishes an event to all subscribers
func Publish(ctx context.Context, event Event) error {
	bus.mu.RLock()
	handlers := bus.handlers[event.Type]
	bus.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

// PublishAsync publishes an event asynchronously
func PublishAsync(ctx context.Context, event Event) {
	bus.mu.RLock()
	handlers := bus.handlers[event.Type]
	bus.mu.RUnlock()

	for _, handler := range handlers {
		go handler(ctx, event)
	}
}

// NewEvent creates a new event
func NewEvent(eventType string, payload map[string]interface{}) Event {
	return Event{
		Type:    eventType,
		Payload: payload,
	}
}

// ToJSON converts event to JSON
func (e Event) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// FromJSON parses event from JSON
func FromJSON(data []byte) (Event, error) {
	var event Event
	err := json.Unmarshal(data, &event)
	return event, err
}

// Event types
const (
	EventUserCreated       = "user.created"
	EventUserUpdated       = "user.updated"
	EventJobCreated        = "job.created"
	EventJobStarted        = "job.started"
	EventJobCompleted      = "job.completed"
	EventJobFailed         = "job.failed"
	EventResourceAllocated = "resource.allocated"
	EventResourceReleased  = "resource.released"
	EventPaymentReceived   = "payment.received"
	EventBillingGenerated  = "billing.generated"
)
