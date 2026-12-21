package table

import (
	"os"
	"runtime"
	"testing"
	"time"
)

// maxTestHeap is far above what the tests and benchmarks need.
const maxTestHeap = 4 << 30

// TestMain aborts the run if memory use explodes. A layout bug that loops while
// appending can otherwise exhaust the machine's memory before any test timeout.
func TestMain(m *testing.M) {
	go func() {
		var stats runtime.MemStats
		for range time.Tick(50 * time.Millisecond) {
			runtime.ReadMemStats(&stats)
			if stats.HeapAlloc > maxTestHeap {
				panic("test memory limit exceeded: probably an endless loop")
			}
		}
	}()
	os.Exit(m.Run())
}
