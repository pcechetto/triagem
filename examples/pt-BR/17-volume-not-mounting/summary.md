# Evidências: pod triagem-lab/volume-585856555d-mkd9d

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:54
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `triagem-lab/volume-585856555d-mkd9d`, resolvido como Pod triagem-lab/volume-585856555d-mkd9d
  - Pod triagem-lab/volume-585856555d-mkd9d existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### VolumeNotMounting: Pod/volume-585856555d-mkd9d

O pod não inicia e espera pelo o volume reports há 26 min: o caminho /srv/reports-that-do-not-exist não existe no nó triagem-worker2 (19 tentativas falharam).

Evidências:

- `evidence.json` `/events/7/message`: `MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does …`
- `evidence.json` `/events/7/count`: `19`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2026-12-22T16:29:40Z`
- `evidence.json` `/collectedAt`: `2026-12-22T16:55:54Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`

Próximos passos (os comandos só leem):

- no nó, confira o caminho: ele pode estar errado no spec, existir só em outros nós ou ficar num disco que não está montado
- veja os volumes e os eventos do pod: `kubectl -n triagem-lab describe pod volume-585856555d-mkd9d`

## Fatos principais

- 2026-12-22 13:29:40: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 13:29:40: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:29:40: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:14: Pod/volume-585856555d-mkd9d: FailedMount 19x; última mensagem: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv … that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 13:29:40
- Owner: Deployment/volume (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/volume-585856555d (revisão 1, criado em 2026-12-22 13:29:40, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 13:29:40 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-thg4p | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:40 | Pod/volume-585856555d-mkd9d | pod criado |
| 2026-12-22 13:29:40 | Pod/volume-585856555d-mkd9d | [Normal] Scheduled: Successfully assigned triagem-lab/volume-585856555d-mkd9d to triagem-worker2 |
| 2026-12-22 13:29:40 | ReplicaSet/volume-585856555d | [Normal] SuccessfulCreate: Created pod: volume-585856555d-mkd9d |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, primeiro em 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, primeiro em 2026-12-22 13:29:37) |
| 2026-12-22 13:54:14 | Pod/volume-585856555d-mkd9d | [Warning] FailedMount: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist (19x, primeiro em 2026-12-22 13:29:41) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
