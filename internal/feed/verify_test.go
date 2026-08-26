package feed

import (
	"context"
	"testing"
	"github.com/wyw14/cry-146/internal/model"
)

func TestFeedSwitchIsolatesOldSourceBeforeNext(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Current.Prepare("tank-a")
	if err := coordinator.Current.Activate(); err != nil { t.Fatal(err) }
	transitions := make([]Transition, 0, 2)
	coordinator.Observe = func(value Transition) { transitions = append(transitions, value) }
	if err := coordinator.Switch(context.Background(), "tank-b", model.NewCampaign("grade-b")); err != nil { t.Fatal(err) }
	if len(transitions) != 2 { t.Fatalf("unexpected transition count: %d", len(transitions)) }
	if transitions[0].Stage != "old-isolated" { t.Fatalf("first transition was %s", transitions[0].Stage) }
	if transitions[0].OldOpen || transitions[0].OldFlow != 0 { t.Fatal("old source was not isolated before the next source opened") }
	if transitions[1].Stage != "new-active" || !transitions[1].NewOpen { t.Fatal("new source did not open after isolation") }
}
