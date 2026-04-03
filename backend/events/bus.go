package events

import "sync"

type Envelope struct {
	Topic   string `json:"topic"`
	Payload any    `json:"payload"`
}

type Handler func(Envelope)

type Bus struct {
	mu          sync.RWMutex
	subscribers map[int]Handler
	nextID      int
}

func NewBus() *Bus {
	return &Bus{subscribers: map[int]Handler{}}
}

func (b *Bus) Subscribe(handler Handler) func() {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	b.subscribers[id] = handler
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subscribers, id)
	}
}

func (b *Bus) Publish(topic string, payload any) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	evt := Envelope{Topic: topic, Payload: payload}
	for _, handler := range b.subscribers {
		handler(evt)
	}
}
