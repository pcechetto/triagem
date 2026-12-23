# Evidências: pod triagem-lab/oomkill-7df4bd888d-grlkk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 23:09:05
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-grlkk, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-23T02:09:03Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-grlkk --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-grlkk -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-22 23:09:03: container app: último término OOMKilled, exit 137; 1 restart(s)

## Pod

- Fase: Running
- Containers prontos: 1/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 23:08:58
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 1/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-22 23:04:36, réplicas prontas 1/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running desde 2026-12-22 23:09:04 | true | 1 | OOMKilled, exit 137, fim 2026-12-22 23:09:03 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:08:58 |  |
| Initialized | True |  | 2026-12-22 23:08:58 |  |
| Ready | True |  | 2026-12-22 23:09:04 |  |
| ContainersReady | True |  | 2026-12-22 23:09:04 |  |
| PodScheduled | True |  | 2026-12-22 23:08:58 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:31 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-kl7c4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-nzg2q | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-rk69n | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-grlkk | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-gv9vj | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-p6d9s | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 23:04:19 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-22 23:04:21 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 23:04:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gwbqz |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | pod criado |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-grlkk to triagem-worker |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 23:08:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-grlkk |
| 2026-12-22 23:09:03 | container/app | execução anterior iniciou |
| 2026-12-22 23:09:03 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-22 23:09:03 |
| 2026-12-22 23:09:03 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.793s (4.793s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 23:09:04 | container/app | execução atual iniciou |
| 2026-12-22 23:09:04 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Created: Container created (2x, primeiro em 2026-12-22 23:09:03) |
| 2026-12-22 23:09:04 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Started: Container started (2x, primeiro em 2026-12-22 23:09:03) |
| 2026-12-22 23:09:04 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
