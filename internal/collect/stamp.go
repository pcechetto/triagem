package collect

import (
	"context"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Stamp records in the package where it came from: the context (or the name of the
// cluster) and the versions. It has a short deadline of its own, as the one of the
// collection may have ended.
func (c *Collector) Stamp(ctx context.Context, p *evidence.Package, kubeContext, version string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	p.Context = kubeContext
	p.CLIVersion = version
	if v, err := c.CS.Discovery().ServerVersionWithContext(ctx); err == nil {
		p.ClusterVersion = v.GitVersion
	} else {
		p.Gap(evidence.GapClusterVersionUnavailable, c.Msg.Tf("cluster version not obtained: %v", err))
	}
}
