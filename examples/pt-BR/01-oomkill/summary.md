# Evidências: pod triagem-lab/oomkill-7df4bd888d-jptrd

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:47:56
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-jptrd`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-jptrd
  - Pod triagem-lab/oomkill-7df4bd888d-jptrd existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 4
- Último término: `app` OOMKilled, exit 137, fim 2026-12-26 17:46:39
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 5x em Pod/oomkill-7df4bd888d-jptrd, último em 2026-12-26 17:47:54
- Log de `app`: vazio
- Log da execução anterior de `app`: vazio

### Fatos principais

- 2026-12-26 17:46:39: container app: último término OOMKilled, exit 137; 4 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 17:46:39: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:46:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:47:54: Pod/oomkill-7df4bd888d-jptrd: BackOff 5x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-jptrd, container app

O container app foi morto por usar mais memória que o limite (64Mi), há 1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T20:46:39Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-jptrd --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-jptrd -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 17:45:21
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-26 17:45:21, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, fim 2026-12-26 17:46:39 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:46:39 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:46:39 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 25 | 22.7% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bvdr9 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-jptrd | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| triagem-lab/rollout-657959664b-bjgs2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bnsw4 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gtnp2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-ll45p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s8x5n | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-t24xx | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xglch | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-b88zv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-6sdhz | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-z6794 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-6gfvv | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-hxdjf | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xbbv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6zjlt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-75hqh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8kf9c | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n6dj4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pgr2t | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qmphg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qtjn6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zh7bj | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-j5fbw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-gkhrr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | pod criado |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-jptrd to triagem-worker |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jptrd |
| 2026-12-26 17:45:25 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 3.969s (3.969s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 17:46:39 | container/app | execução anterior iniciou |
| 2026-12-26 17:46:39 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-26 17:46:39 |
| 2026-12-26 17:46:39 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Created: Container created (5x, primeiro em 2026-12-26 17:45:25) |
| 2026-12-26 17:46:39 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Started: Container started (5x, primeiro em 2026-12-26 17:45:25) |
| 2026-12-26 17:46:39 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-26 17:45:26) |
| 2026-12-26 17:47:54 | Pod/oomkill-7df4bd888d-jptrd | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819) (5x, primeiro em 2026-12-26 17:45:27) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
