package feed

import (
	"context"
	"errors"
	"github.com/wyw14/cry-146/internal/model"
)

type Transition struct {
	Stage     string
	OldSource string
	OldOpen   bool
	OldFlow   float64
	NewSource string
	NewOpen   bool
}

type Coordinator struct {
	Current  *Route
	Previous *Route
	Observe  func(Transition)
}

func NewCoordinator() *Coordinator { return &Coordinator{Current: &Route{}, Previous: &Route{}} }

func (c *Coordinator) Switch(ctx context.Context, source string, campaign model.Campaign) error {
	old := c.Current
	// Isolate the old source and confirm flow is zero before energizing the
	// next branch. Energizing the new valve while the old branch still carries
	// flow cross-contaminates the feed and upsets the column bottoms, so the
	// old branch must be closed and verified first.
	if old.Source != "" {
		if err := old.Close(ctx); err != nil {
			return err
		}
		if !old.Isolated() {
			return errors.New("old feed source is not isolated")
		}
		c.emit("old-isolated", old, nil)
	}
	c.Current = &Route{}
	c.Current.Prepare(source)
	if err := c.Current.Activate(); err != nil {
		// Roll back to the isolated old route so the coordinator never reports
		// a half-energized feed path.
		c.Current = old
		return err
	}
	c.emit("new-active", old, c.Current)
	c.Previous = old
	return nil
}

func (c *Coordinator) emit(stage string, old, next *Route) {
	if c.Observe == nil {
		return
	}
	value := Transition{Stage: stage}
	if old != nil {
		value.OldSource = old.Source
		value.OldOpen = old.Open
		value.OldFlow = old.Flow
	}
	if next != nil {
		value.NewSource = next.Source
		value.NewOpen = next.Open
	}
	c.Observe(value)
}

func (c *Coordinator) SafeSwitch(ctx context.Context, source string, campaign model.Campaign) error {
	if c.Current.Source != "" && !c.Current.Isolated() {
		return errors.New("old source is not isolated")
	}
	return c.Switch(ctx, source, campaign)
}
