# Evidências: pod triagem-lab/oomkill-7df4bd888d-gqgkl

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:26
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` terminated: OOMKilled, exit 137, fim 2026-12-24 19:58:25)
- Restarts: 1
- Último término: `app` OOMKilled, exit 137, fim 2026-12-24 19:58:24
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 1x em Pod/oomkill-7df4bd888d-gqgkl, último em 2026-12-24 19:58:26
- Log de `app`: vazio
- Log da execução anterior de `app`: não foi possível ler

### Fatos principais

- 2026-12-24 19:58:24: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 19:58:25: container app terminado: OOMKilled, exit 137
- 2026-12-24 19:58:26: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:58:26: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:26: Pod/oomkill-7df4bd888d-gqgkl: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-gqgkl_triagem-lab(e1cbacab-5150-4bd2-8ee1-6248e2d0a695)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-gqgkl, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T22:58:24Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-gqgkl --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-gqgkl -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 19:58:19
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-24 19:58:25 | false | 1 | OOMKilled, exit 137, fim 2026-12-24 19:58:24 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:58:20 |  |
| Initialized | True |  | 2026-12-24 19:58:19 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:58:26 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:58:26 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:58:19 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6gpbp |
| 2026-12-24 19:58:19 | Pod/oomkill-7df4bd888d-gqgkl | pod criado |
| 2026-12-24 19:58:19 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-gqgkl to triagem-worker2 |
| 2026-12-24 19:58:19 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gqgkl |
| 2026-12-24 19:58:20 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 19:58:24 | container/app | execução anterior iniciou |
| 2026-12-24 19:58:24 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-24 19:58:24 |
| 2026-12-24 19:58:24 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.281s (4.281s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 19:58:25 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-24 19:58:25 |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Created: Container created (2x, primeiro em 2026-12-24 19:58:24) |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Started: Container started (2x, primeiro em 2026-12-24 19:58:24) |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-24 19:58:26 | Pod/oomkill-7df4bd888d-gqgkl | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-gqgkl_triagem-lab(e1cbacab-5150-4bd2-8ee1-6248e2d0a695) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- log anterior do container app indisponível: unable to retrieve container logs for containerd://e2ca5a8141b0a40d5875357c80d9b81d3c3c737bc54086f8268cc7dd6fd03739

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
