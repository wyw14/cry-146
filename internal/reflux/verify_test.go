package reflux

import (
	"sync"
	"testing"
)

func TestConcurrentColumnsRespectSharedRefluxPumpCapacity(t *testing.T) {
	coordinator := NewCoordinator(1)
	start := make(chan struct{})
	results := make(chan bool, 2)
	var group sync.WaitGroup
	for _, owner := range []string{"column-a", "column-b"} {
		owner := owner
		group.Add(1)
		go func() { defer group.Done(); <-start; _, err := coordinator.Acquire(owner, 0.7, 1); results <- err == nil }()
	}
	close(start)
	group.Wait()
	close(results)
	successes := 0
	for success := range results { if success { successes++ } }
	if successes != 1 { t.Fatalf("expected one lease, got %d", successes) }
	if coordinator.Used() > 1 { t.Fatalf("shared capacity exceeded: %.2f", coordinator.Used()) }
}
