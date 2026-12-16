package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// Open builds the store named by the PROGRESS_STORE setting. It returns
// (nil, nil) for "off": the server then keeps no progress and the web app
// falls back to the browser's own storage.
//
//	off     (default) nothing is stored on the server
//	memory  in the server process; lost when it restarts
//	file    one JSON file, ephemeral inside Docker (path: PROGRESS_FILE)
//
// "postgres" and "hosted" are reserved for the stubs in postgres_stub.go and
// hosted_stub.go. Choosing them today is an error that says so, not a silent
// fall-back, so nobody believes data is being kept when it is not.
func Open(kind, filePath string) (Store, error) {
	switch kind {
	case "", "off":
		return nil, nil
	case "memory":
		return NewMemory(), nil
	case "file":
		if filePath == "" {
			filePath = filepath.Join(os.TempDir(), "riichi-pro-trainer-progress.json")
		}
		return NewFile(filePath)
	case "postgres", "hosted":
		return nil, fmt.Errorf("PROGRESS_STORE=%s is not implemented yet: see api/store/%s_stub.go and docs/STORAGE.md", kind, kind)
	}
	return nil, fmt.Errorf("unknown PROGRESS_STORE %q (use off, memory, or file)", kind)
}
