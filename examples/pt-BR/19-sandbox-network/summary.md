# Evidências: pod triagem-lab/sandbox-865b6874bf-896hk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 23:09:06
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.0
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-896hk`, resolvido como Pod triagem-lab/sandbox-865b6874bf-896hk
  - Pod triagem-lab/sandbox-865b6874bf-896hk existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-896hk

O pod não inicia: há 4 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3c529034a7ed673778505b1ebeabb3a6da8e35ab0f4497cd1c7d9824feaa18a0": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-23T02:04:37Z`
- `evidence.json` `/collectedAt`: `2026-12-23T02:09:06Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-896hk -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-896hk`

## Fatos principais

- 2026-12-22 23:04:37: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 23:04:37: condição Ready=False (ContainersNotReady)
- 2026-12-22 23:04:37: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:09:05: Pod/sandbox-865b6874bf-896hk: FailedCreatePodSandBox 21x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … c7d9824feaa18a0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 23:04:37
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-22 23:04:37, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 23:04:37 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 23:04:37 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:04:37 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:04:37 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 23:04:37 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:32 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jg7bh | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-thssb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-mxkp8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-nplrf | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-fqzzm | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-896hk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-8xjnz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 23:04:22 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 23:04:32 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | pod criado |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-896hk to triagem-worker2 |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "8b4186531add90312c45125189e37d24ed15445376ffc8db02ae0f03bf878490": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:04:37 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-896hk |
| 2026-12-22 23:04:50 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "99b10e8ae746cc1e03c7385df85c1bbbf5eeddc17333560418823d20fc46bdc2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:05 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "12d267859c442a478626cd208b15b4933a9729d29f037c11f115a1447cd13eb1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:17 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "460dc0429eab6110f579e371eb1a9433fc7a4a618a96197c276109182c9bd9da": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:30 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "037486a0f4507e0123695046f8829ca797ae1f4baf89aee3db0aaff121acdcfb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:41 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "46b0fd29153da2ea5ec69911bf50a6e67c8111c0c9b67fe6f91d6cc7e771d234": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:54 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "56239ef27a695f371665d0b0c04ba00eacc239b804355ef5feb6797468ee21c8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:06:07 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "719f9bc27d0f86da5b236c08ed860ff46c764220b50c836ff43ded6cb3afaff7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:06:19 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "750fa79bd03b6d8fa37589f816178751bedbcf0f18223268cde425fa2be9b894": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:09:05 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3c529034a7ed673778505b1ebeabb3a6da8e35ab0f4497cd1c7d9824feaa18a0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (12x, primeiro em 2026-12-22 23:06:32) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
