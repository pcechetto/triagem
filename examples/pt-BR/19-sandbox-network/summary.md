# Evidências: pod triagem-lab/sandbox-865b6874bf-dc9nz

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 16:30:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-dc9nz`, resolvido como Pod triagem-lab/sandbox-865b6874bf-dc9nz
  - Pod triagem-lab/sandbox-865b6874bf-dc9nz existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-dc9nz

O pod não inicia: há 4 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/14/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "63e84c4f842f4ee43fb3315a5e4c1964bf36426055cd13e97fbf8f1474fdb017": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T19:26:37Z`
- `evidence.json` `/collectedAt`: `2026-12-24T19:30:57Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-dc9nz -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-dc9nz`

## Fatos principais

- 2026-12-24 16:26:37: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 16:26:37: condição Ready=False (ContainersNotReady)
- 2026-12-24 16:26:37: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:30:43: Pod/sandbox-865b6874bf-dc9nz: FailedCreatePodSandBox 20x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … fbf8f1474fdb017": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 16:26:37
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-24 16:26:37, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 16:26:37 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 16:26:37 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 16:26:37 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:31 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-477bg | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-l5mt8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-p9lnk | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-7hksq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-7zzw7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-cph4f | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-dc9nz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-wf577 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 16:26:19 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-24 16:26:21 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 16:26:31 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | pod criado |
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-dc9nz to triagem-worker2 |
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2e0c166b9566e6d9b5d13dac85beb176971061162f2fac831d14ce609e552656": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:26:37 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-dc9nz |
| 2026-12-24 16:26:50 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6ab8b6a897251d0ae00c4510410182f71a0175f6ba3bbc8462e8bc30c95d105b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:04 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e6af5d4f121a2405f0d990c7cabf6da4d2be01e6558ffa956c661446091cee4c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:17 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b9a4aa01c3d05a7674e529bf488b29d44239e06f0699b25dd1b6eb29482d351b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:31 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "4bd992df616deb9fccf5f2eb9cfc98e7e14639bc405f5c6dcb6b689fb5fa90e1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:46 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b97eabb3880d972a20742f5fa495fcbdccaaa6e78173d84c6a1ff87b6ba4e6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:01 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9a2388ad5d68a5172fe54e00c652539d7298c2806d66fdaf2a52e15042d79530": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:15 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a22aa8e09303bd1fb9372dcf1ac3bd157dd5ce9e51523310a08f73737deb8491": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:26 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "565f78071853ee3d074e8b3785cac40d1071bbada8e4ed0a40116aef0b08b114": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:30:43 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "63e84c4f842f4ee43fb3315a5e4c1964bf36426055cd13e97fbf8f1474fdb017": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (11x, primeiro em 2026-12-24 16:28:38) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
