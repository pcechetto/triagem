# Evidências: pod triagem-lab/oomkill-7df4bd888d-jtjn7

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 22:05:56
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-jtjn7, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T01:05:53Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-jtjn7 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-jtjn7 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-23 22:05:53: container app: último término OOMKilled, exit 137; 1 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-23 22:05:54: condição Ready=False (ContainersNotReady)
- 2026-12-23 22:05:54: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:05:55: Pod/oomkill-7df4bd888d-jtjn7: BackOff 2x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-jtjn7_triagem-lab(f35d1e9a-4aff-4697-b2e6-9477f554bbd6)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-23 22:05:48
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-23 22:01:24, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | OOMKilled, exit 137, fim 2026-12-23 22:05:53 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:05:48 |  |
| Initialized | True |  | 2026-12-23 22:05:48 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:05:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:05:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 22:05:48 |  |

## Nó do pod: triagem-worker2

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
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-7kmk6 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g28xp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-xq5f2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-jtjn7 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-bxnmv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-x6f2m | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 22:01:10 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 22:01:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-kpbgn |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | pod criado |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-jtjn7 to triagem-worker2 |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-23 22:05:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jtjn7 |
| 2026-12-23 22:05:52 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.548s (4.548s including waiting). Image size: 18585591 bytes. |
| 2026-12-23 22:05:53 | container/app | execução anterior iniciou |
| 2026-12-23 22:05:53 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-23 22:05:53 |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Created: Container created (2x, primeiro em 2026-12-23 22:05:52) |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Started: Container started (2x, primeiro em 2026-12-23 22:05:52) |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-23 22:05:55 | Pod/oomkill-7df4bd888d-jtjn7 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-jtjn7_triagem-lab(f35d1e9a-4aff-4697-b2e6-9477f554bbd6) (2x, primeiro em 2026-12-23 22:05:54) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
