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
	mu       sync.Mutex // also held while a node is collected, so it is collected once
	packages map[string]nodePackage
}

type nodePackage struct {
	name string
	at   time.Time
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
func (s *Server) nodeAlert(ctx context.Context, log *slog.Logger, node string, a alert) result {
	s.lost.mu.Lock()
	defer s.lost.mu.Unlock()
	known, ok := s.lost.packages[node]
	if !ok || !s.recent(known) || !s.store.exists(known.name) {
		delete(s.lost.packages, node)
		start := s.cfg.Now()
		p, res := s.gather(ctx, log, Target{Kind: KindNode, Name: node})
		if p == nil {
			return res
		}
		name := s.save(log, p, a, start)
		if name == "" {
			return release
		}
		if !p.Node.LostContact() {
			if a.target.Kind == KindNode {
				return cool
			}
			return release // a pod keeps its own package: the node is back
		}
		known = nodePackage{name, s.cfg.Now()}
		s.lost.packages[node] = known
		if a.target.Kind == KindNode {
			return cool // it is the trigger of the package
		}
	}
	if err := s.store.addAlert(known.name, a); err != nil {
		log.Error("adding the alert to the package of its node", "node", node, "package", known.name, "error", err)
		return release
	}
	log.Info("alert added to the package of its node, which lost contact", "node", node, "package", known.name)
	return cool
}
