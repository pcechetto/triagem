// Package server is the webhook mode (triagem serve): it receives alerts over
// HTTP, collects the evidence of their targets and keeps the packages in a folder,
// where a person lists and downloads them. It only decides when to collect and
// what; the collection itself is the one of the CLI.
package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
)

const (
	// Alertmanager sends all the alerts of a group in one request, about 1 to 2 KiB
	// each, and does not send them again after a 413.
	maxBody       = 8 << 20
	pruneInterval = time.Hour
	// Shutdown: shorter than the 30 s Kubernetes gives between SIGTERM and SIGKILL.
	shutdownGrace = 20 * time.Second
	// The short check of a pod reads three objects. If they take longer, the collection
	// says why.
	shortCheckTimeout = 10 * time.Second
)

// Config of the server. Collect does one collection; it receives a context with
// the deadline Timeout.
type Config struct {
	Collect        func(ctx context.Context, t Target) (*evidence.Package, error)
	OnlyLostNode   func(ctx context.Context, ns, pod string) string // collect.Collector.OnlyLostNode
	Dir            string
	Location       *time.Location
	AlertTokenFile string
	ReadTokenFile  string
	TLSCert        string // with TLSKey, serves HTTPS
	TLSKey         string
	Keep           int
	MaxAge         time.Duration
	MaxSize        int64 // bytes
	Cooldown       time.Duration
	Timeout        time.Duration
	Workers        int
	QueueSize      int
	Log            *slog.Logger
	Now            func() time.Time
}

type Server struct {
	cfg    Config
	tokens tokens
	queue  *queue
	store  *store
	lost   lostNodes
}

// New validates the configuration and opens the folder.
func New(cfg Config) (*Server, error) {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Keep < 1 || cfg.MaxAge <= 0 || cfg.MaxSize < 1 || cfg.Cooldown < 0 || cfg.Timeout <= 0 || cfg.Workers < 1 || cfg.QueueSize < 1 {
		return nil, errors.New("the limits must be positive")
	}
	if (cfg.TLSCert == "") != (cfg.TLSKey == "") {
		return nil, errors.New("TLS needs the certificate and the key")
	}
	s := &Server{cfg: cfg, tokens: tokens{cfg.AlertTokenFile, cfg.ReadTokenFile}, lost: lostNodes{packages: map[string]nodePackage{}, busy: map[string]chan struct{}{}}}
	if _, _, err := s.tokens.load(); err != nil {
		return nil, err
	}
	var err error
	if s.store, err = openStore(cfg.Dir, cfg.Location, limits{cfg.Keep, cfg.MaxAge, cfg.MaxSize}, cfg.Now); err != nil {
		return nil, err
	}
	s.queue = newQueue(cfg.QueueSize, cfg.Cooldown, cfg.Now)
	return s, nil
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	health := func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok\n") }
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.store.root.Stat("."); err != nil {
			http.Error(w, "package folder unavailable", http.StatusServiceUnavailable)
			return
		}
		// Out of the Service, the alerts fail and Alertmanager sends them again. Accepted, they
		// would be collected and lost.
		if err := s.store.writable(); err != nil {
			s.cfg.Log.Error("package folder not writable", "error", err)
			http.Error(w, "package folder not writable", http.StatusServiceUnavailable)
			return
		}
		health(w, r)
	})
	alert := func(a, _ string) string { return a }
	read := func(_, r string) string { return r }
	mux.Handle("POST /v1/alertmanager", s.guard(alert, s.postAlertmanager))
	mux.Handle("POST /v1/collect", s.guard(alert, s.postCollect))
	mux.Handle("GET /v1/packages", s.guard(read, s.getPackages))
	mux.Handle("GET /v1/packages/{name}", s.guard(read, s.getPackage))
	return mux
}

// guard requires the token chosen by pick, before anything else is read from the request.
func (s *Server) guard(pick func(alert, read string) string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		alert, read, err := s.tokens.load()
		if err != nil {
			s.cfg.Log.Error("tokens unavailable", "error", err)
			fail(w, http.StatusInternalServerError, "the server cannot check tokens")
			return
		}
		if !bearer(r, pick(alert, read)) {
			s.cfg.Log.Warn("request refused: wrong or missing token", "path", r.Pattern, "remote", r.RemoteAddr)
			w.Header().Set("WWW-Authenticate", "Bearer")
			fail(w, http.StatusUnauthorized, "wrong or missing token for this endpoint")
			return
		}
		next(w, r)
	})
}

