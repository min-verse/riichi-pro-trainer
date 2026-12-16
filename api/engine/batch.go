package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
)

// Why goroutines here: every hand is independent and generating one is pure
// CPU work (random shapes, then Score, retried until a yaku appears). A batch
// of thousands of hands therefore splits cleanly across CPU cores with no
// shared state. Each hand i gets its own random source seeded from
// (seed, i), so the result is identical whatever the number of workers or
// the order goroutines happen to run in: batches are reproducible.
//
// Go note: a goroutine is a lightweight thread started with `go f()`. A
// sync.WaitGroup waits for all of them; a buffered channel hands out work.

// handRand is the random source for hand i of a batch.
func handRand(seed uint64, i int) *rand.Rand {
	return rand.New(rand.NewPCG(seed, uint64(i)))
}

// GenerateBatch returns n hands. workers <= 0 means one per CPU.
func GenerateBatch(n int, seed uint64, workers int, opt GenOptions) ([]Hand, error) {
	out := make([]Hand, n)
	errs := make([]error, n)
	forEach(n, workers, func(i int) {
		out[i], errs[i] = GenerateHand(handRand(seed, i), opt)
	})
	return out, errors.Join(errs...) // nil if every hand succeeded
}

// CheckHand re-validates a generated hand independently of how it was made:
// the Win is valid, no tile (indicators included) exceeds four copies, and
// re-scoring gives exactly the stored answer key.
func CheckHand(h Hand, rules Rules) error {
	w := h.Win
	if err := w.Validate(); err != nil {
		return err
	}
	all := w.AllTiles()
	for _, t := range append(append([]Tile{}, w.DoraIndicators...), w.UraIndicators...) {
		all[t]++
	}
	for t, n := range all {
		if n > CopiesPerKind {
			return fmt.Errorf("%d copies of %v counting indicators", n, Tile(t))
		}
	}
	res, err := Score(w, rules)
	if err != nil {
		return err
	}
	if fmt.Sprint(res) != fmt.Sprint(h.Key) {
		return fmt.Errorf("answer key differs on re-score:\n got  %+v\n want %+v", res, h.Key)
	}
	return nil
}

// CheckBatch runs CheckHand over a batch in parallel (same reasoning as
// GenerateBatch) and returns the errors, labeled with the hand index.
func CheckBatch(hands []Hand, rules Rules, workers int) error {
	errs := make([]error, len(hands))
	forEach(len(hands), workers, func(i int) {
		if err := CheckHand(hands[i], rules); err != nil {
			errs[i] = fmt.Errorf("hand %d (%v): %w", i, hands[i], err)
		}
	})
	return errors.Join(errs...)
}

// forEach calls f(0..n-1) on a pool of worker goroutines. Each index is
// handled by exactly one worker, so f may write to slot i of a slice
// without locking.
func forEach(n, workers int, f func(i int)) {
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	jobs := make(chan int, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs { // receives until the channel is closed
				f(i)
			}
		}()
	}
	for i := range n {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}
