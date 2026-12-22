package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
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

// temporary tells whether a collection may work later: the API server did not answer,
// or answered that it cannot serve now. A target that does not exist or a denied
// access gives the same error again.
func temporary(err error) bool {
	if st := apierrors.APIStatus(nil); errors.As(err, &st) {
		code := st.Status().Code
		return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
	}
	var ne net.Error // also the *url.Error of a refused or broken connection
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne)
}

// handle answers one alert, and decides what happens to its workload.
func (s *Server) handle(ctx context.Context, a alert) {
	res := s.collect(ctx, a)
	log := s.cfg.Log.With("alert", a.trigger.Alert, "target", a.target.String())
	if res == retry && a.tries < len(retryAfter) {
		wait := retryAfter[a.tries]
		a.tries++
		log.Warn("the collection will be tried again", "in", wait.String(), "try", a.tries+1)
		s.queue.again(a, wait)
		return
	}
	if res == retry {
		log.Error("collection given up: it kept failing", "tries", a.tries+1)
	}
	if next := s.queue.done(a, res); next != nil {
		s.cfg.Log.Info("collection queued: the one of the same workload did not answer this alert",
			"alert", next.trigger.Alert, "target", next.target.String(), "source", next.trigger.Source)
	}
}