// outcome is what happened to one alert, in the response.
type outcome struct {
	Alert  string `json:"alert,omitempty"`
	Target string `json:"target,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type response struct {
	Accepted []outcome `json:"accepted"`
	Skipped  []outcome `json:"skipped"`
}

func (s *Server) postAlertmanager(w http.ResponseWriter, r *http.Request) {
	if body, ok := s.readBody(w, r); ok {
		alerts, err := parseAlertmanager(body, s.cfg.Now())
		if err != nil {
			s.refuse(w, r, http.StatusBadRequest, err.Error())
			return
		}
		s.enqueue(w, alerts)
	}
}

func (s *Server) postCollect(w http.ResponseWriter, r *http.Request) {
	if body, ok := s.readBody(w, r); ok {
		a, err := parseGeneric(body, s.cfg.Now())
		if err != nil {
			s.refuse(w, r, http.StatusBadRequest, err.Error())
			return
		}
		s.enqueue(w, []alert{a})
	}
}

// enqueue answers 202 as soon as the collections are in the queue: the sender
// does not wait for them. With the queue full it answers 503, because Alertmanager
// only tries again after a 5xx; what was already accepted is skipped next time.
func (s *Server) enqueue(w http.ResponseWriter, alerts []alert) {
	resp := response{Accepted: []outcome{}, Skipped: []outcome{}}
	status := http.StatusAccepted
	s.queue.expire()
	for _, a := range alerts {
		o := outcome{Alert: a.trigger.Alert, Reason: a.skip}
		if a.skip == "" {
			o.Target = a.target.String()
			v, wait := s.queue.offer(a)
			switch v {
			case accepted:
				log := s.cfg.Log.With("alert", o.Alert, "target", o.Target, "source", a.trigger.Source)
				if wait > 0 {
					o.Reason = fmt.Sprintf("this workload was collected recently: this alert is collected in %s", wait.Round(time.Second))
					log = log.With("in", wait.Round(time.Second).String())
				}
				resp.Accepted = append(resp.Accepted, o)
				log.Info("collection queued")
				continue
			case cooling:
				o.Reason = fmt.Sprintf("this workload is being collected or was collected in the last %s", s.cfg.Cooldown)
			case held:
				o.Reason = "this workload is being collected: this alert is collected next, if that does not give a package"
			case grouped:
				o.Reason = "the alert is already in the package of its node, which lost contact"
			case full:
				o.Reason = "queue full, try again"
				status = http.StatusServiceUnavailable
			}
		}
		resp.Skipped = append(resp.Skipped, o)
		s.cfg.Log.Info("alert skipped", "alert", o.Alert, "target", o.Target, "source", a.trigger.Source, "reason", o.Reason)
	}
	reply(w, status, resp)
}

func (s *Server) getPackages(w http.ResponseWriter, _ *http.Request) {
	l, err := s.store.list()
	if err != nil {
		s.cfg.Log.Error("listing packages", "error", err)
		fail(w, http.StatusInternalServerError, "cannot list the packages")
		return
	}
	reply(w, http.StatusOK, map[string]any{"packages": l})
}

func (s *Server) getPackage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !s.store.exists(name) {
		fail(w, http.StatusNotFound, "no such package")
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.tar.gz"`)
	s.cfg.Log.Info("package downloaded", "package", name, "remote", r.RemoteAddr)
	if err := s.store.archive(w, name); err != nil {
		s.cfg.Log.Error("sending package", "package", name, "error", err)
		// The status was already sent: break the connection, so the client does
		// not take a truncated file for a complete one.
		panic(http.ErrAbortHandler)
	}
}

// Run serves on ln until ctx ends, then stops: no new requests, and the
// collections in progress have shutdownGrace to finish.
func (s *Server) Run(ctx context.Context, ln net.Listener) error {
	s.prune()
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      5 * time.Minute, // downloads
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(s.cfg.Log.Handler(), slog.LevelWarn),
	}
	if s.cfg.TLSCert != "" {
		load := func() (*tls.Certificate, error) {
			c, err := tls.LoadX509KeyPair(s.cfg.TLSCert, s.cfg.TLSKey)
			return &c, err
		}
		if _, err := load(); err != nil {
			return err
		}
		// Read on each handshake, so a renewed certificate needs no restart.
		srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return load() }}
	}

	// The collections do not use ctx: the signal that ends it must not cut them.
	work, cancelWork := context.WithCancel(context.Background())
	defer cancelWork()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range s.cfg.Workers {
		wg.Go(func() { s.worker(work, stop) })
	}
	wg.Go(func() {
		t := time.NewTicker(pruneInterval)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				s.prune()
			case <-stop:
				return
			}
		}
	})

	served := make(chan error, 1)
	go func() {
		if srv.TLSConfig != nil {
			served <- srv.ServeTLS(ln, "", "")
			return
		}
		served <- srv.Serve(ln)
	}()

	var err error
	select {
	case err = <-served:
	case <-ctx.Done():
	}
	s.cfg.Log.Info("stopping")
	if n := s.queue.close(); n > 0 {
		s.cfg.Log.Warn("collections lost: they were still waiting in the queue", "count", n)
	}
	close(stop)
	grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	stopCut := context.AfterFunc(grace, cancelWork)
	defer stopCut()
	if e := srv.Shutdown(grace); e != nil {
		srv.Close()
	}
	wg.Wait()
	return err
}

func (s *Server) worker(ctx context.Context, stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case a := <-s.queue.jobs:
			s.handle(ctx, a)
		}
	}
}

