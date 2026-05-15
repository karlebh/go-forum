package events

import (
	"log"

	"github.com/calebakeju/myapp/internal/models"
)

const (
	EventUserCreated = "user.created"
)

type EventData struct {
	Type string
	Data interface{}
}

// EventListener is a function that handles events
type EventListener func(event EventData) error

// EventBus manages event listeners and dispatching
type EventBus struct {
	listeners map[string][]EventListener
}

// NewEventBus creates a new event bus
func NewEventBus() *EventBus {
	return &EventBus{
		listeners: make(map[string][]EventListener),
	}
}

// Subscribe adds a listener for an event type
func (eb *EventBus) Subscribe(eventType string, listener EventListener) {
	eb.listeners[eventType] = append(eb.listeners[eventType], listener)
}

// Publish fires an event to all registered listeners
func (eb *EventBus) Publish(event EventData) {
	listeners, exists := eb.listeners[event.Type]
	if !exists {
		return
	}

	for _, listener := range listeners {
		go func(l EventListener) {
			if err := l(event); err != nil {
				log.Printf("Error in event listener for %s: %v\n", event.Type, err)
			}
		}(listener)
	}
}

// UserCreatedData contains data passed for user creation event
type UserCreatedData struct {
	User *models.User
}
