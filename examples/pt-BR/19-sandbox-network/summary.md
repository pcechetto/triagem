# Evidências: pod triagem-lab/sandbox-865b6874bf-4xpcm

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 09:38:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.1
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-4xpcm`, resolvido como Pod triagem-lab/sandbox-865b6874bf-4xpcm
  - Pod triagem-lab/sandbox-865b6874bf-4xpcm existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 23x em Pod/sandbox-865b6874bf-4xpcm, último em 2026-12-25 09:38:26
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-25 09:33:51: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-25 09:33:51: condição Ready=False (ContainersNotReady)
- 2026-12-25 09:33:51: condição ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:38:26: Pod/sandbox-865b6874bf-4xpcm: FailedCreatePodSandBox 23x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … fbff9fe353233b2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-4xpcm

O pod não inicia: há 4 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b184638c9be454c562add26d64b3ab822cfcb632a50b2b8fbff9fe353233b2": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-25T12:33:51Z`
- `evidence.json` `/collectedAt`: `2026-12-25T12:38:36Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-4xpcm -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-4xpcm`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-25 09:33:51
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-25 09:33:51, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-25 09:33:51 | no pod sandbox exists |
| Initialized | True |  | 2026-12-25 09:33:51 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:33:51 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:33:51 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 09:33:51 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:45 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-fkv8x | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-rvvnn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-q2cqx | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-4g8l2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-c965h | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-dx7k6 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-4xpcm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-dwwwr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 09:33:35 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 09:33:45 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | pod criado |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-4xpcm to triagem-worker |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5b91743a28e50a711e0705f1ec89771bb9197185d25403b3d1ae293e578e42d5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:33:51 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-4xpcm |
| 2026-12-25 09:34:03 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f492ebe424f037e461b606e865657d243189a9783265efeb2b9106c23f63132a": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:15 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e45b8a4ab50e7e4a408c4b13570f72b8bbfe49d9b483416ac247857ae1e1b513": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:26 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5bda7e92e132b5b44970404c0ff8416c5e1e85b5a94e494253e38a69ab5a02e6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:38 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "fb1d63bc1d2a558f4401642622ece0094dee266cb12400d3c149c74ac29fd44f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:51 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "62a01f06089b6c7c13cb629f3e1d0064dcd80a480dfc150bfc95665ff4ef1ba4": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:04 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f725f15b5eb13ab8acc3f140a2fb6b51d377b080728d143636ec23934978a624": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:17 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "23b5602d1a5d01c18de25d7181622b5125c3de1eabb35461a8bd617603e37273": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:32 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f214e086c5483ad4b03e1a241d2ca853506a38de92907fd8c901c841eb2e92d9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:38:26 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b184638c9be454c562add26d64b3ab822cfcb632a50b2b8fbff9fe353233b2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (14x, primeiro em 2026-12-25 09:35:44) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
