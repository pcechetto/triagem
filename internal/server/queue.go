package server

import (
	"slices"
	"sync"
	"time"
)

type verdict int

const (
	accepted verdict = iota
	cooling          // the workload was collected recently, or its target is being collected
	held             // another target of the workload is being collected
	grouped          // the alert is already in the package of a lost node
	full             // no room: the sender should try again
)

const (
	// otherAlertAfter is how long after a package another alert of the same workload
	// is collected: the ones that fire together have one package.
	otherAlertAfter = 5 * time.Minute
	// arrivalSlack is for an alert that does not say when it started.
	arrivalSlack = time.Minute
)

// queue holds the collections to do, at most one per workload at a time.
// It lives in memory: a restart loses what was waiting and forgets the cooldown.
type queue struct {
	jobs     chan alert
	cooldown time.Duration
	now      func() time.Time
	after    func(time.Duration, func()) // time.AfterFunc, except in tests

	mu      sync.Mutex
	recent  map[string]*slot       // by workload
	grouped map[firingID]time.Time // alerts in the package of a lost node
	waiting int                    // to be collected later, outside jobs
	held    int                    // in the slots
	closed  bool
}

// slot is a workload that is being collected or was collected recently.
type slot struct {
	pending bool            // waiting or being collected
	target  Target          // of that collection
	held    []alert         // about other targets, until that collection ends
	at      time.Time       // of the last package; zero: none
	alerts  map[string]bool // names of the alerts that the packages answered
}

// firingID identifies an alert while it keeps firing.
type firingID struct {
	target Target
	alert  string
	starts int64
}

func newQueue(size int, cooldown time.Duration, now func() time.Time) *queue {
	return &queue{jobs: make(chan alert, size), cooldown: cooldown, now: now, recent: map[string]*slot{}, grouped: map[firingID]time.Time{},
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) }}
}

// expire forgets what is older than the cooldown.
func (q *queue) expire() {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for k, s := range q.recent {
		if !s.pending && now.Sub(s.at) >= q.cooldown {
			delete(q.recent, k)
		}
	}
	for k, at := range q.grouped {
		if now.Sub(at) >= max(q.cooldown, minNodeCooldown) {
			delete(q.grouped, k)
		}
	}
}

// offer decides what to do with an alert. When it is accepted, it also tells how long
// the collection waits.
func (q *queue) offer(a alert) (verdict, time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return full, 0
	}
	if id, ok := a.firingID(); ok && !q.grouped[id].IsZero() {
		return grouped, 0
	}
	key := a.target.workload()
	if s := q.recent[key]; s != nil && s.pending {
		return q.hold(s, a), 0
	}
	wait, ok := q.due(q.recent[key], a)
	if !ok {
		return cooling, 0
	}
	if !q.start(key, a, wait) {
		return full, 0
	}
	return accepted, wait
}

// hold keeps an alert about another target of a workload that is being collected. That
// collection may have nothing to say about it: the pod of a lost node goes into the
// package of the node, and the one that replaces it fails for another reason.
func (q *queue) hold(s *slot, a alert) verdict {
	if a.target == s.target || slices.ContainsFunc(s.held, func(h alert) bool { return h.target == a.target }) {
		return cooling
	}
	if q.held >= cap(q.jobs) {
		return full
	}
	s.held = append(s.held, a)
	q.held++
	return held
}

// due tells whether an alert needs a collection, and how long that has to wait. Within
// the cooldown, only an alert with another name that started after the package does.
func (q *queue) due(s *slot, a alert) (time.Duration, bool) {
	if s == nil {
		return 0, true
	}
	if a.trigger.Alert == "" || s.alerts[a.trigger.Alert] {
		return 0, false
	}
	if st := a.trigger.StartsAt; st != nil && !st.After(s.at) || st == nil && a.trigger.ReceivedAt.Sub(s.at) < arrivalSlack {
		return 0, false
	}
	return max(0, s.at.Add(min(otherAlertAfter, q.cooldown)).Sub(q.now())), true
}

// start takes the workload and puts the alert in the queue, now or after a while. It
// returns false if there is no room now.
func (q *queue) start(key string, a alert, wait time.Duration) bool {
	if wait > 0 {
		q.later(a, wait)
	} else {
		select {
		case q.jobs <- a:
		default:
			return false
		}
	}
	if q.recent[key] == nil {
		q.recent[key] = &slot{alerts: map[string]bool{}}
	}
	q.recent[key].pending, q.recent[key].target = true, a.target
	return true
}

// done ends a collection. With a package, the workload enters the cooldown and the
// package answers the alerts that were held. Without one, the workload is as before,
// so the next notification of the same alert tries again; the first alert held that
// needs a collection starts now, and is returned. If the collection was given up, none
// starts, and the alerts held that needed one are returned as dropped.
func (q *queue) done(a alert, r result) (next *alert, dropped []alert) {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := a.target.workload()
	s := q.recent[key]
	waited := s.held
	q.held -= len(waited)
	s.held, s.pending = nil, false
	if id, ok := a.firingID(); ok && r == inNode {
		q.grouped[id] = q.now()
	}
	if r == cool {
		s.at = q.now()
		for _, x := range append(waited, a) {
			s.alerts[x.trigger.Alert] = true
		}
		return nil, nil
	}
	if s.at.IsZero() {
		delete(q.recent, key)
	}
	switch {
	case q.closed: // close already counted the ones held
		return nil, nil
	case r == retry: // given up: the others would fail too
		return nil, slices.DeleteFunc(waited, func(h alert) bool {
			_, ok := q.due(q.recent[key], h)
			return !ok // an earlier package answers it
		})
	}
	for i, h := range waited {
		wait, ok := q.due(q.recent[key], h)
		if !ok {
			continue
		}
		if !q.start(key, h, wait) {
			q.start(key, h, retryAfter[0])
		}
		q.recent[key].held = waited[i+1:]
		q.held += len(waited) - i - 1
		return &h, nil
	}
	return nil, nil
}

// again puts a collection back in the queue after a while. Meanwhile its workload
// stays taken, and the workers are free for the other alerts. It returns false if the
// queue is closed.
func (q *queue) again(a alert, wait time.Duration) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.closed {
		q.later(a, wait)
	}
	return !q.closed
}

func (q *queue) later(a alert, wait time.Duration) {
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
	n := q.waiting + q.held
	for {
		select {
		case <-q.jobs:
			n++
		default:
			return n
		}
	}
}
