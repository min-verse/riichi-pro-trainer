package engine

import "testing"

// go test -run XXX -bench GenerateBatch: compares the worker pool with a
// single worker, to confirm the goroutines actually pay off.
func BenchmarkGenerateBatch10000(b *testing.B) {
	for range b.N {
		if _, err := GenerateBatch(10000, 1, 0, GenOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateBatch10000OneWorker(b *testing.B) {
	for range b.N {
		if _, err := GenerateBatch(10000, 1, 1, GenOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}
