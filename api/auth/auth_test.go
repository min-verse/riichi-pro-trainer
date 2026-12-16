package auth

import (
	"net/http/httptest"
	"testing"
)

func TestClientID(t *testing.T) {
	var a Authenticator = ClientID{} // compile-time check that it satisfies the interface
	for id, ok := range map[string]bool{
		"": false, "short": false, "browser-aaaaaaaaaaaa": true, "has spaces in the id 1234": false, "a/b/c/d/e/f/g/h/i/j/k/l": false,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		if id != "" {
			r.Header.Set(ClientIDHeader, id)
		}
		u, err := a.UserFromRequest(r)
		if (err == nil) != ok || (ok && string(u) != id) || (!ok && err != ErrUnauthenticated) {
			t.Errorf("id %q: user %q err %v", id, u, err)
		}
	}
}
