package server

import (
	"context"
	"time"
)

// retryAfter is how long to wait before each new try of a collection that failed.
// The sender already has its 202 and does not know about the failure: Alertmanager
// would only notify again after its repeat_interval, usually hours. The tries end well
// before the events of the incident expire, one hour after they happened.
var retryAfter = []time.Duration{30 * time.Second, 2 * time.Minute, 5 * time.Minute}

// result is what happens to the workload of an alert after a collection.
type result int

const (
	release result = iota // the next alert about it is collected
	inNode                // the same, and the alert is in the package of its lost node
	cool                  // it enters the cooldown
	retry                 // the collection is tried again later
)

// handle answers one alert, and decides what happens to its workload.
func (s *Server) handle(ctx context.Context, a alert) {
	res := s.collect(ctx, &a)
	log := s.cfg.Log.With("alert", a.trigger.Alert, "target", a.target.String())
	if res == retry && a.tries < len(retryAfter) {
		wait := retryAfter[a.tries]
		a.tries++
		if s.queue.again(a, wait) {
			log.Warn("the collection will be tried again", "in", wait.String(), "try", a.tries+1)
		} else {
			log.Warn("the collection will not be tried again: the server is stopping")
		}
		return
	}
	if res == retry {
		log.Error("collection given up: it kept failing", "tries", a.tries+1)
	}
	if a.partial > 0 && (res == retry || res == release) {
		res = cool // it has a package, although incomplete
	}
	next, dropped := s.queue.done(a, res)
	for _, h := range dropped {
		s.cfg.Log.Warn("alert dropped: the collection of the same workload was given up; its next notification starts again",
			"alert", h.trigger.Alert, "target", h.target.String(), "source", h.trigger.Source)
	}
	if next != nil {
		s.cfg.Log.Info("collection queued: the one of the same workload did not answer this alert",
			"alert", next.trigger.Alert, "target", next.target.String(), "source", next.trigger.Source)
	}
}
