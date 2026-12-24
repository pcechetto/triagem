# Evidências: pod triagem-lab/sandbox-865b6874bf-64r9d

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 13:31:47
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.0
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-64r9d`, resolvido como Pod triagem-lab/sandbox-865b6874bf-64r9d
  - Pod triagem-lab/sandbox-865b6874bf-64r9d existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-64r9d

O pod não inicia: há 2 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "82861def5f440daed8c2eb4acdd483f3b707bf97bdd1073e2604bb6c3937580f": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T16:28:56Z`
- `evidence.json` `/collectedAt`: `2026-12-24T16:31:47Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-64r9d -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-64r9d`

## Fatos principais

- 2026-12-24 13:28:56: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 13:28:56: condição Ready=False (ContainersNotReady)
- 2026-12-24 13:28:56: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 13:31:41: Pod/sandbox-865b6874bf-64r9d: FailedCreatePodSandBox 13x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 604bb6c3937580f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 13:28:56
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-24 13:28:56, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 13:28:56 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 13:28:56 |  |
| Ready | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 13:28:56 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 13:28:38 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 13:28:38 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 13:28:38 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 13:28:51 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-2jz4v | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-kcg94 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c9wps | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pdczn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-w8fgz | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-pm8gv | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-64r9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-22vch | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 13:28:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 13:28:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | pod criado |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-64r9d to triagem-worker |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "986d0b46c352db5ca55cda8ebd066824cf06f417ca4331f710778029ba6f29e7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:28:56 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-64r9d |
| 2026-12-24 13:29:09 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "03b5f6a00e3ed0be80ff76bb0b3a655457abf679d19e6e9ef59a73e8050fc563": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:23 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "587082ce97f9573bfaf3b1db4f8c3b6329a1160279a9c8dc69fd92ec0582bfd2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:35 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "43ff08d4a53f7ee6be8ab213d1f383578814740251e832397ad8118fbd885e67": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:50 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a4225fd210fa50294a7d0037bf98b15946d9adff4ad93c955f26881265d357d1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:04 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ba6192347ea6f2e793e30df6c607b56a3d590c4df9a67327d9c9bde2f0350314": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:15 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d87e0caf70c6ed946571be15ee7a04f1215c1819ee7ec6386a518f1955bcdb0e": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:30 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "abdbe3eebb75af5f1c6a11b5e43e71a8f858b71a12a3b57b26ba0b440a39d360": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:45 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a245a9cf386c2b7ae66ad1935e685b226e79e5384b46d198e75320db277a249b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:31:41 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "82861def5f440daed8c2eb4acdd483f3b707bf97bdd1073e2604bb6c3937580f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (4x, primeiro em 2026-12-24 13:31:00) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
