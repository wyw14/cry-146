package reflux

import (
	"sync"
	"testing"

	"github.com/wyw14/cry-146/internal/model"
	"github.com/wyw14/cry-146/internal/utility"
)

func TestCoordinatorBoundsSequentialCapacity(t *testing.T) {
	coordinator := NewCoordinator(1)
	if _, err := coordinator.Acquire("T-101", 0.7, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Acquire("T-102", 0.7, 1); err == nil {
		t.Fatal("second allocation exceeded capacity")
	}
	if coordinator.Used() > 1 {
		t.Fatalf("capacity exceeded: %f", coordinator.Used())
	}
}

type acquireOutcome struct {
	lease model.Lease
	err   error
}

// TestCoordinatorBoundsConcurrentCapacity reproduces the field incident: the
// primary (T-101) and secondary (T-102) towers request the shared standby
// reflux pump at the same instant. Both requests together exceed pump
// capacity, so only one may be granted; the total of active leases must stay
// within the bound regardless of goroutine interleaving.
func TestCoordinatorBoundsConcurrentCapacity(t *testing.T) {
	coordinator := NewCoordinator(1)
	coordinator.Register("T-101", New())
	coordinator.Register("T-102", New())

	towers := []string{"T-101", "T-102"}
	results := make([]acquireOutcome, len(towers))
	var wg sync.WaitGroup
	wg.Add(len(towers))
	// A barrier makes the two requests land as close to "simultaneously" as
	// possible; the lock in Acquire is what bounds them, not the timing.
	start := make(chan struct{})
	for i, tower := range towers {
		i, tower := i, tower
		go func() {
			defer wg.Done()
			<-start
			lease, err := coordinator.Acquire(tower, 0.7, 1)
			results[i] = acquireOutcome{lease: lease, err: err}
		}()
	}
	close(start)
	wg.Wait()

	granted := 0
	owners := make(map[string]bool, len(results))
	for _, r := range results {
		if r.err == nil && r.lease.Active {
			granted++
			owners[r.lease.Owner] = true
		}
	}
	if granted != 1 {
		t.Fatalf("expected exactly one tower granted, got %d", granted)
	}
	if used := coordinator.Used(); used > coordinator.capacity+1e-9 {
		t.Fatalf("shared pump capacity exceeded: %f > %f", used, coordinator.capacity)
	}

	// An unapproved tower must not have a lease installed on its state, so its
	// inlet valve (gated by utility.CanOpen on an active lease) cannot open.
	for _, tower := range towers {
		snapshot := coordinator.states[tower].Snapshot()
		approved := owners[tower]
		if utility.CanOpen(snapshot.Lease, tower) && !approved {
			t.Fatalf("%s inlet valve open without an approved lease", tower)
		}
		if !approved && snapshot.Lease.Active {
			t.Fatalf("%s has an active lease despite being refused a pump", tower)
		}
	}
}
