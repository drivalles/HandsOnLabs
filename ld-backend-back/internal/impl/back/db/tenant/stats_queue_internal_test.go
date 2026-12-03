package ldtenant

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatsQueue(t *testing.T) {
	newQueue := func(size int) (*statsQueue, func() []string) {
		var mu sync.Mutex
		var processed []string
		q := newStatsQueue("test", size, func(key string) {
			mu.Lock()
			defer mu.Unlock()
			processed = append(processed, key)
		})
		return q, func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), processed...)
		}
	}

	t.Run("a key already waiting is not queued again", func(t *testing.T) {
		q, processed := newQueue(10)
		q.enqueue("a")
		q.enqueue("a")
		q.enqueue("b")
		q.enqueue("a")
		assert.Len(t, q.ch, 2)

		q.start()
		q.wait()
		assert.Equal(t, []string{"a", "b"}, processed())
	})

	t.Run("a processed key is queued again", func(t *testing.T) {
		q, processed := newQueue(10)
		q.start()
		q.enqueue("a")
		q.wait()
		q.enqueue("a")
		q.wait()
		assert.Equal(t, []string{"a", "a"}, processed())
	})

	t.Run("a full queue drops the update without blocking", func(t *testing.T) {
		q, processed := newQueue(1)
		q.enqueue("a")
		q.enqueue("b")
		assert.Len(t, q.ch, 1)

		q.start()
		q.wait()
		assert.Equal(t, []string{"a"}, processed())

		q.enqueue("b")
		q.wait()
		assert.Equal(t, []string{"a", "b"}, processed(), "the dropped key can be queued later")
	})
}
