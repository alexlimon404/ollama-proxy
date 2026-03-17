package proxy

import (
	"sync/atomic"

	"ollama-proxy/database/model"
)

// Balancer holds the list of active Ollama services and picks one per request
// using atomic round-robin — safe for concurrent use without locks.
type Balancer struct {
	services []*model.OllamaService
	counter  atomic.Uint64
}

func NewBalancer(services []*model.OllamaService) *Balancer {
	return &Balancer{services: services}
}

// Pick returns the next service (round-robin). Returns nil if no services available.
func (b *Balancer) Pick() *model.OllamaService {
	if len(b.services) == 0 {
		return nil
	}
	idx := b.counter.Add(1) - 1
	return b.services[idx%uint64(len(b.services))]
}

// Len returns the number of services registered in the balancer.
func (b *Balancer) Len() int {
	return len(b.services)
}
