package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	alice UserID = "alice-browser-0001"
	bob   UserID = "bob-browser-000002"
)

func prog(n int) Progress { return Progress(fmt.Sprintf(`{"version":2,"marker":%d}`, n)) }

// runStoreContract is the behavior EVERY Store must have. A new store (the
// database or hosted stubs, once switched on) is tested by adding it to
// TestStoreContract below; no other test needs to change.
func runStoreContract(t *testing.T, s Store) {
	ctx := context.Background()
	if _, err := s.Load(ctx, alice); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty store: want ErrNotFound, got %v", err)
	}
	if err := s.Save(ctx, alice, prog(1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, bob, prog(2)); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Load(ctx, alice); string(got) != string(prog(1)) {
		t.Errorf("alice got %s", got)
	}
	if got, _ := s.Load(ctx, bob); string(got) != string(prog(2)) {
		t.Errorf("bob got %s (users must be kept apart)", got)
	}
	if err := s.Save(ctx, alice, prog(3)); err != nil { // replace
		t.Fatal(err)
	}
	got, _ := s.Load(ctx, alice)
	if string(got) != string(prog(3)) {
		t.Errorf("replace: got %s", got)
	}
	got[0] = 'X' // changing the returned bytes must not change what is stored
	if again, _ := s.Load(ctx, alice); string(again) != string(prog(3)) {
		t.Error("Load returned the store's own bytes, not a copy")
	}
	for name, bad := range map[string]Progress{
		"empty": nil, "not json": Progress("nope"), "no version": Progress(`{"a":1}`),
		"array": Progress(`[1]`), "too big": Progress(`{"version":2,"x":"` + strings.Repeat("a", MaxProgressBytes) + `"}`),
	} {
		if err := s.Save(ctx, alice, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", name, err)
		}
	}
	for _, id := range []UserID{"", "short", "has space in it 123456", "../../etc/passwd-padding", UserID(strings.Repeat("a", 65))} {
		if err := s.Save(ctx, id, prog(1)); !errors.Is(err, ErrInvalid) {
			t.Errorf("id %q: want ErrInvalid, got %v", id, err)
		}
	}
	if got, _ := s.Load(ctx, alice); string(got) != string(prog(3)) {
		t.Error("a rejected save changed the stored progress")
	}
	if err := s.Delete(ctx, alice); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(ctx, alice); !errors.Is(err, ErrNotFound) {
		t.Error("deleted progress still loads")
	}
	if err := s.Delete(ctx, alice); err != nil {
		t.Errorf("deleting nothing must not fail: %v", err)
	}
	if _, err := s.Load(ctx, bob); err != nil {
		t.Error("deleting alice removed bob")
	}
	// Many goroutines saving at once (run with -race).
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.Save(ctx, UserID(fmt.Sprintf("worker-%010d", i)), prog(i))
			_, _ = s.Load(ctx, bob)
		}()
	}
	wg.Wait()
	if got, err := s.Load(ctx, UserID("worker-0000000007")); err != nil || string(got) != string(prog(7)) {
		t.Errorf("concurrent saves: %s %v", got, err)
	}
}

func TestStoreContract(t *testing.T) {
	file, err := NewFile(filepath.Join(t.TempDir(), "p.json"))
	if err != nil {
		t.Fatal(err)
	}
	stores := map[string]Store{"memory": NewMemory(), "file": file, "mock": &Mock{}}
	// To test a new store: stores["postgres"] = <connect to a throw-away database>
	for name, s := range stores {
		t.Run(name, func(t *testing.T) { runStoreContract(t, s) })
	}
}

func TestUserLimit(t *testing.T) {
	m := NewMemory()
	for i := 0; i < MaxUsers; i++ {
		if err := m.Save(context.Background(), UserID(fmt.Sprintf("user-%011d", i)), prog(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Save(context.Background(), "one-too-many-users", prog(0)); !errors.Is(err, ErrFull) {
		t.Errorf("want ErrFull, got %v", err)
	}
	if err := m.Save(context.Background(), "user-00000000000", prog(9)); err != nil {
		t.Errorf("an existing user can still save: %v", err)
	}
}

func TestFilePersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	a, _ := NewFile(path)
	if err := a.Save(context.Background(), alice, prog(5)); err != nil {
		t.Fatal(err)
	}
	b, err := NewFile(path) // a "restart": a new object reading the same file
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b.Load(context.Background(), alice); err != nil || string(got) != string(prog(5)) {
		t.Errorf("after restart: %s %v", got, err)
	}
	// No temporary files left behind.
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".progress-*"))
	if len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}

func TestFileRejectsCorruptFileAndFailedWrites(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{not json"), 0o600)
	if _, err := NewFile(bad); err == nil {
		t.Error("a corrupt file must be an error, not silently replaced")
	}
	// A failed write leaves memory and disk in step.
	f, _ := NewFile(filepath.Join(dir, "gone", "p.json")) // folder does not exist: writes fail
	if err := f.Save(context.Background(), alice, prog(1)); err == nil {
		t.Fatal("expected a write error")
	}
	if _, err := f.Load(context.Background(), alice); !errors.Is(err, ErrNotFound) {
		t.Error("a failed save must not leave the data in memory")
	}
}

func TestOpen(t *testing.T) {
	if s, err := Open("", ""); s != nil || err != nil {
		t.Errorf("default must be off: %v %v", s, err)
	}
	if s, err := Open("memory", ""); err != nil || s.Kind() != "memory" {
		t.Error("memory")
	}
	if s, err := Open("file", filepath.Join(t.TempDir(), "x.json")); err != nil || s.Kind() != "file" {
		t.Error("file")
	}
	for _, k := range []string{"postgres", "hosted", "mongo"} {
		if _, err := Open(k, ""); err == nil {
			t.Errorf("%s must be an error until implemented", k)
		}
	}
}

func TestMockFailsOnDemand(t *testing.T) {
	boom := errors.New("db down")
	m := &Mock{Err: boom}
	if err := m.Save(context.Background(), alice, prog(1)); !errors.Is(err, boom) {
		t.Error("mock did not fail")
	}
	if len(m.Calls) != 1 || m.Calls[0] != "Save" {
		t.Errorf("calls: %v", m.Calls)
	}
}
