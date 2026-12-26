// Command triagem collects evidence (read-only) from Kubernetes pods, deployments and nodes.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // timezone data available even in a distroless image

	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/doctor"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

var version = "dev" // set via -ldflags "-X main.version=..."

type options struct {
	kubeconfig  string
	kubeContext string
	outputDir   string
	timezone    string
	tail        int64
	timeout     time.Duration
	maxPods     int
	impersonate bool
	lang        string
	msg         i18n.Printer
}

// withHint appends the likely next step (credential, VPN, RBAC, a target of
// another kind) to the error.
func (o *options) withHint(err error) error {
	msg := o.msg
	if d := doctor.AuthHint(err, msg); d != "" {
		return fmt.Errorf("%w\n  -> %s", err, d)
	}
	for _, h := range []string{collect.TargetHint(err, msg), collect.FoundHint(err, o.clusterFlags(), msg), collect.NodeHint(err, o.clusterFlags(), msg)} {
		if h != "" {
			err = fmt.Errorf("%w\n  -> %s", err, h)
		}
	}
	return err
}

// clusterFlags repeats the flags that choose the cluster and the identity, for a command
// that the person will copy: without them, it would run in the current context.
func (o *options) clusterFlags() string {
	flags := ""
	for _, f := range []struct{ name, value string }{{"context", o.kubeContext}, {"kubeconfig", o.kubeconfig}} {
		if f.value != "" {
			flags += " --" + f.name + " " + shellQuote(f.value)
		}
	}
	if o.impersonate {
		flags += " --impersonate"
	}
	return flags
}

var plainArg = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`)

func shellQuote(s string) string {
	if plainArg.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (o *options) kubeOptions(impersonate bool) kube.Options {
	return kube.Options{Kubeconfig: o.kubeconfig, Context: o.kubeContext, UserAgent: "triagem/" + version, Impersonate: impersonate, Msg: o.msg}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// The language must be known before building the commands, because the help
	// texts are already translated; that is why --lang is read here, before cobra.
	lang, langErr := i18n.Detect(langFlag(os.Args[1:]), os.Getenv)
	root := newRoot(i18n.New(lang))
	if langErr != nil && !completing(os.Args[1:]) { // --lang p<Tab> is not a wrong language yet
		fmt.Fprintln(os.Stderr, "Error:", langErr)
		os.Exit(1)
	}
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

// langFlag returns the value of --lang in the arguments (--lang x or --lang=x),
// or "" if there is none. Like cobra, it stops at "--" and the last one wins.
func langFlag(args []string) string {
	lang := ""
	for i := 0; i < len(args) && args[i] != "--"; i++ {
		if v, ok := strings.CutPrefix(args[i], "--lang="); ok {
			lang = v
		} else if args[i] == "--lang" && i+1 < len(args) {
			i++
			lang = args[i]
		}
	}
	return lang
}

func newRoot(msg i18n.Printer) *cobra.Command {
	o := &options{msg: msg}
	root := &cobra.Command{
		Use:   "triagem",
		Short: msg.T("Collects evidence from Kubernetes incidents (read-only)"),
		Long: msg.T(`Collects evidence from Kubernetes incidents and writes a package with summary.md,
