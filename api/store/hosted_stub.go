package store

// STUB (all commented out): hosted free-tier storage, reached over HTTPS.
//
// Several hosted services offer a database or key-value store with a REST
// interface and an API key. The same Store interface covers them: this file
// sketches a generic one. Which provider, and whether its free tier fits, is
// decided in step R16 (docs/RUN-AND-DEPLOY.md checks current free-tier terms); nothing
// here assumes a particular one.
//
// To switch it on: uncomment, add `case "hosted": return NewHosted(...)` in
// open.go, and set PROGRESS_STORE=hosted, HOSTED_URL and HOSTED_KEY. Keep the
// key in the host's secret settings, never in the repository or the web app.
//
// Design notes:
//   - One record per user, keyed by user id, value = the progress JSON.
//   - Use a short client timeout; free tiers can be slow to wake up.
//   - Treat HTTP 404 as ErrNotFound, 413/422 as ErrInvalid, anything else as a
//     plain error (the handler turns it into a 502 so the web app falls back
//     to browser storage).
//
// import (
//	"bytes"
//	"context"
//	"fmt"
//	"io"
//	"net/http"
//	"net/url"
//	"time"
// )
//
// type Hosted struct {
//	base   string // e.g. https://<project>.example-host.com/rest/v1/progress
//	key    string
//	client *http.Client
// }
//
// func NewHosted(base, key string) *Hosted {
//	return &Hosted{base: base, key: key, client: &http.Client{Timeout: 5 * time.Second}}
// }
//
// func (h *Hosted) Kind() string { return "hosted" }
//
// func (h *Hosted) do(ctx context.Context, method string, u UserID, body []byte) (*http.Response, error) {
//	req, err := http.NewRequestWithContext(ctx, method, h.base+"/"+url.PathEscape(string(u)), bytes.NewReader(body))
//	if err != nil {
//		return nil, err
//	}
//	req.Header.Set("Authorization", "Bearer "+h.key)
//	req.Header.Set("Content-Type", "application/json")
//	return h.client.Do(req)
// }
//
// func (h *Hosted) Load(ctx context.Context, u UserID) (Progress, error) {
//	resp, err := h.do(ctx, http.MethodGet, u, nil)
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//	switch {
//	case resp.StatusCode == http.StatusNotFound:
//		return nil, ErrNotFound
//	case resp.StatusCode != http.StatusOK:
//		return nil, fmt.Errorf("hosted store: %s", resp.Status)
//	}
//	return io.ReadAll(io.LimitReader(resp.Body, MaxProgressBytes+1))
// }
//
// func (h *Hosted) Save(ctx context.Context, u UserID, p Progress) error {
//	if err := Validate(u, p); err != nil {
//		return err
//	}
//	resp, err := h.do(ctx, http.MethodPut, u, p)
//	if err != nil {
//		return err
//	}
//	defer resp.Body.Close()
//	if resp.StatusCode/100 != 2 {
//		return fmt.Errorf("hosted store: %s", resp.Status)
//	}
//	return nil
// }
//
// func (h *Hosted) Delete(ctx context.Context, u UserID) error {
//	resp, err := h.do(ctx, http.MethodDelete, u, nil)
//	if err != nil {
//		return err
//	}
//	resp.Body.Close()
//	return nil
// }
