// Comando triagem: coleta evidências (somente leitura) de pods, deployments e nós do Kubernetes.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // fuso disponível mesmo em imagem distroless (fase 3)

	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/doctor"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

var version = "dev" // definida via -ldflags "-X main.versao=..."

type options struct {
	kubeconfig  string
	kubeContext string
	outputDir   string
	timezone    string
	tail        int64
	timeout     time.Duration
	maxPods     int
	impersonate bool
}

// withHint acrescenta ao erro o próximo passo provável (credencial, VPN, RBAC).
func withHint(err error) error {
	if d := doctor.AuthHint(err); d != "" {
		return fmt.Errorf("%w\n  -> %s", err, d)
	}
	return err
}

func (o *options) kubeOptions(impersonate bool) kube.Options {
	return kube.Options{Kubeconfig: o.kubeconfig, Context: o.kubeContext, UserAgent: "triagem/" + version, Impersonate: impersonate}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := newRoot().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func newRoot() *cobra.Command {
	o := &options{}
	root := &cobra.Command{
		Use:   "triagem",
		Short: "Coleta evidências de incidentes no Kubernetes (somente leitura)",
		Long: `Coleta evidências de incidentes no Kubernetes e gera um pacote com summary.md,
evidence.json e os arquivos brutos (raw/). Somente leitura: todo pedido passa por uma
trava no cliente que só permite GET e bloqueia secrets, configmaps, exec, attach,
portforward e proxy.`,
		SilenceUsage: true,
	}
	f := root.PersistentFlags()
	f.StringVar(&o.kubeconfig, "kubeconfig", "", "caminho do kubeconfig (padrão: KUBECONFIG ou ~/.kube/config)")
	f.StringVar(&o.kubeContext, "context", "", "contexto do kubeconfig (padrão: current-context)")
	f.StringVar(&o.outputDir, "output-dir", "./triagem-out", "diretório base dos pacotes")
	f.StringVar(&o.timezone, "timezone", "America/Sao_Paulo", "fuso dos horários no summary.md")
	f.Int64Var(&o.tail, "tail", 500, "linhas de log por container (atual e previous)")
	f.DurationVar(&o.timeout, "timeout", 60*time.Second, "tempo máximo da coleta")
	f.IntVar(&o.maxPods, "max-pods", 5, "pods problemáticos coletados quando o alvo é um deployment")
	f.BoolVar(&o.impersonate, "impersonate", false, "impersona a identidade de leitura triagem:leitura (exige deploy/rbac-*.yaml no cluster)")

	root.AddCommand(cmdCollect(o), cmdPod(o), cmdDeploy(o), cmdNode(o), cmdDoctor(o),
		&cobra.Command{
			Use:   "version",
			Short: "Mostra a versão",
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintln(cmd.OutOrStdout(), version)
			},
		})
	return root
}

const namespaceHelp = `Namespace, em ordem: o do alvo (<ns>/<nome>), o de -n, o do contexto (definido
pelo kubens ou por kubectl config set-context --current --namespace) e, se o alvo
não estiver no namespace do contexto ou o contexto não tiver namespace, a busca
em todos os namespaces. Sem --context, usa o current-context.`

func cmdCollect(o *options) *cobra.Command {
	var namespace, kind string
	cmd := &cobra.Command{
		Use:   "collect [<namespace>/]<alvo>",
		Short: "Coleta a partir do que veio na trigger: ns/pod, pod, ns/deployment ou deployment",
		Long: `Resolve o alvo na ordem: pod existente, deployment existente e, se o nome tiver
o formato <deployment>-<hash>-<sufixo> de um pod que já foi substituído, o deployment
derivado do nome.

` + namespaceHelp,
		Example: `  triagem collect api-7c9f8d6b5-x2k4q
  triagem collect api
  triagem collect loja/api-7c9f8d6b5-x2k4q
  triagem collect api -n loja --context prod-loja`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, kind)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", namespaceFlagHelp)
	cmd.Flags().StringVar(&kind, "type", collect.KindAuto, "auto, pod ou deploy")
	return cmd
}

const namespaceFlagHelp = "namespace do alvo (padrão: o do contexto; se não achar, todos)"

func cmdPod(o *options) *cobra.Command {
	var namespace string
	cmd := &cobra.Command{
		Use:   "pod [<namespace>/]<pod>",
		Short: "Coleta evidências de um pod",
		Long: `Coleta evidências de um pod. Se o pod já foi substituído e o nome tiver o formato
<deployment>-<hash>-<sufixo>, coleta o deployment derivado do nome.

` + namespaceHelp,
		Example: `  triagem pod api-7c9f8d6b5-x2k4q
  triagem pod api-7c9f8d6b5-x2k4q -n loja
  triagem pod loja/api-7c9f8d6b5-x2k4q`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, collect.KindPod)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", namespaceFlagHelp)
	return cmd
}

