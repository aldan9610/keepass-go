package autotype

import "time"

// NoopExecutor swallows every action; used by tests and as the reference
// implementation for platforms without keyboard injection.
type NoopExecutor struct{}

func (NoopExecutor) Text(string) error { return nil }
func (NoopExecutor) Key(string) error  { return nil }
func (NoopExecutor) Delay(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

// NewNoopExecutor returns an executor that does nothing.
func NewNoopExecutor() Executor { return NoopExecutor{} }
