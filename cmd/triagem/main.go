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
	"github.com/pcechetto/triagem/internal/evidencia"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

var versao = "dev" // definida via -ldflags "-X main.versao=..."

type opcoes struct {
	kubeconfig string
	contexto   string
	saida      string
	fuso       string
	tail       int64
	timeout    time.Duration
	maxPods    int
	impersonar bool
}

// comDica acrescenta ao erro o próximo passo provável (credencial, VPN, RBAC).
func comDica(err error) error {
	if d := doctor.DicaAutenticacao(err); d != "" {
		return fmt.Errorf("%w\n  -> %s", err, d)
	}
	return err
}

func (o *opcoes) kubeOpcoes(impersonar bool) kube.Opcoes {
	return kube.Opcoes{Kubeconfig: o.kubeconfig, Contexto: o.contexto, UserAgent: "triagem/" + versao, Impersonar: impersonar}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := novoRaiz().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func novoRaiz() *cobra.Command {
	o := &opcoes{}
	raiz := &cobra.Command{
		Use:   "triagem",
		Short: "Coleta evidências de incidentes no Kubernetes (somente leitura)",
		Long: `Coleta evidências de incidentes no Kubernetes e gera um pacote com summary.md,
evidence.json e os arquivos brutos (raw/). Somente leitura: todo pedido passa por uma
trava no cliente que só permite GET e bloqueia secrets, configmaps, exec, attach,
portforward e proxy.`,
		SilenceUsage: true,
	}
	f := raiz.PersistentFlags()
	f.StringVar(&o.kubeconfig, "kubeconfig", "", "caminho do kubeconfig (padrão: KUBECONFIG ou ~/.kube/config)")
	f.StringVar(&o.contexto, "context", "", "contexto do kubeconfig (padrão: current-context)")
	f.StringVar(&o.saida, "output-dir", "./triagem-out", "diretório base dos pacotes")
	f.StringVar(&o.fuso, "timezone", "America/Sao_Paulo", "fuso dos horários no summary.md")
	f.Int64Var(&o.tail, "tail", 500, "linhas de log por container (atual e previous)")
	f.DurationVar(&o.timeout, "timeout", 60*time.Second, "tempo máximo da coleta")
	f.IntVar(&o.maxPods, "max-pods", 5, "pods problemáticos coletados quando o alvo é um deployment")
	f.BoolVar(&o.impersonar, "impersonate", false, "impersona a identidade de leitura triagem:leitura (exige deploy/rbac-*.yaml no cluster)")

	raiz.AddCommand(cmdCollect(o), cmdPod(o), cmdDeploy(o), cmdNode(o), cmdDoctor(o),
		&cobra.Command{
			Use:   "version",
			Short: "Mostra a versão",
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintln(cmd.OutOrStdout(), versao)
			},
		})
	return raiz
}

const ajudaNamespace = `Namespace, em ordem: o do alvo (<ns>/<nome>), o de -n, o do contexto (definido
pelo kubens ou por kubectl config set-context --current --namespace) e, se o alvo
não estiver no namespace do contexto ou o contexto não tiver namespace, a busca
em todos os namespaces. Sem --context, usa o current-context.`

