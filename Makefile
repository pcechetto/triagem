# Target legend: [L] read-only, [M] changes the local machine, [C] changes the lab cluster,
# [AWS] creates or deletes in an AWS account, which costs money.
CLUSTER       ?= triagem
KCTX          ?= kind-$(CLUSTER)
SA_KUBECONFIG ?= $(HOME)/.kube/triagem-sa.config
VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PLATFORMS     ?= windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64
IMAGE         ?= ghcr.io/pcechetto/triagem
IMAGE_ARCH    ?= $(shell go env GOARCH)

.PHONY: help build release test web web-test rancher-extension rancher-catalog rancher-extension-test rancher-e2e cluster scenarios rbac rbac-check kubeconfig-sa e2e e2e-node metrics image webhook webhook-e2e examples clean-scenarios clean-cluster rancher-lab clean-rancher-lab eks-plan eks-lab eks-e2e eks-check clean-eks-lab

help: ## [L] lists the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-z0-9-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# CGO_ENABLED=0: static binary, independent of the workstation's libc.
build: ## [M] builds bin/triagem
	CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$(VERSION)" -o bin/triagem ./cmd/triagem

release: ## [M] packages for Windows, macOS and Linux in dist/, with SHA256SUMS (DIST_URL optional)
	VERSION=$(VERSION) PLATFORMS="$(PLATFORMS)" DIST_URL="$(DIST_URL)" ./hack/release.sh

test: ## [L] unit tests (client-go fake) and golden files
	go test ./...

# Rancher does not cache, and by default refuses, an extension file over 30 MB, so the
# module goes compressed and the page decompresses it. wasm_exec.js is the loader of Go;
# it only works with the module built by the same version.
WEB_MAX_BYTES := 30000000

web: ## [M] builds the collector of the Rancher extension (WebAssembly) in bin/web/
	mkdir -p bin/web
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o bin/web/triagem.wasm ./cmd/triagem-web
	gzip -9 -n -c bin/web/triagem.wasm > bin/web/triagem.wasm.gz
	rm bin/web/triagem.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" bin/web/
	@size=$$(wc -c < bin/web/triagem.wasm.gz); echo "bin/web/triagem.wasm.gz: $$size bytes"; test $$size -lt $(WEB_MAX_BYTES)

rancher-extension: web ## [M] builds the Rancher extension in bin/rancher-extension/ (needs Node 24 and jq)
	./hack/rancher-extension.sh $(VERSION)

rancher-catalog: rancher-extension ## [M] builds the catalog image of the extension for this architecture (needs Helm)
	./hack/rancher-catalog.sh
	docker build --build-arg TARGETARCH=$(IMAGE_ARCH) -t $(IMAGE)-rancher:$(VERSION:v%=%) -f rancher-extension/Dockerfile bin/rancher-catalog

rancher-extension-test: ## [L] unit tests of the page of the Rancher extension (needs Node 24)
	cd rancher-extension && npm test

# Node may hang when it exits, after the tests passed (nodejs/node#54918): by default, go
# test only gives up after 11 min.
web-test: ## [L] tests the collector of the Rancher extension compiled to WebAssembly (needs Node)
	GOOS=js GOARCH=wasm go test -timeout 2m -exec "$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/triagem-web ./internal/web

cluster: ## [C] creates the kind cluster (4 nodes, one with memory pressure) and waits for the nodes
	CLUSTER=$(CLUSTER) ./hack/cluster.sh

scenarios: ## [C] applies the 18 failure scenarios in triagem-lab
	kubectl --context $(KCTX) apply -f scenarios/
	kubectl --context $(KCTX) -n triagem-lab wait --for=condition=Available deploy/rollout --timeout=180s
	kubectl --context $(KCTX) -n triagem-lab set env deploy/rollout RELEASE=2

rbac: ## [C] applies the production RBAC (read and impersonation) and the lab SA
	kubectl --context $(KCTX) apply -f deploy/rbac-read.yaml -f deploy/rbac-impersonate.yaml -f deploy/lab-sa.yaml

rbac-check: ## [L] checks the RBAC with kubectl auth can-i
	CTX=$(KCTX) ./hack/rbac-check.sh

kubeconfig-sa: ## [M] writes the lab SA kubeconfig (SA_KUBECONFIG) with a 1h token
	CTX=$(KCTX) OUT=$(SA_KUBECONFIG) ./hack/kubeconfig-sa.sh

