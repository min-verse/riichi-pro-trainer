package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// File keeps every learner's progress in one JSON file:
//
//	{"users": {"<id>": {...progress...}, ...}}
//
// It is meant to be EPHEMERAL: inside Docker the file sits in the container's
// own filesystem, so it is gone when the container is removed. It survives a
// plain restart of the same container, not a rebuild or `docker compose down`.
// For data that lasts, use a database (see postgres_stub.go).
//
// The whole file is rewritten on each save. That is fine for a few hundred
// small records; it is not a database.
type File struct {
	path string
	mu   sync.Mutex // one writer at a time; also protects data
	data map[UserID]Progress
}

type fileFormat struct {
	Users map[UserID]Progress `json:"users"`
}

// NewFile opens (or starts) the store at path. An unreadable or corrupt file
// is an error rather than being silently replaced.
func NewFile(path string) (*File, error) {
	f := &File{path: path, data: map[UserID]Progress{}}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return f, nil
	case err != nil:
		return nil, err
	}
	var ff fileFormat
	if err := json.Unmarshal(raw, &ff); err != nil {
		return nil, fmt.Errorf("store: %s is not valid: %w", path, err)
	}
	if ff.Users != nil {
		f.data = ff.Users
	}
	return f, nil
}

func (f *File) Kind() string { return "file" }

func (f *File) Load(_ context.Context, u UserID) (Progress, error) {
	if !ValidID(u) {
		return nil, fmt.Errorf("%w: bad user id", ErrInvalid)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.data[u]
	if !ok {
		return nil, ErrNotFound
	}
	return append(Progress(nil), p...), nil
}

func (f *File) Save(_ context.Context, u UserID, p Progress) error {
	if err := Validate(u, p); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	old, existed := f.data[u]
	if !existed && len(f.data) >= MaxUsers {
		return ErrFull
	}
	f.data[u] = append(Progress(nil), p...)
	if err := f.flush(); err != nil {
		// Keep memory and disk in step if the write failed.
		if existed {
			f.data[u] = old
		} else {
			delete(f.data, u)
		}
		return err
	}
	return nil
}

func (f *File) Delete(_ context.Context, u UserID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, existed := f.data[u]
	if !existed {
		return nil
	}
	delete(f.data, u)
	if err := f.flush(); err != nil {
		f.data[u] = old
		return err
	}
	return nil
}

// flush writes to a temporary file in the same folder and renames it over the
// real one. A rename is atomic, so a crash mid-write never leaves a half file.
// The caller holds f.mu.
func (f *File) flush() error {
	raw, err := json.Marshal(fileFormat{Users: f.data})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".progress-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.path)
}
