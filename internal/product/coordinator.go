package product

import (
	"errors"
	"github.com/wyw14/cry-146/internal/analyzer"
	"github.com/wyw14/cry-146/internal/campaign"
	"github.com/wyw14/cry-146/internal/journal"
	"github.com/wyw14/cry-146/internal/model"
)

type Coordinator struct {
	Route    *Route
	Campaign *campaign.State
	Analyzer *analyzer.State
	Journal  *journal.Store
	proof    model.Proof
}

func NewCoordinator(c *campaign.State, a *analyzer.State, j *journal.Store) *Coordinator {
	return &Coordinator{Route: &Route{}, Campaign: c, Analyzer: a, Journal: j}
}

func (c *Coordinator) Publish(plan model.ProductPlan) error {
	if plan.Campaign != c.Campaign.Snapshot().ID {
		return errors.New("campaign mismatch")
	}
	proof, ok := c.Analyzer.Proof(plan.Revision)
	if !ok {
		return errors.New("composition proof incomplete")
	}
	if err := journal.PersistProof(c.Journal, proof, c.Campaign.Snapshot()); err != nil {
		return err
	}
	c.proof = proof
	return c.Route.Open(plan)
}

func (c *Coordinator) Recover(plan model.ProductPlan) error {
	// Recovery may not re-open the side-line unless the composition proof for
	// this revision is durably persisted. Being on-spec does not waive the
	// durable proof requirement: a restart that re-opens a route without a
	// matching proof produces a checksum mismatch in the composition trace.
	if err := journal.RequireProof(c.Journal, plan.Revision.String()); err != nil {
		return err
	}
	if !campaign.CanRoute(c.Campaign.Snapshot()) {
		return errors.New("campaign is not routable during recovery")
	}
	return c.Route.Open(plan)
}

func (c *Coordinator) PublishWithProof(plan model.ProductPlan, proof model.Proof) error {
	if plan.Campaign != c.Campaign.Snapshot().ID {
		return errors.New("campaign mismatch")
	}
	if proof.Revision != plan.Revision || proof.Digest == "" {
		return errors.New("proof does not match product revision")
	}
	// Persist the composition proof before opening the side-line. If the
	// durable write fails the route must stay closed so recovery cannot
	// route a product whose proof was never reliably persisted.
	if err := journal.PersistProof(c.Journal, proof, c.Campaign.Snapshot()); err != nil {
		return err
	}
	c.proof = proof
	return c.Route.Open(plan)
}

func (c *Coordinator) Proof() model.Proof { return c.proof }
