package server

import (
	"sync"
	"time"
)

type verdict int

const (
	accepted verdict = iota
	cooling          // the workload was collected recently or is being collected
	full             // no room: the sender should try again
)

// queue holds the collections to do, at most one per workload in the cooldown.
// It lives in memory: a restart loses what was waiting and forgets the cooldown.
type queue struct {
	jobs     chan alert
	cooldown time.Duration
	now      func() time.Time

	mu     sync.Mutex
	recent map[string]*slot // by workload
	closed bool
}

type slot struct {
	at      time.Time
	pending bool // waiting or being collected
}

func newQueue(size int, cooldown time.Duration, now func() time.Time) *queue {
	return &queue{jobs: make(chan alert, size), cooldown: cooldown, now: now, recent: map[string]*slot{}}
}

func (q *queue) offer(a alert) verdict {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return full
	}
	now := q.now()
	for k, s := range q.recent {
		if !s.pending && now.Sub(s.at) >= q.cooldown {
			delete(q.recent, k)
		}
	}
	key := a.target.workload()
	if _, ok := q.recent[key]; ok {
		return cooling
	}
	select {
	case q.jobs <- a:
		q.recent[key] = &slot{at: now, pending: true}
		return accepted
	default:
		return full
	}
}

// done ends a collection. A failed one releases the workload, so the next
// notification of the same alert tries again.
func (q *queue) done(a alert, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := a.target.workload()
	if !ok {
		delete(q.recent, key)
		return
	}
	if s := q.recent[key]; s != nil {
		s.at, s.pending = q.now(), false
	}
}

// close refuses new collections and returns how many were still waiting.
func (q *queue) close() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	n := 0
	for {
		select {
		case <-q.jobs:
			n++
		default:
			return n
		}
	}
}
