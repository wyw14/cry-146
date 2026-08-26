package product

import (
	"testing"
	"github.com/google/uuid"
	"github.com/wyw14/cry-146/internal/analyzer"
	"github.com/wyw14/cry-146/internal/campaign"
	"github.com/wyw14/cry-146/internal/journal"
	"github.com/wyw14/cry-146/internal/model"
)

func TestProductRoutingWaitsForDurableCompositionProof(t *testing.T) {
	state := campaign.New("grade-a")
	current := state.Snapshot()
	current.Phase = model.OnSpec
	campaign.Restore(state, current)
	store := journal.New()
	coordinator := NewCoordinator(state, analyzer.New(), store)
	plan := model.ProductPlan{Campaign: current.ID, Revision: current.Revision, Grade: current.Grade, Target: "onspec"}
	proof := model.Proof{ID: uuid.New(), Revision: current.Revision, Source: "chromatograph", Digest: "proof-a", Independent: true, At: 1}
	store.FailNext()
	if err := coordinator.PublishWithProof(plan, proof); err == nil { t.Fatal("expected persistence failure") }
	if coordinator.Route.Opened() { t.Fatal("product route opened before proof became durable") }
	recovered := NewCoordinator(state, analyzer.New(), journal.New())
	if err := recovered.Recover(plan); err == nil { t.Fatal("recovery accepted a route without durable proof") }
	if recovered.Route.Opened() { t.Fatal("recovery opened the product route") }
}