func cmdCollect(o *opcoes) *cobra.Command {
	var namespace, tipo string
	cmd := &cobra.Command{
		Use:   "collect [<namespace>/]<alvo>",
		Short: "Coleta a partir do que veio na trigger: ns/pod, pod, ns/deployment ou deployment",
		Long: `Resolve o alvo na ordem: pod existente, deployment existente e, se o nome tiver
o formato <deployment>-<hash>-<sufixo> de um pod que já foi substituído, o deployment
derivado do nome.

` + ajudaNamespace,
		Example: `  triagem collect api-7c9f8d6b5-x2k4q
  triagem collect api
  triagem collect loja/api-7c9f8d6b5-x2k4q
  triagem collect api -n loja --context prod-loja`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return coletarAlvo(cmd, o, args[0], namespace, tipo)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", ajudaFlagNamespace)
	cmd.Flags().StringVar(&tipo, "type", collect.TipoAuto, "auto, pod ou deploy")
	return cmd
}

const ajudaFlagNamespace = "namespace do alvo (padrão: o do contexto; se não achar, todos)"

func cmdPod(o *opcoes) *cobra.Command {
	var namespace string
	cmd := &cobra.Command{
		Use:   "pod [<namespace>/]<pod>",
		Short: "Coleta evidências de um pod",
		Long: `Coleta evidências de um pod. Se o pod já foi substituído e o nome tiver o formato
<deployment>-<hash>-<sufixo>, coleta o deployment derivado do nome.

` + ajudaNamespace,
		Example: `  triagem pod api-7c9f8d6b5-x2k4q
  triagem pod api-7c9f8d6b5-x2k4q -n loja
  triagem pod loja/api-7c9f8d6b5-x2k4q`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return coletarAlvo(cmd, o, args[0], namespace, collect.TipoPod)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", ajudaFlagNamespace)
	return cmd
}

func cmdDeploy(o *opcoes) *cobra.Command {
	var namespace string
	cmd := &cobra.Command{
		Use:     "deploy [<namespace>/]<deployment>",
		Aliases: []string{"deployment"},
		Short:   "Coleta evidências de um deployment e dos seus pods problemáticos",
		Long:    "Coleta evidências de um deployment e dos seus pods problemáticos (até --max-pods).\n\n" + ajudaNamespace,
		Example: `  triagem deploy api
  triagem deploy api -n loja --max-pods 3
  triagem deploy loja/api`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return coletarAlvo(cmd, o, args[0], namespace, collect.TipoDeploy)
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", ajudaFlagNamespace)
	return cmd
}

// coletarAlvo é o caminho comum de collect, pod e deploy: resolve o namespace
// (alvo, -n, contexto, todos) e registra a resolução no pacote.
func coletarAlvo(cmd *cobra.Command, o *opcoes, alvo, namespace, tipo string) error {
	nsContexto := kube.NamespaceDoContexto(o.kubeOpcoes(false))
	return executar(cmd, o, func(ctx context.Context, c *collect.Coletor) (*evidencia.Pacote, error) {
		return c.Coletar(ctx, collect.Pedido{Entrada: alvo, Namespace: namespace, NamespaceContexto: nsContexto, Tipo: tipo, MaxPods: o.maxPods})
	})
}

func cmdNode(o *opcoes) *cobra.Command {
	return &cobra.Command{
		Use:     "node <nó>",
		Short:   "Coleta evidências de um nó",
		Example: "  triagem node worker-03",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return executar(cmd, o, func(ctx context.Context, c *collect.Coletor) (*evidencia.Pacote, error) {
				return c.ColetarNo(ctx, args[0])
			})
		},
	}
}

func cmdDoctor(o *opcoes) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Verifica, sem alterar nada, se esta estação consegue coletar no cluster",
		Long: `Confere alcance da API e credencial e as permissões que a coleta usa. Com
--impersonate, confere também a impersonation da identidade de leitura e se ela
não tem permissão demais. Usa SelfSubjectAccessReview, como o kubectl auth can-i:
nada é gravado no cluster.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfgProprio, contexto, err := kube.Config(o.kubeOpcoes(false))
			if err != nil {
				return comDica(err)
			}
			cfgEfetivo, _, err := kube.Config(o.kubeOpcoes(o.impersonar))
			if err != nil {
				return comDica(err)
			}
			proprio, err := kubernetes.NewForConfig(cfgProprio)
			if err != nil {
				return err
			}
			efetivo, err := kubernetes.NewForConfig(cfgEfetivo)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			itens := doctor.Rodar(ctx, doctor.Entrada{Contexto: contexto, Proprio: proprio, Efetivo: efetivo, Impersonar: o.impersonar})
			if !doctor.Imprimir(cmd.OutOrStdout(), itens) {
				return fmt.Errorf("há verificações com falha; a coleta pode não funcionar neste contexto")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\npronto para coletar neste contexto")
			return nil
		},
	}
}

func executar(cmd *cobra.Command, o *opcoes, coletar func(context.Context, *collect.Coletor) (*evidencia.Pacote, error)) error {
	loc, err := time.LoadLocation(o.fuso)
	if err != nil {
		return fmt.Errorf("fuso inválido %q: %w", o.fuso, err)
	}
	cs, contexto, err := kube.NovoCliente(o.kubeOpcoes(o.impersonar))
	if err != nil {
		return comDica(err)
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), o.timeout)
	defer cancel()

	c := collect.Novo(cs)
	c.TailLinhas = o.tail
	if o.impersonar {
		c.Acesso = collect.AcessoImpersonado
	}
	p, err := coletar(ctx, c)
	if err != nil {
		return comDica(err)
	}
	p.Contexto = contexto
	p.VersaoCLI = versao
	if v, err := cs.Discovery().ServerVersion(); err == nil {
		p.VersaoCluster = v.GitVersion
	} else {
		p.Lacuna(evidencia.LacunaClusterVersionUnavailable, "versão do cluster não obtida: %v", err)
	}

	if v, err := os.ReadFile("/proc/version"); err == nil {
		if aviso := report.AvisoDestino(o.saida, string(v)); aviso != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), aviso)
		}
	}
	dir, err := report.Escrever(o.saida, p, loc)
	if err != nil {
		return fmt.Errorf("gravando pacote: %w", err)
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	fmt.Fprintf(cmd.OutOrStdout(), "pacote gerado: %s\n", dir)
	if n := len(p.Lacunas); n > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "%d lacuna(s) registrada(s); veja a seção \"Lacunas da coleta\" em summary.md\n", n)
	}
	return nil
}
