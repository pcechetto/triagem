# Evidências: pod triagem-lab/sandbox-865b6874bf-gldcv

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 18:19:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.10.0
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-gldcv`, resolvido como Pod triagem-lab/sandbox-865b6874bf-gldcv
  - Pod triagem-lab/sandbox-865b6874bf-gldcv existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-gldcv

O pod não inicia: há 2 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/14/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e872375a8e1e6454e114cf348108ae5ccebcf7e95dbe6b6efa55e243be7293d0": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-22T21:16:55Z`
- `evidence.json` `/collectedAt`: `2026-12-22T21:19:52Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-gldcv -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-gldcv`

## Fatos principais

- 2026-12-22 18:16:55: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 18:16:55: condição Ready=False (ContainersNotReady)
- 2026-12-22 18:16:55: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:51: Pod/sandbox-865b6874bf-gldcv: FailedCreatePodSandBox 15x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … a55e243be7293d0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 18:16:55
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-22 18:16:55, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 18:16:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 18:16:55 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:16:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:16:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 18:16:55 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:49 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/exitszero-6765dbb7cb-sqcb6 | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-wlgfw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-x2vh2 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-llfsm | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-vrzz9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-gldcv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-m57k4 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 18:16:37 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 18:16:39 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 18:16:49 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | pod criado |
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-gldcv to triagem-worker2 |
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a7edcf4a8987711c88278fc79cfca77653a37c0a6a040965eedd6b572cd53285": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:16:55 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-gldcv |
| 2026-12-22 18:17:07 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6c0a385302c3186a1e08373f8cf27a6f933b5384dc62fd68087e5c8579adfa27": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:19 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d51a481c40e4286ed982106c598c5614b47e294d2e84ff008cbd5271b80168d7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:33 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3af25690eb11249280403fa044ee03a5e4839705dccae9241df147ac12344a2d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:47 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "19ed8483d1365a6edae41af2f6eac6c966cb700e63430df7b09f8a3e35f75592": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:01 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2c09ed7fe44600c9b6b8194ca3ee220436bbc2a837a92d6cd2c89a6617eba5c0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:12 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7f3ffe69b65edbd39e7e718ade070ca82b621bcea8f0748d9e6b849d696dd563": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:23 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c49ba5081b9e6eabcfcf353b074bb6b4eef051933ba07b908bba2bd0a0db7b8b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:37 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2b2141a66179ec6d6101d85ef17b6890ffeeed45421c48914c45984593c56f1c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:19:51 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e872375a8e1e6454e114cf348108ae5ccebcf7e95dbe6b6efa55e243be7293d0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (6x, primeiro em 2026-12-22 18:18:48) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
