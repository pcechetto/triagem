package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/doctor"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/server"
)

// Not flags on purpose: two collections at a time stay well within the client's
// 20 requests per second, and 1000 waiting are more pods than a few nodes have. All
// the pods of a node alert at once when it goes down.
const (
	serveWorkers   = 2
	serveQueueSize = 1000
)

func cmdServe(o *options) *cobra.Command {
	msg := o.msg
	var listen, clusterName string
	cfg := server.Config{Workers: serveWorkers, QueueSize: serveQueueSize}
	maxSize := resource.QuantityValue{Quantity: resource.MustParse("4Gi")}
	cmd := &cobra.Command{
		Use:   "serve",
		Short: msg.T("Receives alerts over HTTP (webhook) and collects their targets"),
		Long: msg.T(`Receives alerts over HTTP, collects the evidence of their targets and keeps the packages
in --output-dir, where they can be listed and downloaded. Meant to run inside the cluster.
It always impersonates the read identity triagem:read, so the cluster RBAC limits what it
reads, and it does not start without two different tokens: one to send alerts and one to
download packages. Endpoints and examples: docs/webhook.md.`),
		Example: `  triagem serve --alert-token-file /etc/triagem/alert-token --read-token-file /etc/triagem/read-token`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			log := slog.New(slog.NewJSONHandler(cmd.ErrOrStderr(), nil))
			loc, err := timezone(o.timezone)
			if err != nil {
				return fmt.Errorf(msg.T("invalid timezone %q: %w"), o.timezone, err)
			}
			cs, kubeContext, err := serveClient(cmd.Context(), o, log)
			if err != nil {
				return err
			}
			if clusterName != "" {
				kubeContext = clusterName
			}
			c := o.collector(cs, true)
			cfg.Dir, cfg.Location, cfg.Timeout, cfg.Log = o.outputDir, loc, o.timeout, log
			cfg.MaxSize = maxSize.Value()
			cfg.OnlyLostNode = c.OnlyLostNode
			cfg.Collect = func(ctx context.Context, t server.Target) (p *evidence.Package, err error) {
				if t.Kind == server.KindNode {
					p, err = c.CollectNode(ctx, t.Name)
				} else {
					p, err = c.Collect(ctx, collect.Request{Input: t.Name, Namespace: t.Namespace, Kind: t.Kind, MaxPods: o.maxPods})
				}
				if err != nil {
					return nil, err
				}
				c.MarkTimeout(ctx, p)
				c.Stamp(ctx, p, kubeContext, version)
				return p, nil
			}
			s, err := server.New(cfg)
			if err != nil {
				return err
			}
			ln, err := net.Listen("tcp", listen)
			if err != nil {
				return err
			}
			if cfg.TLSCert == "" {
				log.Warn("serving without TLS: tokens and packages travel in clear text; keep this address inside the cluster")
			}
			log.Info("listening", "address", ln.Addr().String(), "version", version, "context", kubeContext, "dir", o.outputDir)
			return s.Run(cmd.Context(), ln)
		},
	}
	f := cmd.Flags()
	f.StringVar(&listen, "listen", ":8080", msg.T("address and port to listen on"))
	f.StringVar(&clusterName, "cluster-name", "", msg.T("name of this cluster in the packages (default: the context, which is only in-cluster inside a cluster)"))
	f.StringVar(&cfg.AlertTokenFile, "alert-token-file", "", msg.T("file with the token that sends alerts (required)"))
	f.StringVar(&cfg.ReadTokenFile, "read-token-file", "", msg.T("file with the token that lists and downloads packages (required)"))
	f.StringVar(&cfg.TLSCert, "tls-cert", "", msg.T("TLS certificate file (optional, with --tls-key)"))
	f.StringVar(&cfg.TLSKey, "tls-key", "", msg.T("TLS key file"))
	f.IntVar(&cfg.Keep, "keep", 200, msg.T("packages kept; the oldest are removed"))
	f.DurationVar(&cfg.MaxAge, "max-age", 7*24*time.Hour, msg.T("age after which a package is removed"))
	f.Var(&maxSize, "max-size", msg.T("total size of the packages, e.g. 500Mi or 4Gi; the oldest are removed"))
	f.DurationVar(&cfg.Cooldown, "cooldown", 30*time.Minute, msg.T("time without collecting the same workload again"))
	return cmd
}

// serveClient builds the impersonating client and runs the doctor checks with it.
// A failure prevents the start: without the read identity nothing would be
// collected, and with too many permissions the cluster would not limit the reading.
func serveClient(ctx context.Context, o *options, log *slog.Logger) (kubernetes.Interface, string, error) {
	cfgOwn, kubeContext, err := kube.Config(o.kubeOptions(false))
	if err != nil {
		return nil, "", withHint(err, o.msg)
	}
	own, err := kubernetes.NewForConfig(cfgOwn)
	if err != nil {
		return nil, "", err
	}
	cs, _, err := kube.NewClient(o.kubeOptions(true))
	if err != nil {
		return nil, "", withHint(err, o.msg)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	failed := false
	for _, it := range doctor.Run(ctx, doctor.Input{Context: kubeContext, Own: own, Effective: cs, Impersonate: true, Msg: i18n.Printer{}}) {
		switch it.Status {
		case doctor.Fail:
			failed = true
			log.Error("access check failed", "check", it.Text, "hint", it.Hint)
		case doctor.Warn:
			log.Warn("access check", "check", it.Text, "hint", it.Hint)
		}
	}
	if failed {
		return nil, "", errors.New(o.msg.T("access checks failed: see the errors above"))
	}
	return cs, kubeContext, nil
}