e2e: rbac scenarios kubeconfig-sa ## [C] applies scenarios and RBAC, then collects as the lab SA impersonating the read identity
	TRIAGEM_KUBECONFIG=$(SA_KUBECONFIG) go test -tags e2e -count=1 -v -timeout 10m ./test/e2e

e2e-node: rbac kubeconfig-sa ## [C] pauses a worker for about 1 min and checks the packages of a node that lost contact
	kubectl --context $(KCTX) apply -f scenarios/00-namespace.yaml
	export CLUSTER=$(CLUSTER) CTX=$(KCTX); trap './hack/node-down.sh up' EXIT; ./hack/node-down.sh down && \
	TRIAGEM_KUBECONFIG=$(SA_KUBECONFIG) TRIAGEM_LOST_NODE=$(CLUSTER)-worker2 go test -tags e2e -count=1 -v -timeout 5m -run TestLostNode ./test/e2e

metrics: ## [C] optional: installs metrics-server and its RBAC in the lab; make e2e then checks the real usage
	CTX=$(KCTX) ./hack/metrics-server.sh

image: ## [M] builds the container image for this architecture, with the binary of the release package (recreates dist/)
	$(MAKE) release PLATFORMS=linux/$(IMAGE_ARCH)
	docker build --build-arg TARGETARCH=$(IMAGE_ARCH) -t $(IMAGE):$(VERSION) .

webhook: image ## [C][M] installs the image, the Helm chart and an Alertmanager in the lab
	CLUSTER=$(CLUSTER) CTX=$(KCTX) IMAGE=$(IMAGE):$(VERSION) ./hack/webhook.sh

webhook-e2e: scenarios webhook ## [C][M] sends an alert through Alertmanager and checks the package (restarts the webhook pod)
	TRIAGEM_WEBHOOK_CONTEXT=$(KCTX) go test -tags e2e -count=1 -v -timeout 10m -run TestWebhookInCluster ./test/e2e

examples: build e2e ## [C][M] regenerates examples/ and the presentation pages (deletes 1 lab pod, pauses a worker)
	CTX=$(KCTX) KC=$(SA_KUBECONFIG) ./hack/examples.sh
	python3 -I hack/presentation.py

clean-scenarios: ## [C] deletes the triagem-lab namespace
	kubectl --context $(KCTX) delete namespace triagem-lab --ignore-not-found

clean-cluster: ## [C] deletes the whole kind cluster
	kind delete cluster --name $(CLUSTER)

rancher-lab: ## [C] creates a Rancher and a K3s cluster registered in it, apart from kind
	./hack/rancher-lab.sh up

# The browsers are the ones of Playwright: npx --prefix rancher-extension playwright install chromium-headless-shell firefox
# All of them run, even if one fails: E2E_BROWSERS="chromium firefox".
E2E_BROWSERS ?= chromium
rancher-e2e: rancher-extension ## [C] installs the extension in the Rancher lab and uses it in a real browser
	./hack/rancher-lab.sh extension
	kubectl --kubeconfig $(HOME)/.kube/triagem-rancher/direct.config apply -f scenarios/01-oomkill.yaml -f rancher-extension/e2e/hostile.yaml -f rancher-extension/e2e/observed.yaml
	cd rancher-extension && failed=0; for b in $(E2E_BROWSERS); do echo "browser: $$b"; E2E_BROWSER=$$b node --test --test-timeout=180000 e2e/extension.test.mjs e2e/observed.test.mjs || failed=1; done; exit $$failed

clean-rancher-lab: ## [C] deletes the Rancher lab
	./hack/rancher-lab.sh down

# The EKS lab costs money until make clean-eks-lab ends. Steps: docs/development.md.
EKS_DIR := $(HOME)/.kube/triagem-eks

eks-plan: ## [L] shows what the EKS lab would create in AWS (VARS="-var karpenter=true" for its other parts)
	./hack/eks-lab.sh plan $(VARS)

eks-lab: ## [AWS] creates or changes the EKS lab as in the last make eks-plan; it costs money
	./hack/eks-lab.sh up

eks-e2e: export KUBECONFIG = $(EKS_DIR)/admin.config
eks-e2e: ## [C] make e2e in the EKS lab, without the scenarios of the pressure node of kind
	TRIAGEM_SKIP_SCENARIOS=pressure,node-pressure $(MAKE) e2e KCTX=triagem-lab SA_KUBECONFIG=$(EKS_DIR)/sa.config

eks-check: ## [L] lists what still exists in AWS, and fails if there is something
	./hack/eks-lab.sh check

clean-eks-lab: ## [AWS] deletes the EKS lab and checks that nothing was left
	./hack/eks-lab.sh down
