package server

import (
	"iter"
	"sync"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// item is one entry of the send queue.
type item struct {
	line  string                // a formatted line, CRLF included
	batch iter.Seq[irc.Message] // or messages pulled as the writer drains
	flush bool                  // or the end: close after the items before
}

// sendQueue holds the lines waiting to be written, limited in bytes.
type sendQueue struct {
	mu    sync.Mutex
	items []item
	bytes int
	limit int

	// signals the writer that there is something to write
	wake chan struct{}
}

// newSendQueue returns a sendQueue with the given byte limit.
func newSendQueue(limit int) *sendQueue {
	return &sendQueue{limit: limit, wake: make(chan struct{}, 1)}
}

// push queues a line, or fails if it would exceed the byte limit.
func (q *sendQueue) push(line string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	// check the limit before adding the line
	if q.bytes+len(line) > q.limit {
		return errSendQueueFull
	}

	q.bytes += len(line)
	q.add(item{line: line})
	return nil
}

// pushBatch queues messages that do not count against the limit.
func (q *sendQueue) pushBatch(batch iter.Seq[irc.Message]) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.add(item{batch: batch})
}

// pushFlush queues the end of the stream.
func (q *sendQueue) pushFlush() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.add(item{flush: true})
}

// add appends an item and wakes the writer. Caller must hold q.mu.
func (q *sendQueue) add(it item) {
	q.items = append(q.items, it)
	select {
	case q.wake <- struct{}{}:
	default: // already signaled
	}
}

// pop waits for the next item. ok is false once done is closed.
func (q *sendQueue) pop(done <-chan struct{}) (it item, ok bool) {
	for {
		q.mu.Lock()

		// return the next item if there is one
		if len(q.items) > 0 {
			it = q.items[0]
			q.items[0] = item{} // let the GC free it
			q.items = q.items[1:]
			q.bytes -= len(it.line)
			q.mu.Unlock()
			return it, true
		}
		q.mu.Unlock()

		select {
		case <-done:
			return item{}, false
		case <-q.wake:
		}
	}
}
