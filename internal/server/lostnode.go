package server

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// lostNodes keeps one package for each node that lost contact. All the pods of such
// a node alert at the same time, and the only thing to say about most of them is
// that their node is down: their alerts go into the package of the node.
type lostNodes struct {
	mu       sync.Mutex
	packages map[string]nodePackage
	busy     map[string]chan struct{} // nodes being collected; closed at the end
}

type nodePackage struct {
	name string
	at   time.Time
}

// lock waits until no other alert uses the node, so it is collected once and its
// alerts.json is written by one at a time. It returns nil if ctx ends before.
func (l *lostNodes) lock(ctx context.Context, node string) (unlock func()) {
	for {
		l.mu.Lock()
		busy := l.busy[node]
		if busy == nil {
			mine := make(chan struct{})
			l.busy[node] = mine
			l.mu.Unlock()
			return func() {
				l.mu.Lock()
				defer l.mu.Unlock()
				delete(l.busy, node)
				close(mine)
			}
		}
		l.mu.Unlock()
		select {
		case <-busy:
		case <-ctx.Done():
			return nil
		}
	}
}

func (l *lostNodes) get(node string) (nodePackage, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.packages[node]
	return p, ok
}

// set records the package of a node; without a name, that it has none.
func (l *lostNodes) set(node string, p nodePackage) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p.name == "" {
		delete(l.packages, node)
		return
	}
	l.packages[node] = p
}

// minNodeCooldown applies when the server runs without a cooldown.
const minNodeCooldown = time.Minute

// someLost tells whether some node has a recent package because it lost contact.
func (s *Server) someLost() bool {
	s.lost.mu.Lock()
	defer s.lost.mu.Unlock()
	for _, p := range s.lost.packages {
		if s.recent(p) {
			return true
		}
	}
	return false
}

func (s *Server) recent(p nodePackage) bool {
	return s.cfg.Now().Sub(p.at) < max(s.cfg.Cooldown, minNodeCooldown)
}

// nodeAlert answers an alert with the package of a node, and collects the node if it
// has no recent package. The alert is about the node or about one of its pods. With
// cool, the alert is in a package; otherwise it is in none.
func (s *Server) nodeAlert(ctx context.Context, log *slog.Logger, node string, a *alert) result {
	unlock := s.lost.lock(ctx, node)
	if unlock == nil {
		return retry
	}
	defer unlock()
	known, ok := s.lost.get(node)
	if !ok || !s.recent(known) || !s.store.exists(known.name) {
		s.lost.set(node, nodePackage{})
		start := s.cfg.Now()
		p, res := s.gather(ctx, log, Target{Kind: KindNode, Name: node})
		if p == nil {
			return res
		}
		name, res := s.keep(log, p, a, start)
		if name == "" {
			return res
		}
		// An alert about the node itself needs the whole package, and a pod only that
		// its node lost contact.
		if a.target.Kind == KindNode && res == retry {
			return retry
		}
		if !p.Node.LostContact() {
			if a.target.Kind == KindNode {
				return cool
			}
			return release // a pod keeps its own package: the node is back
		}
		known = nodePackage{name, s.cfg.Now()}
		s.lost.set(node, known)
		if a.target.Kind == KindNode {
			return cool // it is the trigger of the package
		}
	}
	if err := s.store.addAlert(known.name, *a); err != nil {
		log.Error("adding the alert to the package of its node", "node", node, "package", known.name, "error", err)
		return release
	}
	log.Info("alert added to the package of its node, which lost contact", "node", node, "package", known.name)
	return cool
}