evidence.json and the raw files (raw/). Read-only: every request goes through a
client-side guard that allows only GET and HEAD and blocks secrets, configmaps, exec, attach,
portforward and proxy.`),
		SilenceUsage: true,
		Args:         noCommand(msg),
		RunE:         func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
		// Checked before any command: a negative --tail reached the API as a
		// rejected request, and --max-pods 0 collected no pod in silence.
		PersistentPreRunE: func(*cobra.Command, []string) error {
			switch {
			case o.tail < 1:
				return errors.New(msg.Tf("--tail must be at least 1 (got %d)", o.tail))
			case o.maxPods < 1:
				return errors.New(msg.Tf("--max-pods must be at least 1 (got %d)", o.maxPods))
			case o.timeout <= 0:
				return errors.New(msg.Tf("--timeout must be greater than zero (got %s)", o.timeout))
			}
			return nil
		},
	}
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		if cmd == root { // triagem -n shop api
			return fmt.Errorf("%w\n  -> %s", err, msg.Tf("the command comes first: %s", msg.T("triagem collect <target> -n <namespace>")))
		}
		return fmt.Errorf("%w\n  -> %s", err, msg.Tf("for the flags, use: %s", cmd.CommandPath()+" --help"))
	})
	f := root.PersistentFlags()
	f.StringVar(&o.kubeconfig, "kubeconfig", "", msg.T("kubeconfig path (default: KUBECONFIG or ~/.kube/config)"))
	f.StringVar(&o.kubeContext, "context", "", msg.T("kubeconfig context (default: current-context)"))
	f.StringVar(&o.outputDir, "output-dir", "./triagem-out", msg.T("base directory for packages"))
	f.StringVar(&o.timezone, "timezone", "", msg.T("IANA timezone for times in summary.md, e.g. America/Sao_Paulo (default: the machine's)"))
	f.Int64Var(&o.tail, "tail", 500, msg.T("log lines per container (current and previous)"))
	f.DurationVar(&o.timeout, "timeout", 60*time.Second, msg.T("maximum collection time"))
	f.IntVar(&o.maxPods, "max-pods", 5, msg.T("problem pods collected when the target is a deployment"))
	f.BoolVar(&o.impersonate, "impersonate", false, msg.T("impersonate the read identity triagem:read (requires deploy/rbac-*.yaml in the cluster)"))
	// Already read in main by langFlag; registered here so cobra accepts it and lists it in the help.
	f.StringVar(&o.lang, "lang", "", msg.T("language of messages and summary.md: en or pt-BR (default: TRIAGEM_LANG, then the system locale)"))

	root.AddCommand(cmdCollect(o), cmdPod(o), cmdDeploy(o), cmdNode(o), cmdDoctor(o), cmdServe(o),
		&cobra.Command{
			Use:   "version",
			Short: msg.T("Shows the version"),
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintln(cmd.OutOrStdout(), version)
			},
		})
	completeFlags(root, o)
	return root
}

// noCommand is what the command without a subcommand accepts: nothing. What comes there is
// a command with a typo or, more often, a target pasted without the command.
func noCommand(msg i18n.Printer) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return nil
		}
		cmd.SuggestionsMinimumDistance = 2
		hint := msg.Tf("to collect from it, use: %s", "triagem collect "+strings.Join(args, " "))
		if like := cmd.SuggestionsFor(args[0]); len(like) > 0 {
			hint = msg.Tf("did you mean %s?", "triagem "+strings.Join(append(like[:1:1], args[1:]...), " "))
		}
		return fmt.Errorf("%s\n  -> %s", msg.Tf("unknown command %q", args[0]), hint)
	}
}

// oneTarget is the argument of the commands that collect. The two forms with a space come
// from kubectl (pod api) and from a table (shop api).
func oneTarget(msg i18n.Printer) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		switch {
		case len(args) == 1:
			return nil
		case len(args) == 0:
			return fmt.Errorf("%s\n  -> %s", msg.T("the target is missing"), msg.Tf("use: %s", "triagem "+cmd.Use))
		}
		text := msg.Tf("one target at a time (got %d: %s)", len(args), strings.Join(args, " "))
		if len(args) > 2 {
			return errors.New(text)
		}
		joined := args[0] + "/" + args[1]
		if _, _, ok := collect.KubectlType(joined); !ok && cmd.Name() == "node" {
			return errors.New(text)
		}
		return fmt.Errorf("%s\n  -> %s", text, msg.Tf("if %s is the type or the namespace, use: %s", args[0], cmd.CommandPath()+" "+joined))
	}
}

var namespaceHelp = i18n.N(`Namespace, in order: the target's (<ns>/<name>), the one from -n, the context's (set
by kubens or by kubectl config set-context --current --namespace) and, if the target
is not in the context's namespace or the context has no namespace, a search across
all namespaces. Without --context, uses the current-context.`)

func cmdCollect(o *options) *cobra.Command {
	msg := o.msg
	var namespace, kind string
	cmd := &cobra.Command{
		Use:   msg.T("collect [<namespace>/]<target>"),
		Short: msg.T("Collects from what came in the alert: ns/pod, pod, ns/deployment or deployment"),
		Long: msg.T(`Resolves the target in this order: existing pod, existing deployment and, if the name
