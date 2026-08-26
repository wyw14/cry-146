package feed

import (
	"context"
	"sync"
	"testing"

	"github.com/wyw14/cry-146/internal/model"
)

func TestSwitchClosesPreviousRoute(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Current.Prepare("A")
	if err := coordinator.Current.Activate(); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.Switch(context.Background(), "B", model.NewCampaign("grade")); err != nil {
		t.Fatal(err)
	}
	if !coordinator.Previous.Isolated() {
		t.Fatal("previous route remains active")
	}
	if !coordinator.Current.Open {
		t.Fatal("new route is closed")
	}
}

// TestSwitchIsolatesOldBeforeNewOpens guards the column-bottoms upset: the new
// branch must not energize until the old source is isolated and its flow has
// reached zero. The observer records state at each stage so the order can be
// asserted.
func TestSwitchIsolatesOldBeforeNewOpens(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Current.Prepare("A")
	if err := coordinator.Current.Activate(); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	stages := make([]Transition, 0, 2)
	coordinator.Observe = func(value Transition) {
		mu.Lock()
		defer mu.Unlock()
		stages = append(stages, value)
	}

	if err := coordinator.Switch(context.Background(), "B", model.NewCampaign("grade")); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(stages) != 2 {
		t.Fatalf("expected two transition stages, got %d: %+v", len(stages), stages)
	}
	if stages[0].Stage != "old-isolated" {
		t.Fatalf("first stage must be old-isolated, got %q", stages[0].Stage)
	}
	if stages[1].Stage != "new-active" {
		t.Fatalf("second stage must be new-active, got %q", stages[1].Stage)
	}
	// When the old source is isolated, its flow must already be zero and the
	// new branch must still be closed.
	if stages[0].OldFlow != 0 {
		t.Fatalf("old flow must be zero before new valve opens, got %f", stages[0].OldFlow)
	}
	if stages[0].OldOpen {
		t.Fatal("old valve must be closed before new valve opens")
	}
	if !stages[1].NewOpen {
		t.Fatal("new valve must be open after switch completes")
	}
	if stages[1].OldFlow != 0 {
		t.Fatalf("old flow must remain zero when new valve opens, got %f", stages[1].OldFlow)
	}
}

// TestSwitchDoesNotEnergizeNewWhenOldFailsIsolation confirms that if the old
// source cannot be isolated (here: the close context is cancelled), the new
// branch is never connected and the running feed path is preserved.
func TestSwitchDoesNotEnergizeNewWhenOldFailsIsolation(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Current.Prepare("A")
	if err := coordinator.Current.Activate(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // force Close to report a cancelled context

	err := coordinator.Switch(ctx, "B", model.NewCampaign("grade"))
	if err == nil {
		t.Fatal("expected error when old source cannot be isolated")
	}
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	// The new source must not have been connected.
	if coordinator.Current.Source != "A" {
		t.Fatalf("current source must remain A, got %q", coordinator.Current.Source)
	}
	if !coordinator.Current.Open {
		t.Fatal("original route must remain energized when switch is rejected")
	}
	if coordinator.Current.Flow != 1 {
		t.Fatalf("original route flow must remain at 1, got %f", coordinator.Current.Flow)
	}
	if coordinator.Previous != nil && coordinator.Previous.Source == "B" {
		t.Fatal("previous must not be advanced to the rejected new source")
	}
}
