package collect

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Kubernetes events expire (kube-apiserver --event-ttl, default 1h).
// The absence of an old event does not prove it did not happen.

// listEvents lists core/v1 events with a server-side field selector and repeats
// the filter on the client: the fake clientset ignores field selectors, and
// filtering on both sides keeps the behavior the same in tests and in the cluster.
func (c *Collector) listEvents(ctx context.Context, ns string, selector fields.Selector, filter func(corev1.Event) bool) ([]corev1.Event, error) {
	list, err := c.CS.CoreV1().Events(ns).List(ctx, metav1.ListOptions{FieldSelector: selector.String()})
	if err != nil {
		return nil, err
	}
	var out []corev1.Event
	for _, ev := range list.Items {
		if filter(ev) {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (c *Collector) eventsByUID(ctx context.Context, ns string, uid types.UID) ([]corev1.Event, error) {
	return c.listEvents(ctx, ns,
		fields.OneTermEqualSelector("involvedObject.uid", string(uid)),
		func(ev corev1.Event) bool { return ev.InvolvedObject.UID == uid })
}

// eventsByName looks up events of an object that may no longer exist (e.g. a
// replaced pod): the UID is gone, but the events remain until the TTL expires.
func (c *Collector) eventsByName(ctx context.Context, ns, kind, name string) ([]corev1.Event, error) {
	return c.listEvents(ctx, ns,
		fields.SelectorFromSet(fields.Set{"involvedObject.kind": kind, "involvedObject.name": name}),
		func(ev corev1.Event) bool {
			return ev.InvolvedObject.Kind == kind && ev.InvolvedObject.Name == name
		})
}

// nodeEvents searches all namespaces: the kubelet usually writes Node events
// in the default namespace, but that is not guaranteed.
func (c *Collector) nodeEvents(ctx context.Context, name string) ([]corev1.Event, error) {
	return c.listEvents(ctx, metav1.NamespaceAll,
		fields.SelectorFromSet(fields.Set{"involvedObject.kind": "Node", "involvedObject.name": name}),
		func(ev corev1.Event) bool {
			return ev.InvolvedObject.Kind == "Node" && ev.InvolvedObject.Name == name
		})
}

// eventFrom handles both formats: old events (firstTimestamp, lastTimestamp,
// count) and new ones (eventTime and series), used by the kube-scheduler, for example.
func eventFrom(ev corev1.Event) evidence.Event {
	e := evidence.Event{
		Object:    ev.InvolvedObject.Kind + "/" + ev.InvolvedObject.Name,
		Container: containerOf(ev),
		Type:      ev.Type,
		Reason:    ev.Reason,
		Message:   maskReason(ev.Reason, ev.Message),
		Source:    sourceFrom(ev),
		Count:     ev.Count,
	}
	switch {
	case !ev.FirstTimestamp.IsZero():
		e.FirstSeen = utc(ev.FirstTimestamp.Time)
	case !ev.EventTime.IsZero():
		e.FirstSeen = utc(ev.EventTime.Time)
	}
	switch {
	case !ev.LastTimestamp.IsZero():
		e.LastSeen = utc(ev.LastTimestamp.Time)
	case ev.Series != nil && !ev.Series.LastObservedTime.IsZero():
		e.LastSeen = utc(ev.Series.LastObservedTime.Time)
	default:
		e.LastSeen = e.FirstSeen
	}
	if e.LastSeen == nil && !ev.CreationTimestamp.IsZero() { // written without any time
		e.FirstSeen = utc(ev.CreationTimestamp.Time)
		e.LastSeen = e.FirstSeen
	}
	if ev.Series != nil && ev.Series.Count > e.Count {
		e.Count = ev.Series.Count
	}
	if e.Count == 0 {
		e.Count = 1
	}
	return e
}

// containerPath is how the kubelet names the container in an event about it.
var containerPath = regexp.MustCompile(`^spec\.(?:containers|initContainers|ephemeralContainers)\{([^{}]+)\}$`)

// containerOf returns the container that the event is about, or "". After 10 similar
// events, client-go writes the next ones into a single event, whatever their container,
// and that event keeps the path of the first: it does not tell the container.
func containerOf(ev corev1.Event) string {
	if strings.HasPrefix(ev.Message, evidence.CombinedEvents) {
		return ""
	}
	if m := containerPath.FindStringSubmatch(ev.InvolvedObject.FieldPath); m != nil {
		return m[1]
	}
	return ""
}

func sourceFrom(ev corev1.Event) string {
	if ev.ReportingController != "" {
		return ev.ReportingController
	}
	return ev.Source.Component
}

func sortEvents(evs []evidence.Event) {
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].At().Before(evs[j].At()) })
}

func utc(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}
