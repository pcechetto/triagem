# Legenda dos alvos: [L] somente leitura, [M] altera a máquina local, [C] altera o cluster de laboratório.
CLUSTER       ?= triagem
KCTX          ?= kind-$(CLUSTER)
SA_KUBECONFIG ?= $(HOME)/.kube/triagem-sa.config
VERSAO        ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

PLATAFORMAS   ?= windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64

.PHONY: exemplos build release test cluster cenarios rbac rbac-check kubeconfig-sa e2e limpar-cenarios limpar-cluster

# CGO_ENABLED=0: binário estático, sem depender da libc da estação.
build: ## [M] compila bin/triagem
	CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$(VERSAO)" -o bin/triagem ./cmd/triagem

release: ## [M] binários para Windows, macOS e Linux em dist/, com SHA256SUMS
	VERSAO=$(VERSAO) PLATAFORMAS="$(PLATAFORMAS)" URL_DISTRIBUICAO="$(URL_DISTRIBUICAO)" ./hack/release.sh

test: ## [L] testes unitários (client-go fake) e golden files
	go test ./...

cluster: ## [C] cria o cluster kind
	kind create cluster --name $(CLUSTER) --config hack/kind.yaml

cenarios: ## [C] aplica os 6 cenários de falha em triagem-lab
	kubectl --context $(KCTX) apply -f scenarios/

rbac: ## [C] aplica o RBAC de produção (leitura e impersonation) e a SA do laboratório
	kubectl --context $(KCTX) apply -f deploy/rbac-leitura.yaml -f deploy/rbac-impersonar.yaml -f deploy/lab-sa.yaml

rbac-check: ## [L] valida o RBAC com kubectl auth can-i
	CTX=$(KCTX) ./hack/rbac-check.sh

kubeconfig-sa: ## [M] gera $(SA_KUBECONFIG) com token de 1h da SA
	CTX=$(KCTX) SAIDA=$(SA_KUBECONFIG) ./hack/kubeconfig-sa.sh

e2e: rbac cenarios kubeconfig-sa ## [C] aplica cenários e RBAC, depois coleta como a SA do lab impersonando a identidade de leitura
	TRIAGEM_KUBECONFIG=$(SA_KUBECONFIG) go test -tags e2e -count=1 -v -timeout 10m ./test/e2e

exemplos: build e2e ## [C][M] gera exemplos/ para apresentação (apaga 1 pod do lab)
	CTX=$(KCTX) KC=$(SA_KUBECONFIG) ./hack/exemplos.sh
	python3 -I hack/apresentacao.py

limpar-cenarios: ## [C] remove o namespace triagem-lab
	kubectl --context $(KCTX) delete namespace triagem-lab --ignore-not-found

limpar-cluster: ## [C] apaga o cluster kind inteiro
	kind delete cluster --name $(CLUSTER)
