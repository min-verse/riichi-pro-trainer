package store

import (
	"context"
	"sync"
)

// Memory keeps progress in a map. It is safe for concurrent use.
//
// Go note: net/http runs each request on its own goroutine, so any shared map
// needs protection. sync.RWMutex lets many readers in at once and one writer.
type Memory struct {
	mu   sync.RWMutex
	data map[UserID]Progress
}

func NewMemory() *Memory { return &Memory{data: map[UserID]Progress{}} }

func (m *Memory) Kind() string { return "memory" }

func (m *Memory) Load(_ context.Context, u UserID) (Progress, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.data[u]
	if !ok {
		return nil, ErrNotFound
	}
	return append(Progress(nil), p...), nil // a copy, so callers cannot change the stored bytes
}

func (m *Memory) Save(_ context.Context, u UserID, p Progress) error {
	if err := Validate(u, p); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.data[u]; !exists && len(m.data) >= MaxUsers {
		return ErrFull
	}
	m.data[u] = append(Progress(nil), p...)
	return nil
}

func (m *Memory) Delete(_ context.Context, u UserID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, u)
	return nil
}
