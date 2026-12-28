package installed

import "sync"

// Coordinator records results in callback completion order.
type Coordinator struct {
	mu     sync.Mutex
	values []string
}

func NewCoordinator() *Coordinator { return &Coordinator{values: []string{}} }
func (c *Coordinator) Complete(v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values = append(c.values, v)
}
func (c *Coordinator) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := make([]string, len(c.values))
	copy(v, c.values)
	return v
}
func CompleteOnce(fn func()) func() { var once sync.Once; return func() { once.Do(fn) } }
