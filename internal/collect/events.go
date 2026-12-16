package collect

import (
	"context"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Eventos do Kubernetes expiram (kube-apiserver --event-ttl, padrão 1h).
// A ausência de um evento antigo não prova que ele não aconteceu.

// listEvents lista eventos core/v1 com field selector no servidor e repete o
// filtro no cliente: o clientset fake ignora field selectors, e filtrar dos dois
// lados mantém o comportamento igual em teste e no cluster.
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

// eventsByName busca eventos de um objeto que pode já não existir (ex.: pod
// substituído): o UID se perdeu, mas os eventos continuam até expirar o TTL.
func (c *Collector) eventsByName(ctx context.Context, ns, kind, name string) ([]corev1.Event, error) {
	return c.listEvents(ctx, ns,
		fields.SelectorFromSet(fields.Set{"involvedObject.kind": kind, "involvedObject.name": name}),
		func(ev corev1.Event) bool {
			return ev.InvolvedObject.Kind == kind && ev.InvolvedObject.Name == name
		})
}

// nodeEvents procura em todos os namespaces: o kubelet costuma gravar eventos
// de Node no namespace default, mas isso não é garantido.
func (c *Collector) nodeEvents(ctx context.Context, name string) ([]corev1.Event, error) {
	return c.listEvents(ctx, metav1.NamespaceAll,
		fields.SelectorFromSet(fields.Set{"involvedObject.kind": "Node", "involvedObject.name": name}),
		func(ev corev1.Event) bool {
			return ev.InvolvedObject.Kind == "Node" && ev.InvolvedObject.Name == name
		})
}

// eventFrom trata os dois formatos: eventos antigos (firstTimestamp, lastTimestamp,
// count) e os novos (eventTime e series), que o kube-scheduler usa, por exemplo.
func eventFrom(ev corev1.Event) evidence.Event {
	e := evidence.Event{
		Object:  ev.InvolvedObject.Kind + "/" + ev.InvolvedObject.Name,
		Type:    ev.Type,
		Reason:  ev.Reason,
		Message: ev.Message,
		Source:  sourceFrom(ev),
		Count:   ev.Count,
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
	if ev.Series != nil && ev.Series.Count > e.Count {
		e.Count = ev.Series.Count
	}
	if e.Count == 0 {
		e.Count = 1
	}
	return e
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