// collect answers one alert. Its workload does not enter the cooldown when the alert
// goes into the package of a lost node: the pod that replaces this one may fail for
// another reason.
func (s *Server) collect(ctx context.Context, a *alert) (res result) {
	log := s.cfg.Log.With("alert", a.trigger.Alert, "target", a.target.String())
	defer func() {
		// Unexpected data in one target must not stop the server.
		if r := recover(); r != nil {
			log.Error("collection panicked", "panic", r, "stack", string(debug.Stack()))
			res = release
		}
	}()
	if a.target.Kind == KindNode {
		return s.nodeAlert(ctx, log, a.target.Name, a)
	}
	mayBePod := a.target.Kind == collect.KindPod || a.target.Kind == collect.KindAuto && a.target.Namespace != ""
	if mayBePod && s.someLost() { // cheaper than a collection
		ns, name := a.target.Namespace, a.target.Name
		if node := s.onlyLostNode(ctx, ns, name); node != "" && s.nodeAlert(ctx, log, node, a.aboutPod(ns+"/"+name)) == cool {
			return inNode
		}
	}
	start := s.cfg.Now()
	p, res := s.gather(ctx, log, a.target)
	if p == nil {
		return res
	}
	if node := collect.LostNodeOf(p); node != "" && s.nodeAlert(ctx, log, node, a.aboutPod(p.Target)) == cool {
		return inNode
	}
	_, res = s.keep(log, p, a, start)
	return res
}

func (s *Server) onlyLostNode(ctx context.Context, ns, pod string) string {
	ctx, cancel := context.WithTimeout(ctx, min(s.cfg.Timeout, shortCheckTimeout))
	defer cancel()
	return s.cfg.OnlyLostNode(ctx, ns, pod)
}

// keep writes the package of an alert. The API server may have stopped answering during
// the collection: the package is incomplete, and it is tried again while the next ones
// have less missing. If they do not, the API server answers, but never that read, and
// more tries would only add to its load.
func (s *Server) keep(log *slog.Logger, p *evidence.Package, a *alert, start time.Time) (name string, res result) {
	missing := gaps(p)
	if p.Interrupted && a.partial > 0 && missing >= a.partial {
		log.Warn("the API server did not answer the same reads again: the package stays incomplete", "gaps", missing)
		return "", cool
	}
	if name = s.save(log, p, a, start); name == "" {
		return "", release
	}
	if p.Interrupted {
		log.Warn("the API server stopped answering during the collection: the package is incomplete", "package", name, "gaps", missing)
		a.partial = missing
		return name, retry
	}
	return name, cool
}

func gaps(p *evidence.Package) int {
	n := len(p.Gaps)
	for _, sp := range p.Subpackages {
		n += gaps(sp.Package)
	}
	return n
}

// gather does one collection, with its own deadline: the ones before it for the same
// alert do not count. When it fails, it logs why and returns nil and what to do with
// the alert.
func (s *Server) gather(ctx context.Context, log *slog.Logger, t Target) (*evidence.Package, result) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeout)
	defer cancel()
	p, err := s.cfg.Collect(ctx, t)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			log = log.With("timeout", s.cfg.Timeout.String()) // --timeout ended it
		}
		log.Error("collection failed", "error", err)
		if collect.Temporary(err) {
			return nil, retry
		}
		return nil, release
	}
	return p, cool
}

// save writes the package with the alert that asked for it, and returns its name.
// It logs the failure and returns "".
func (s *Server) save(log *slog.Logger, p *evidence.Package, a *alert, start time.Time) string {
	p.Trigger = &a.trigger
	name, removed, err := s.store.write(p)
	if len(removed) > 0 {
		log.Warn("no space left: oldest packages removed", "packages", removed)
	}
	if err != nil {
		log.Error("writing package", "error", err)
		return ""
	}
	log.Info("package written", "package", name, "findings", len(p.Findings), "gaps", len(p.Gaps), "duration", s.cfg.Now().Sub(start).String())
	s.prune()
	return name
}

func (s *Server) prune() {
	removed, err := s.store.prune()
	if len(removed) > 0 {
		s.cfg.Log.Info("old packages removed", "packages", removed)
	}
	if err != nil {
		s.cfg.Log.Error("removing old packages", "error", err)
	}
}

func (s *Server) readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil {
		return b, true
	}
	if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
		s.refuse(w, r, http.StatusRequestEntityTooLarge, fmt.Sprintf("body larger than %d MiB", maxBody>>20))
	} else {
		s.refuse(w, r, http.StatusBadRequest, "cannot read the body")
	}
	return nil, false
}

// refuse answers an alert that will not be sent again (Alertmanager does not repeat
// after a 4xx), so the log is the only trace of it. The reason never has the body.
func (s *Server) refuse(w http.ResponseWriter, r *http.Request, status int, reason string) {
	s.cfg.Log.Warn("alert refused", "path", r.Pattern, "remote", r.RemoteAddr, "status", status, "reason", reason)
	fail(w, status, reason)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, text string) {
	reply(w, status, map[string]string{"error": text})
}
