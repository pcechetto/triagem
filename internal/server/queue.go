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
	after    func(time.Duration, func()) // time.AfterFunc, except in tests

	mu      sync.Mutex
	recent  map[string]*slot // by workload
	waiting int              // to be tried again later, outside jobs
	closed  bool
}

type slot struct {
	at      time.Time
	pending bool // waiting or being collected
}

func newQueue(size int, cooldown time.Duration, now func() time.Time) *queue {
	return &queue{jobs: make(chan alert, size), cooldown: cooldown, now: now, recent: map[string]*slot{},
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) }}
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

// again puts a collection back in the queue after a while. Meanwhile its workload
// stays taken, and the workers are free for the other alerts.
func (q *queue) again(a alert, wait time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	q.waiting++
	q.after(wait, func() { q.back(a, wait) })
}

func (q *queue) back(a alert, wait time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	select {
	case q.jobs <- a:
		q.waiting--
	default: // no room now
		q.after(wait, func() { q.back(a, wait) })
	}
}

// close refuses new collections and returns how many were still waiting.
func (q *queue) close() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	n := q.waiting
	for {
		select {
		case <-q.jobs:
			n++
		default:
			return n
		}
	}
}
