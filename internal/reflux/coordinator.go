package reflux

import (
	"errors"
	"github.com/wyw14/cry-146/internal/model"
	"sync"
)

type Coordinator struct {
	mu       sync.Mutex
	capacity float64
	used     float64
	states   map[string]*State
}

func NewCoordinator(capacity float64) *Coordinator {
	return &Coordinator{capacity: capacity, states: make(map[string]*State)}
}

func (c *Coordinator) Register(name string, state *State) {
	c.mu.Lock()
	c.states[name] = state
	c.mu.Unlock()
}

// Acquire grants a reflux pump lease to a single tower. The capacity check
// and the used-account update happen under the coordinator mutex so that two
// towers requesting the shared standby pump concurrently cannot both pass the
// bound and oversubscribe the pump. A tower whose request is not approved
// receives an error and never has a lease installed, so its inlet valve
// (gated by utility.CanOpen on an active lease) cannot open.
func (c *Coordinator) Acquire(name string, amount float64, fence uint64) (model.Lease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if amount <= 0 || c.used+amount > c.capacity {
		return model.Lease{}, errors.New("reflux capacity unavailable")
	}
	c.used += amount
	lease := model.Lease{ID: model.NewCampaign(name).ID, Owner: name, Capacity: amount, Fence: fence, Active: true}
	if state := c.states[name]; state != nil {
		state.SetLease(lease)
	}
	return lease, nil
}

func (c *Coordinator) Release(lease model.Lease) {
	c.mu.Lock()
	if lease.Active {
		c.used -= lease.Capacity
	}
	c.mu.Unlock()
}

// Used reports total capacity currently held by active reflux leases. It
// takes the coordinator mutex so a concurrent caller never observes a torn or
// in-flight update.
func (c *Coordinator) Used() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}