has the <deployment>-<hash>-<suffix> format of a pod that was already replaced, the
deployment derived from the name.`) + "\n\n" + msg.T(namespaceHelp) + "\n\n" + msg.T(kubectlFormHelp),
		Example: `  triagem collect api-7c9f8d6b5-x2k4q
  triagem collect api
  triagem collect shop/api-7c9f8d6b5-x2k4q
  triagem collect api -n shop --context prod-shop
  triagem collect deploy/api -n shop`,
		Args: oneTarget(msg),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, kind)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", msg.T(namespaceFlagHelp))
	cmd.Flags().StringVar(&kind, "type", collect.KindAuto, msg.T("auto, pod or deploy"))
	return cmd
}

var namespaceFlagHelp = i18n.N("target namespace (default: the context's; if not found, all)")

var kubectlFormHelp = i18n.N(`kubectl's <type>/<name> form also works: pod/<pod>, deploy/<deployment>,
deployment.apps/<deployment> and node/<node>, with the namespace in -n. A StatefulSet,
DaemonSet, Job or CronJob is collected through one of its pods.`)

func cmdPod(o *options) *cobra.Command {
	msg := o.msg
	var namespace string
	cmd := &cobra.Command{
		Use:   "pod [<namespace>/]<pod>",
		Short: msg.T("Collects evidence from a pod"),
		Long: msg.T(`Collects evidence from a pod. If the pod was already replaced and the name has the
<deployment>-<hash>-<suffix> format, collects the deployment derived from the name.`) + "\n\n" + msg.T(namespaceHelp),
		Example: `  triagem pod api-7c9f8d6b5-x2k4q
  triagem pod api-7c9f8d6b5-x2k4q -n shop
  triagem pod shop/api-7c9f8d6b5-x2k4q`,
		Args: oneTarget(msg),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, collect.KindPod)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", msg.T(namespaceFlagHelp))
	return cmd
}

func cmdDeploy(o *options) *cobra.Command {
	msg := o.msg
	var namespace string
	cmd := &cobra.Command{
		Use:     "deploy [<namespace>/]<deployment>",
		Aliases: []string{"deployment"},
		Short:   msg.T("Collects evidence from a deployment and its problem pods"),
		Long:    msg.T("Collects evidence from a deployment and its problem pods (up to --max-pods).") + "\n\n" + msg.T(namespaceHelp),
		Example: `  triagem deploy api
  triagem deploy api -n shop --max-pods 3
  triagem deploy shop/api`,
		Args: oneTarget(msg),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, collect.KindDeploy)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", msg.T(namespaceFlagHelp))
	return cmd
}

// collectTarget is the common path of collect, pod and deploy: it resolves the
// namespace (target, -n, context, all) and records the resolution in the package.
func collectTarget(cmd *cobra.Command, o *options, target, namespace, kind string) error {
	contextNS := kube.ContextNamespace(o.kubeOptions(false))
	return run(cmd, o, collect.CleanName(target), func(ctx context.Context, c *collect.Collector) (*evidence.Package, error) {
		return c.Collect(ctx, collect.Request{Input: target, Namespace: namespace, ContextNamespace: contextNS, Kind: kind, MaxPods: o.maxPods})
	})
}

func cmdNode(o *options) *cobra.Command {
	return &cobra.Command{
		Use:     o.msg.T("node <node>"),
		Short:   o.msg.T("Collects evidence from a node"),
		Example: "  triagem node worker-03",
		Args:    oneTarget(o.msg),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := collect.CleanName(args[0])
			if kind, n, ok := collect.KubectlType(name); ok { // node/worker-03, as kubectl writes it
				if kind != collect.KindNode {
					return fmt.Errorf(o.msg.T("conflicting type: the target %q is not a %s"), args[0], "node")
				}
				name = n
			}
			return run(cmd, o, name, func(ctx context.Context, c *collect.Collector) (*evidence.Package, error) {
				return c.CollectNode(ctx, name)
			})
		},
	}
}

func cmdDoctor(o *options) *cobra.Command {
	msg := o.msg
	var namespace string
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: msg.T("Checks, without changing anything, whether this workstation can collect from the cluster"),
		Long: msg.T(`Checks API reachability, the credential and the permissions the collection uses. With
--impersonate, also checks impersonation of the read identity and that it does not
have too many permissions. Uses SelfSubjectAccessReview, like kubectl auth can-i:
nothing is written to the cluster.

