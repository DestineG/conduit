package access

import "sync"

// schedule runs on the connection reader before workers can race. Only
// admitted commands hold a slot, bounding the chain by the worker pool.
type payloadOrder struct {
	mu    sync.Mutex
	tails map[string]chan struct{}
}

func (o *payloadOrder) schedule(key string, run func()) func() {
	if key == "" {
		return run
	}
	done := make(chan struct{})
	o.mu.Lock()
	if o.tails == nil {
		o.tails = make(map[string]chan struct{})
	}
	previous := o.tails[key]
	o.tails[key] = done
	o.mu.Unlock()
	return func() {
		if previous != nil {
			<-previous
		}
		defer func() {
			o.mu.Lock()
			if o.tails[key] == done {
				delete(o.tails, key)
			}
			close(done)
			o.mu.Unlock()
		}()
		run()
	}
}
