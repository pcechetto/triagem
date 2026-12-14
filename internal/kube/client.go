// Package kube monta o cliente do Kubernetes.
package kube

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type Opcoes struct {
	Kubeconfig string // vazio: regras padrão (KUBECONFIG, ~/.kube/config)
	Contexto   string // vazio: current-context
	UserAgent  string
}

// NovoCliente usa as regras padrão do kubeconfig. Se não houver kubeconfig,
// o DeferredLoadingClientConfig cai para a configuração in-cluster (token da
// ServiceAccount montado no pod), que é o caminho da fase 3.
// Devolve também o nome do contexto efetivo, registrado no pacote.
func NovoCliente(o Opcoes) (kubernetes.Interface, string, error) {
	regras := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		regras.ExplicitPath = o.Kubeconfig
	}
	sobrescritas := &clientcmd.ConfigOverrides{CurrentContext: o.Contexto}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(regras, sobrescritas)

	cfg, err := cc.ClientConfig()
	if err != nil {
		return nil, "", fmt.Errorf("carregando configuração do cluster: %w", err)
	}
	if o.UserAgent != "" {
		cfg.UserAgent = o.UserAgent
	}

	contexto := o.Contexto
	if contexto == "" {
		if raw, err := cc.RawConfig(); err == nil {
			contexto = raw.CurrentContext
		}
	}
	if contexto == "" {
		contexto = "in-cluster"
	}

	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, "", fmt.Errorf("criando cliente: %w", err)
	}
	return cs, contexto, nil
}
