package auth

// STUB (all commented out): real user login.
//
// Goal: replace the anonymous browser id with an account, so progress follows
// the learner across devices, and so one person cannot read another's data.
//
// To switch it on:
//  1. Pick a sign-in method. Two common ones: "magic link" (email a one-time
//     link) or OpenID Connect with an existing provider (Google, GitHub...).
//     OIDC avoids storing passwords at all; it needs golang.org/x/oauth2 and
//     a client id/secret from the provider (kept in environment variables).
//  2. Uncomment Session below, create the two tables, add the /api/auth/*
//     routes (sketched at the bottom), and in cmd/server/main.go pass
//     auth.NewSession(db) to UseProgress instead of auth.ClientID{}.
//  3. In the web app, swap AnonymousAuth for the real AuthProvider
//     (web/lib/auth.ts has the commented-out version).
//
// Tables:
//
//	CREATE TABLE users (
//	    id         text PRIMARY KEY,          -- random, e.g. 22 base64url chars
//	    email      text UNIQUE NOT NULL,
//	    created_at timestamptz NOT NULL DEFAULT now()
//	);
//	CREATE TABLE sessions (
//	    token_hash bytea PRIMARY KEY,         -- SHA-256 of the cookie value; never store the cookie itself
//	    user_id    text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
//	    expires_at timestamptz NOT NULL
//	);
//
// Security checklist for when this becomes real:
//   - Cookie: HttpOnly, Secure, SameSite=Lax, a long random value, short expiry.
//   - Compare tokens by hash lookup (as above), not by string equality in code.
//   - Check the Origin header on state-changing requests (cookies are sent
//     automatically, so this is the guard against cross-site requests).
//   - Rate-limit sign-in attempts. Offer account deletion (DELETE /api/progress
//     already removes the data; add the user row).
//   - One-time import: when someone signs in for the first time, offer to copy
//     the progress from their anonymous browser id into the new account.
//
// import (
//	"database/sql"
//	"net/http"
//	"crypto/sha256"
//
//	"riichi-pro-trainer/api/store"
// )
//
// type Session struct{ db *sql.DB }
//
// func NewSession(db *sql.DB) *Session { return &Session{db: db} }
//
// func (*Session) Kind() string { return "session" }
//
// func (s *Session) UserFromRequest(r *http.Request) (store.UserID, error) {
//	c, err := r.Cookie("session")
//	if err != nil {
//		return "", ErrUnauthenticated
//	}
//	sum := sha256.Sum256([]byte(c.Value))
//	var id string
//	err = s.db.QueryRowContext(r.Context(),
//		`SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now()`, sum[:]).Scan(&id)
//	if err != nil {
//		return "", ErrUnauthenticated
//	}
//	return store.UserID(id), nil
// }
//
// Routes to add (each a small handler in server/):
//   POST /api/auth/start      body {email}        -> emails a one-time link
//   GET  /api/auth/callback   ?token=...          -> creates the session cookie
//   POST /api/auth/logout                         -> deletes the session row, clears the cookie
//   GET  /api/me                                  -> {id, email} or 401 (what the web header shows)
