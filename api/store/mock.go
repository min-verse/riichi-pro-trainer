package store

import (
	"context"
	"sync"
)

// Mock is a Store for tests of code that USES a store (handlers, a future
// sync layer). It records calls and can be told to fail, which the real
// stores cannot do on demand. It is a real, compiled type, not a stub.
type Mock struct {
	mu    sync.Mutex
	Inner Store // where the data really goes; defaults to a Memory store
	// Err, when set, is returned by every method (simulates a database outage).
	Err error
	// Calls lists the methods called, in order, e.g. "Save", "Load".
	Calls []string
}

func (m *Mock) inner() Store {
	if m.Inner == nil {
		m.Inner = NewMemory()
	}
	return m.Inner
}

func (m *Mock) enter(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Calls = append(m.Calls, name)
	return m.Err
}

func (m *Mock) Kind() string { return "mock" }
func (m *Mock) Load(ctx context.Context, u UserID) (Progress, error) {
	if err := m.enter("Load"); err != nil {
		return nil, err
	}
	return m.inner().Load(ctx, u)
}
func (m *Mock) Save(ctx context.Context, u UserID, p Progress) error {
	if err := m.enter("Save"); err != nil {
		return err
	}
	return m.inner().Save(ctx, u, p)
}
func (m *Mock) Delete(ctx context.Context, u UserID) error {
	if err := m.enter("Delete"); err != nil {
		return err
	}
	return m.inner().Delete(ctx, u)
}
