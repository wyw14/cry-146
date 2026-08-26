package product

import (
	"testing"

	"github.com/wyw14/cry-146/internal/analyzer"
	"github.com/wyw14/cry-146/internal/campaign"
	"github.com/wyw14/cry-146/internal/journal"
	"github.com/wyw14/cry-146/internal/model"
)

func onSpecCampaign() model.Campaign {
	c := model.NewCampaign("grade-a")
	c.Phase = model.OnSpec
	c.Epoch = 4
	c.Fencing = 2
	return c
}

func onSpecState() *campaign.State {
	s := campaign.New("grade-a")
	campaign.Restore(s, onSpecCampaign())
	return s
}

func completeAnalyzer(rev model.Campaign) (*analyzer.State, model.Proof) {
	a := analyzer.New()
	a.BindFeed(rev.Revision)
	// Default window needs 3 valid samples in order with gaps <= maxGap.
	for i := int64(1); i <= 3; i++ {
		_ = a.Add(model.Sample{FeedRevision: rev.Revision, Calibration: a.Calibration(), Component: "top", Value: 0.99, At: i, Valid: true})
	}
	proof, _ := a.Proof(rev.Revision)
	return a, proof
}

// TestPublishWithProofPersistsBeforeOpening ensures the side-line stays closed
// when the durable proof write fails. Previously PublishWithProof opened the
// route first and persisted second, so a short write left a routed product
// with no durable proof -- the composition checksum mismatch after restart.
func TestPublishWithProofPersistsBeforeOpening(t *testing.T) {
	state := onSpecState()
	camp := state.Snapshot()
	a, proof := completeAnalyzer(camp)
	store := journal.New()
	store.FailNext() // next Append (PersistProof) will short-write

	coordinator := NewCoordinator(state, a, store)
	plan := model.ProductPlan{Campaign: camp.ID, Revision: camp.Revision, Grade: camp.Grade, Target: "tank-A"}

	if err := coordinator.PublishWithProof(plan, proof); err == nil {
		t.Fatal("expected persistence failure to reject publish")
	}
	if coordinator.Route.Opened() {
		t.Fatal("side-line opened before durable proof persisted")
	}
}

// TestPublishWithProofOpensRouteAfterPersist confirms the route opens only
// after the durable proof has been written successfully.
func TestPublishWithProofOpensRouteAfterPersist(t *testing.T) {
	state := onSpecState()
	camp := state.Snapshot()
	a, proof := completeAnalyzer(camp)
	store := journal.New()

	coordinator := NewCoordinator(state, a, store)
	plan := model.ProductPlan{Campaign: camp.ID, Revision: camp.Revision, Grade: camp.Grade, Target: "tank-A"}

	if err := coordinator.PublishWithProof(plan, proof); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !coordinator.Route.Opened() {
		t.Fatal("side-line should be open after durable proof persisted")
	}
	if err := journal.RequireProof(store, camp.Revision.String()); err != nil {
		t.Fatalf("durable proof missing after publish: %v", err)
	}
}

// TestRecoverRejectsWithoutDurableProof ensures recovery cannot re-open the
// side-line merely because the campaign is on-spec. A matching durable proof
// must exist first, otherwise a restart routes a product with a mismatched
// composition trace.
func TestRecoverRejectsWithoutDurableProof(t *testing.T) {
	state := onSpecState()
	camp := state.Snapshot()
	a, _ := completeAnalyzer(camp)
	store := journal.New()

	coordinator := NewCoordinator(state, a, store)
	plan := model.ProductPlan{Campaign: camp.ID, Revision: camp.Revision, Grade: camp.Grade, Target: "tank-A"}

	if err := coordinator.Recover(plan); err == nil {
		t.Fatal("expected recovery to reject without durable proof")
	}
	if coordinator.Route.Opened() {
		t.Fatal("recovery opened side-line without durable proof")
	}
}

// TestRecoverOpensRouteWhenDurableProofExists confirms recovery proceeds once a
// matching durable proof is present for the revision.
func TestRecoverOpensRouteWhenDurableProofExists(t *testing.T) {
	state := onSpecState()
	camp := state.Snapshot()
	a, proof := completeAnalyzer(camp)
	store := journal.New()
	if err := journal.PersistProof(store, proof, camp); err != nil {
		t.Fatalf("seed durable proof: %v", err)
	}

	coordinator := NewCoordinator(state, a, store)
	plan := model.ProductPlan{Campaign: camp.ID, Revision: camp.Revision, Grade: camp.Grade, Target: "tank-A"}

	if err := coordinator.Recover(plan); err != nil {
		t.Fatalf("unexpected recovery error: %v", err)
	}
	if !coordinator.Route.Opened() {
		t.Fatal("recovery should open side-line when durable proof exists")
	}
}

// TestRecoverRejectsStaleProof ensures RequireProof no longer accepts a durable
// proof event belonging to a different revision (the cause of the checksum
// mismatch).
func TestRecoverRejectsStaleProof(t *testing.T) {
	state := onSpecState()
	camp := state.Snapshot()
	a, proof := completeAnalyzer(camp)
	store := journal.New()
	// Persist a proof for an older revision only.
	older := camp
	older.Revision = [16]byte{1, 2, 3}
	olderProof := proof
	olderProof.Revision = older.Revision
	if err := journal.PersistProof(store, olderProof, older); err != nil {
		t.Fatalf("seed stale proof: %v", err)
	}

	coordinator := NewCoordinator(state, a, store)
	plan := model.ProductPlan{Campaign: camp.ID, Revision: camp.Revision, Grade: camp.Grade, Target: "tank-A"}

	if err := coordinator.Recover(plan); err == nil {
		t.Fatal("expected recovery to reject stale durable proof")
	}
	if coordinator.Route.Opened() {
		t.Fatal("recovery opened side-line on a stale proof")
	}
}
