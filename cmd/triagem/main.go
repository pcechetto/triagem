// Comando triagem: coleta evidências (somente leitura) de pods e nós do Kubernetes.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // fuso disponível mesmo em imagem distroless (fase 3)

	"github.com/spf13/cobra"

	"github.com/pcechetto/triagem/internal/collect"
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
		Use:          "triagem",
		Short:        "Coleta evidências de incidentes no Kubernetes (somente leitura)",
		SilenceUsage: true,
	}
	f := raiz.PersistentFlags()
	f.StringVar(&o.kubeconfig, "kubeconfig", "", "caminho do kubeconfig (padrão: KUBECONFIG ou ~/.kube/config)")
	f.StringVar(&o.contexto, "context", "", "contexto do kubeconfig (padrão: current-context)")
	f.StringVar(&o.saida, "saida", "./triagem-out", "diretório base dos pacotes")
	f.StringVar(&o.fuso, "fuso", "America/Sao_Paulo", "fuso dos horários no resumo.md")
	f.Int64Var(&o.tail, "tail", 500, "linhas de log por container (atual e previous)")
	f.DurationVar(&o.timeout, "timeout", 30*time.Second, "tempo máximo da coleta")

	raiz.AddCommand(
		&cobra.Command{
			Use:   "pod <namespace>/<pod>",
			Short: "Coleta evidências de um pod",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				ns, nome, ok := strings.Cut(args[0], "/")
				if !ok || ns == "" || nome == "" {
					return fmt.Errorf("use <namespace>/<pod>, recebido %q", args[0])
				}
				return executar(cmd, o, func(ctx context.Context, c *collect.Coletor) (*evidencia.Pacote, error) {
					return c.ColetarPod(ctx, ns, nome)
				})
			},
		},
		&cobra.Command{
			Use:     "node <nó>",
			Aliases: []string{"no"},
			Short:   "Coleta evidências de um nó",
			Args:    cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				return executar(cmd, o, func(ctx context.Context, c *collect.Coletor) (*evidencia.Pacote, error) {
					return c.ColetarNo(ctx, args[0])
				})
			},
		},
		&cobra.Command{
			Use:   "version",
			Short: "Mostra a versão",
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintln(cmd.OutOrStdout(), versao)
			},
		},
	)
	return raiz
}

func executar(cmd *cobra.Command, o *opcoes, coletar func(context.Context, *collect.Coletor) (*evidencia.Pacote, error)) error {
	loc, err := time.LoadLocation(o.fuso)
	if err != nil {
		return fmt.Errorf("fuso inválido %q: %w", o.fuso, err)
	}
	cs, contexto, err := kube.NovoCliente(kube.Opcoes{
		Kubeconfig: o.kubeconfig,
		Contexto:   o.contexto,
		UserAgent:  "triagem/" + versao,
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), o.timeout)
	defer cancel()

	c := collect.Novo(cs)
	c.TailLinhas = o.tail
	p, err := coletar(ctx, c)
	if err != nil {
		return err
	}
	p.Contexto = contexto
	p.VersaoCLI = versao
	if v, err := cs.Discovery().ServerVersion(); err == nil {
		p.VersaoCluster = v.GitVersion
	} else {
		p.Lacuna("versão do cluster não obtida: %v", err)
	}

	dir, err := report.Escrever(o.saida, p, loc)
	if err != nil {
		return fmt.Errorf("gravando pacote: %w", err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "pacote gerado: %s\n", dir)
	if n := len(p.Lacunas); n > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "%d lacuna(s) registrada(s); veja a seção \"Lacunas da coleta\" em resumo.md\n", n)
	}
	return nil
}
