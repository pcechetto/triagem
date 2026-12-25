package collect

import (
	"context"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// A collection cut by --timeout (exploratory lab of 2026-12-20, situation C7)
// left gaps that read only "context deadline exceeded".
func TestMarkTimeout(t *testing.T) {
	newPackage := func() *evidence.Package {
		pod := &evidence.Package{}
		pod.Gap(evidence.GapLogUnavailable, `current log of container app unavailable: Get "https://api/x": context deadline exceeded`)
		pod.Gap(evidence.GapOwnerNotRead, "ReplicaSet api-1 not read: client rate limiter Wait returned an error: rate: Wait(n=1) would exceed context deadline")
		p := &evidence.Package{}
		p.Gap(evidence.GapPodsNotListed, "deployment pods not listed: context deadline exceeded")
		p.Gap(evidence.GapEventsExpired, "no events of pod api-1 in namespace shop (events expire, 1h by default)")
		p.AddSubpackage("pods/app", pod)
		return p
	}
	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	c := &Collector{Timeout: 10 * time.Millisecond}

	p := newPackage()
	if n := c.MarkTimeout(expired, p); n != 3 {
		t.Fatalf("changed %d gaps, want 3", n)
	}
	if got := p.Gaps[0].Text; got != "deployment pods not listed: --timeout of 10ms reached" {
		t.Errorf("gap: %q", got)
	}
	if got := p.Subpackages[0].Package.Gaps[0].Text; got != `current log of container app unavailable: Get "https://api/x": --timeout of 10ms reached` {
		t.Errorf("subpackage gap: %q", got)
	}
	if got := p.Subpackages[0].Package.Gaps[1].Text; got != "ReplicaSet api-1 not read: client rate limiter Wait returned an error: --timeout of 10ms reached" {
		t.Errorf("rate limiter gap: %q", got)
	}
	if got := p.Gaps[1].Text; got != "no events of pod api-1 in namespace shop (events expire, 1h by default)" {
		t.Errorf("an unrelated gap changed: %q", got)
	}

	c.Msg = i18n.New(i18n.Portuguese)
	p = newPackage()
	c.MarkTimeout(expired, p)
	if got := p.Gaps[0].Text; got != "deployment pods not listed: --timeout de 10ms esgotado" {
		t.Errorf("pt-BR: %q", got)
	}

	// The context did not end by its deadline: the text may come from the API
	// server, and is left alone. The rate limiter gives up before the deadline.
	for name, ctx := range map[string]context.Context{"running": context.Background(), "canceled": canceled()} {
		p = newPackage()
		if n := c.MarkTimeout(ctx, p); n != 1 || p.Gaps[0].Text != "deployment pods not listed: context deadline exceeded" {
			t.Errorf("%s: changed %d: %q", name, n, p.Gaps[0].Text)
		}
	}
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
