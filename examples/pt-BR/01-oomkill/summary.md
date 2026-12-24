# Evidências: pod triagem-lab/oomkill-7df4bd888d-kpbgn

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 22:04:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.1
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-kpbgn`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-kpbgn
  - Pod triagem-lab/oomkill-7df4bd888d-kpbgn existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-kpbgn, container app

O container app foi morto por usar mais memória que o limite (64Mi), há 1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T01:03:06Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-kpbgn --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-kpbgn -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-23 22:03:06: container app: último término OOMKilled, exit 137; 4 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-23 22:03:06: condição Ready=False (ContainersNotReady)
- 2026-12-23 22:03:06: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:04:08: Pod/oomkill-7df4bd888d-kpbgn: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-kpbgn_triagem-lab(2d48f8e9-b813-4cfe-b156-71c6bbb27471)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-23 22:01:24
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-23 22:01:24, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, fim 2026-12-23 22:03:06 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:01:25 |  |
| Initialized | True |  | 2026-12-23 22:01:24 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:03:06 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:03:06 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 22:01:24 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 22:01:08 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 22:01:08 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 22:01:08 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 22:01:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 170 Mi | 2.9% | 384 Mi | 6.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jl4c2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-kpbgn | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-8ngs8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-m7n5n | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-tqksz | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-d2v8b | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-d8gld | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-j5gkv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 22:01:08 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-23 22:01:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 22:01:24 | Pod/oomkill-7df4bd888d-kpbgn | pod criado |
| 2026-12-23 22:01:24 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-kpbgn to triagem-worker |
| 2026-12-23 22:01:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-kpbgn |
| 2026-12-23 22:01:25 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-23 22:01:30 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.372s (5.372s including waiting). Image size: 18585591 bytes. |
| 2026-12-23 22:03:06 | container/app | execução anterior iniciou |
| 2026-12-23 22:03:06 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-23 22:03:06 |
| 2026-12-23 22:03:06 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Created: Container created (5x, primeiro em 2026-12-23 22:01:30) |
| 2026-12-23 22:03:06 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Started: Container started (5x, primeiro em 2026-12-23 22:01:30) |
| 2026-12-23 22:03:06 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-23 22:01:31) |
| 2026-12-23 22:04:08 | Pod/oomkill-7df4bd888d-kpbgn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-kpbgn_triagem-lab(2d48f8e9-b813-4cfe-b156-71c6bbb27471) (6x, primeiro em 2026-12-23 22:01:32) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
