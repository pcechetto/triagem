# Evidências: pod triagem-lab/sandbox-865b6874bf-9w8gp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:38:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-9w8gp`, resolvido como Pod triagem-lab/sandbox-865b6874bf-9w8gp
  - Pod triagem-lab/sandbox-865b6874bf-9w8gp existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 20x em Pod/sandbox-865b6874bf-9w8gp, último em 2026-12-26 15:38:41
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-26 15:34:25: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 15:34:25: condição Ready=False (ContainersNotReady)
- 2026-12-26 15:34:25: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:38:41: Pod/sandbox-865b6874bf-9w8gp: FailedCreatePodSandBox 20x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … bb71a7f404a7a2b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-9w8gp

O pod não inicia: há 4 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c3cc0a224f8e90764070a2fac48f008989f24ac8a0108b31fbb71a7f404a7a2b": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-26T18:34:25Z`
- `evidence.json` `/collectedAt`: `2026-12-26T18:38:48Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-9w8gp -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-9w8gp`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 15:34:25
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-26 15:34:25, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (ContainerCreating); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 15:34:25 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 15:34:25 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 15:34:25 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-qr62z | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-dbj6v | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c8lhr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-g8hq9 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-w8sh8 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-9w8gp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-99n2w | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 15:34:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 15:34:25 | Pod/sandbox-865b6874bf-9w8gp | pod criado |
| 2026-12-26 15:34:25 | Pod/sandbox-865b6874bf-9w8gp | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-9w8gp to triagem-worker |
| 2026-12-26 15:34:25 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-9w8gp |
| 2026-12-26 15:34:26 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "41a0f254e3062152d3eb51326d6b2e0172b3131d7acc7aff98d33fbede8c503e": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:34:39 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "28736ae7d7c54c8df436645951cf5fe2d899b75ea148f96115ed7fa58d23e7cb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:34:52 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b2446bd51a3ecb38e2c182592fe37df0f3a71094f8c53ac65a36fff5ba3952e8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:35:07 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5c06b4bcdd3b73513ae41b79cb73a4dd50be8b3c04d06d3bb715f86732457c17": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:35:22 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "0f4096bc3d2cf2fe07845558737f88da7b5e3f0fb10f8ded1300f5d9a10f4a74": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:35:35 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "35534b70cd0a6cf7128f54c1afe28f2723631d00637958af50ed78bcf6d6baaf": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:35:49 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "161fa9fd1327657ca064b51cb1c1e37a673bcb47b5d1a1359cf634aef3d724bc": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:36:03 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "af406ea2b15e0d794a479fdbf1cf1f0b0516c3aa04cc59e1c9781e8354af533d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:36:15 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "8dd1a1e6204b082b4dca546775d0a6aa23e04ccfcb193c32d9db5e269917eeb7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 15:38:41 | Pod/sandbox-865b6874bf-9w8gp | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c3cc0a224f8e90764070a2fac48f008989f24ac8a0108b31fbb71a7f404a7a2b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (11x, primeiro em 2026-12-26 15:36:29) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
