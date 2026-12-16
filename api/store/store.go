// Package store keeps each learner's progress on the server.
//
// Everything the rest of the program needs is the Store interface. Today there
// are two implementations: Memory (tests, and a stand-in) and File (an
// ephemeral JSON file; it lives and dies with the container). A real database
// or a hosted service would be a third type that satisfies the same interface;
// see postgres_stub.go and docs/STORAGE.md. Nothing outside cmd/server has to
// change to swap one for another.
//
// Go note: the server does not look inside the progress. It is stored as raw
// JSON (json.RawMessage) and the web app owns its shape and its versions. The
// server only checks that it is a JSON object and not too large.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

// Limits that keep an open, unauthenticated endpoint from filling the disk.
const (
	MaxProgressBytes = 256 << 10 // one learner's progress
	MaxUsers         = 1000      // distinct learners in one store
)

var (
	// ErrNotFound means nothing has been saved for that user yet (not a failure).
	ErrNotFound = errors.New("store: no progress saved for this user")
	// ErrInvalid means the user id or the progress is not acceptable.
	ErrInvalid = errors.New("store: invalid user id or progress")
	// ErrFull means the store already holds MaxUsers learners.
	ErrFull = errors.New("store: too many users")
)

// UserID names whose progress it is. Where it comes from is the auth package's
// business (an anonymous browser id today, an account id after login).
type UserID string

// Progress is one learner's saved progress, as the web app wrote it.
type Progress = json.RawMessage

// Store is the persistence boundary. Every method takes a context so a
// database or network implementation can honor timeouts and cancellation.
type Store interface {
	// Load returns the saved progress, or ErrNotFound.
	Load(ctx context.Context, user UserID) (Progress, error)
	// Save replaces the user's progress.
	Save(ctx context.Context, user UserID, p Progress) error
	// Delete forgets the user's progress. Deleting nothing is not an error.
	Delete(ctx context.Context, user UserID) error
	// Kind names the implementation for /api/health ("memory", "file", ...).
	Kind() string
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)

// ValidID reports whether id is acceptable. Ids are never used to build file
// paths (the file store keeps all users in one map), but they are still
// limited to plain characters so they are safe to log.
func ValidID(id UserID) bool { return idPattern.MatchString(string(id)) }

// Validate checks the user id and the shape of the progress.
func Validate(user UserID, p Progress) error {
	if !ValidID(user) {
		return fmt.Errorf("%w: bad user id", ErrInvalid)
	}
	if len(p) == 0 || len(p) > MaxProgressBytes {
		return fmt.Errorf("%w: progress must be 1..%d bytes", ErrInvalid, MaxProgressBytes)
	}
	var probe struct {
		Version *int `json:"version"`
	}
	if err := json.Unmarshal(p, &probe); err != nil || probe.Version == nil {
		return fmt.Errorf("%w: progress must be a JSON object with a numeric version", ErrInvalid)
	}
	return nil
}
