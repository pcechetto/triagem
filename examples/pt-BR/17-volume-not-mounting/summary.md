# Evidências: pod triagem-lab/volume-585856555d-fj4fm

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:20:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `triagem-lab/volume-585856555d-fj4fm`, resolvido como Pod triagem-lab/volume-585856555d-fj4fm
  - Pod triagem-lab/volume-585856555d-fj4fm existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedMount 10x em Pod/volume-585856555d-fj4fm, último em 2026-12-24 18:20:20
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-24 18:16:10: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 18:16:10: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:16:10: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:20: Pod/volume-585856555d-fj4fm: FailedMount 10x; última mensagem: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv … that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### VolumeNotMounting: Pod/volume-585856555d-fj4fm

O pod não inicia e aguarda o volume reports há 4 min: o caminho /srv/reports-that-do-not-exist não existe no nó triagem-worker (10 tentativas falharam).

Evidências:

- `evidence.json` `/events/4/message`: `MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does …`
- `evidence.json` `/events/4/count`: `10`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2026-12-24T21:16:10Z`
- `evidence.json` `/collectedAt`: `2026-12-24T21:20:36Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`

Próximos passos (os comandos só leem):

- no nó, confira o caminho: ele pode estar errado no spec, existir só em outros nós ou ficar num disco que não está montado
- veja os volumes e os eventos do pod: `kubectl -n triagem-lab describe pod volume-585856555d-fj4fm`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 18:16:10
- Owner: Deployment/volume (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/volume-585856555d (revisão 1, criado em 2026-12-24 18:16:10, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 18:16:10 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 18:16:10 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:10 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:10 | Pod/volume-585856555d-fj4fm | pod criado |
| 2026-12-24 18:16:10 | Pod/volume-585856555d-fj4fm | [Normal] Scheduled: Successfully assigned triagem-lab/volume-585856555d-fj4fm to triagem-worker |
| 2026-12-24 18:16:10 | ReplicaSet/volume-585856555d | [Normal] SuccessfulCreate: Created pod: volume-585856555d-fj4fm |
| 2026-12-24 18:20:20 | Pod/volume-585856555d-fj4fm | [Warning] FailedMount: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist (10x, primeiro em 2026-12-24 18:16:10) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
