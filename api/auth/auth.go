// Package auth answers one question: who is making this request?
//
// The rest of the server only sees the Authenticator interface. Today's
// implementation, ClientID, is NOT a login: it trusts a random id that the
// browser invents and sends in a header, so it separates one browser's
// progress from another's but proves nothing about who is behind it. Anyone
// who knows an id can read and overwrite that progress. That is acceptable
// for an ephemeral self-study store and unacceptable for anything else.
//
// Real login (sessions, OAuth/OpenID Connect) would be another type with the
// same method; see login_stub.go and docs/STORAGE.md. Handlers do not change.
package auth

import (
	"errors"
	"net/http"

	"riichi-pro-trainer/api/store"
)

// ErrUnauthenticated means the request carries no usable identity.
var ErrUnauthenticated = errors.New("auth: not signed in")

// Authenticator identifies the caller of a request.
type Authenticator interface {
	// UserFromRequest returns the caller, or ErrUnauthenticated.
	UserFromRequest(r *http.Request) (store.UserID, error)
	// Kind names the implementation for /api/health ("client-id", "session", ...).
	Kind() string
}

// ClientIDHeader carries the browser-generated id.
const ClientIDHeader = "X-Client-Id"

// ClientID identifies a browser by a random id it generated for itself.
type ClientID struct{}

func (ClientID) Kind() string { return "client-id" }

func (ClientID) UserFromRequest(r *http.Request) (store.UserID, error) {
	id := store.UserID(r.Header.Get(ClientIDHeader))
	if !store.ValidID(id) {
		return "", ErrUnauthenticated
	}
	return id, nil
}
