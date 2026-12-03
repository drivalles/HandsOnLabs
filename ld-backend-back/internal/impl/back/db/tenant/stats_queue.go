package ldtenant

import (
	"fmt"
	"log/slog"
	"sync"
)

const (
	// didStatsQueueSize is how many DIDs can wait for their call stats
	// update.
	didStatsQueueSize = 1000
	// contactStatsQueueSize is how many contacts can wait for their call
	// stats update; an import of the calls queues many.
	contactStatsQueueSize = 10000
)

// statsQueue processes the stats updates of the keys one at a time in the
// background; a key already waiting is not queued again.
type statsQueue struct {
	name    string
	mu      sync.Mutex
	pending map[string]bool
	ch      chan string
	wg      sync.WaitGroup
	process func(key string)
}

func newStatsQueue(name string, size int, process func(key string)) *statsQueue {
	return &statsQueue{
		name:    name,
		pending: make(map[string]bool),
		ch:      make(chan string, size),
		process: process,
	}
}

// start runs the goroutine processing the queued keys.
func (q *statsQueue) start() {
	go q.run()
}

func (q *statsQueue) run() {
	for key := range q.ch {
		// a request arriving while the key is processed queues it again, as
		// it may come from a change this update does not see
		q.mu.Lock()
		delete(q.pending, key)
		q.mu.Unlock()
		q.process(key)
		q.wg.Done()
	}
}

// enqueue queues the update of the key, unless it is already waiting; it
// never blocks, the update is dropped when the queue is full.
func (q *statsQueue) enqueue(key string) {
	q.mu.Lock()
	if q.pending[key] {
		q.mu.Unlock()
		return
	}
	q.pending[key] = true
	q.wg.Add(1)
	q.mu.Unlock()

	select {
	case q.ch <- key:
	default:
		q.mu.Lock()
		delete(q.pending, key)
		q.mu.Unlock()
		q.wg.Done()
		slog.Warn(fmt.Sprintf("%s queue is full, dropping the update of %s", q.name, key), "module", "impl/back/db/tenant")
	}
}

// wait waits until the queued updates are processed.
func (q *statsQueue) wait() {
	q.wg.Wait()
}