func cmdDeploy(o *options) *cobra.Command {
	var namespace string
	cmd := &cobra.Command{
		Use:     "deploy [<namespace>/]<deployment>",
		Aliases: []string{"deployment"},
		Short:   "Coleta evidências de um deployment e dos seus pods problemáticos",
		Long:    "Coleta evidências de um deployment e dos seus pods problemáticos (até --max-pods).\n\n" + namespaceHelp,
		Example: `  triagem deploy api
  triagem deploy api -n loja --max-pods 3
  triagem deploy loja/api`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return collectTarget(cmd, o, args[0], namespace, collect.KindDeploy)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", namespaceFlagHelp)
	return cmd
}

// collectTarget é o caminho comum de collect, pod e deploy: resolve o namespace
// (alvo, -n, contexto, todos) e registra a resolução no pacote.
func collectTarget(cmd *cobra.Command, o *options, target, namespace, kind string) error {
	contextNS := kube.ContextNamespace(o.kubeOptions(false))
	return run(cmd, o, func(ctx context.Context, c *collect.Collector) (*evidence.Package, error) {
		return c.Collect(ctx, collect.Request{Input: target, Namespace: namespace, ContextNamespace: contextNS, Kind: kind, MaxPods: o.maxPods})
	})
}

func cmdNode(o *options) *cobra.Command {
	return &cobra.Command{
		Use:     "node <nó>",
		Short:   "Coleta evidências de um nó",
		Example: "  triagem node worker-03",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, o, func(ctx context.Context, c *collect.Collector) (*evidence.Package, error) {
				return c.CollectNode(ctx, args[0])
			})
		},
	}
}

func cmdDoctor(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Verifica, sem alterar nada, se esta estação consegue coletar no cluster",
		Long: `Confere alcance da API e credencial e as permissões que a coleta usa. Com
--impersonate, confere também a impersonation da identidade de leitura e se ela
não tem permissão demais. Usa SelfSubjectAccessReview, como o kubectl auth can-i:
nada é gravado no cluster.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfgOwn, kubeContext, err := kube.Config(o.kubeOptions(false))
			if err != nil {
				return withHint(err)
			}
			cfgEffective, _, err := kube.Config(o.kubeOptions(o.impersonate))
			if err != nil {
				return withHint(err)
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
			items := doctor.Run(ctx, doctor.Input{Context: kubeContext, Own: own, Effective: effective, Impersonate: o.impersonate})
			if !doctor.Print(cmd.OutOrStdout(), items) {
				return fmt.Errorf("há verificações com falha; a coleta pode não funcionar neste contexto")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\npronto para coletar neste contexto")
			return nil
		},
	}
}

func run(cmd *cobra.Command, o *options, collectFn func(context.Context, *collect.Collector) (*evidence.Package, error)) error {
	loc, err := time.LoadLocation(o.timezone)
	if err != nil {
		return fmt.Errorf("fuso inválido %q: %w", o.timezone, err)
	}
	cs, kubeContext, err := kube.NewClient(o.kubeOptions(o.impersonate))
	if err != nil {
		return withHint(err)
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), o.timeout)
	defer cancel()

	c := collect.New(cs)
	c.TailLines = o.tail
	if o.impersonate {
		c.Access = collect.AccessImpersonated
	}
	p, err := collectFn(ctx, c)
	if err != nil {
		return withHint(err)
	}
	p.Context = kubeContext
	p.CLIVersion = version
	if v, err := cs.Discovery().ServerVersion(); err == nil {
		p.ClusterVersion = v.GitVersion
	} else {
		p.Gap(evidence.GapClusterVersionUnavailable, "versão do cluster não obtida: %v", err)
	}

	if v, err := os.ReadFile("/proc/version"); err == nil {
		if warning := report.DestinationWarning(o.outputDir, string(v)); warning != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), warning)
		}
	}
	dir, err := report.Write(o.outputDir, p, loc)
	if err != nil {
		return fmt.Errorf("gravando pacote: %w", err)
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	fmt.Fprintf(cmd.OutOrStdout(), "pacote gerado: %s\n", dir)
	if n := len(p.Gaps); n > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "%d lacuna(s) registrada(s); veja a seção \"Lacunas da coleta\" em summary.md\n", n)
	}
	return nil
}