The permissions are checked in the namespace from -n or, without it, in the
context's; with neither, in all namespaces. For access limited to some
namespaces, pass -n with one of them.`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfgOwn, kubeContext, err := kube.Config(o.kubeOptions(false))
			if err != nil {
				return o.withHint(err)
			}
			cfgEffective, _, err := kube.Config(o.kubeOptions(o.impersonate))
			if err != nil {
				return o.withHint(err)
			}
			own, err := kubernetes.NewForConfig(cfgOwn)
			if err != nil {
				return err
			}
			effective, err := kubernetes.NewForConfig(cfgEffective)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			ns := strings.TrimSpace(namespace)
			if ns == "" {
				ns = kube.ContextNamespace(o.kubeOptions(false))
			}
			items := doctor.Run(ctx, doctor.Input{Context: kubeContext, Own: own, Effective: effective, Impersonate: o.impersonate, Namespace: ns, Msg: msg})
			if !doctor.Print(cmd.OutOrStdout(), items, msg) {
				return errors.New(msg.T("some checks failed; the collection may not work in this context"))
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\n"+msg.T("ready to collect in this context"))
			return nil
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", msg.T("namespace where the permissions are checked (default: the context's; with none, all namespaces)"))
	return cmd
}

// collector applies the global flags to a collector; used by the CLI and by serve.
func (o *options) collector(cs kubernetes.Interface, impersonated bool) *collect.Collector {
	c := collect.New(cs)
	c.Msg = o.msg
	c.TailLines = o.tail
	c.Timeout = o.timeout
	if impersonated {
		c.Access = collect.AccessImpersonated
	}
	return c
}

// run collects and writes the package. target is what the person asked for, to show while it runs.
func run(cmd *cobra.Command, o *options, target string, collectFn func(context.Context, *collect.Collector) (*evidence.Package, error)) error {
	loc, err := timezone(o.timezone)
	if err != nil {
		return fmt.Errorf(o.msg.T("invalid timezone %q: %w"), o.timezone, err)
	}
	cs, kubeContext, err := kube.NewClient(o.kubeOptions(o.impersonate))
	if err != nil {
		return o.withHint(err)
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), o.timeout)
	defer cancel()

	c := o.collector(cs, o.impersonate)
	// With a slow VPN, the collection may take the whole --timeout.
	fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("collecting %s, context %s (up to %s)...", target, kubeContext, o.timeout))
	c.Progress = func(n, total int, pod string) {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("collecting pod %d of %d: %s", n, total, pod))
	}
	p, err := collectFn(ctx, c)
	interrupted := errors.Is(ctx.Err(), context.Canceled) // Ctrl-C or SIGTERM
	if err != nil {
		if interrupted {
			return errors.New(o.msg.T("the collection was interrupted before the target was read; no package was written"))
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("%w\n  -> %s", err, o.msg.Tf("the collection reached --timeout (%s) before finishing: check VPN and proxy (HTTPS_PROXY/NO_PROXY), or raise --timeout", o.timeout))
		}
		return o.withHint(err)
	}
	timedOut := c.MarkTimeout(ctx, p) > 0
	c.Stamp(ctx, p, kubeContext, version)

	if v, err := os.ReadFile("/proc/version"); err == nil {
		if warning := report.DestinationWarning(o.outputDir, string(v), o.msg); warning != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), warning)
		}
	}
	dir, err := report.Write(o.outputDir, p, loc)
	if err != nil {
		return fmt.Errorf(o.msg.T("writing package: %w"), err)
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	// The target may be another than the one that was written, and the context may not be the
	// one that the person has in mind: both are said before they open the package.
	if r := p.Resolution; r != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("collected: %s, context %s", r.Resolved, kubeContext))
	} else if p.Node != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("collected: %s, context %s", "Node "+p.Node.Name, kubeContext))
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "\n%s\n", report.Terminal(p, loc))
	for _, g := range p.Gaps {
		if g.Code == evidence.GapPodGone {
			fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("note: %s", g.Text))
		}
	}
	fmt.Fprintln(cmd.OutOrStdout(), o.msg.Tf("package written: %s", dir))
	if r := p.Resolution; r != nil && len(r.NotCollected) > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("note: %s has the same name and was not collected; to collect it, use --type deploy", strings.Join(r.NotCollected, ", ")))
	}
	if n := len(p.Gaps) + len(p.PodGaps()); n > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("%d gap(s) recorded; see the \"%s\" section in summary.md", n, o.msg.T("Collection gaps")))
	}
	if timedOut {
		fmt.Fprintln(cmd.ErrOrStderr(), o.msg.Tf("note: the collection reached --timeout (%s) before finishing, and the package is partial; raise --timeout to collect the rest", o.timeout))
	}
	if interrupted {
		return errors.New(o.msg.T("the collection was interrupted before finishing, and the package is partial"))
	}
	return nil
}
