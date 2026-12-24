# Evidências: pod triagem-lab/oomkill-7df4bd888d-gf2tf

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:19:05
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-gf2tf`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-gf2tf
  - Pod triagem-lab/oomkill-7df4bd888d-gf2tf existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` terminated: OOMKilled, exit 137, fim 2026-12-24 18:19:04)
- Restarts: 5
- Último término: `app` OOMKilled, exit 137, fim 2026-12-24 18:17:42
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/oomkill-7df4bd888d-gf2tf, último em 2026-12-24 18:19:04
- Log de `app`: vazio
- Log da execução anterior de `app`: não foi possível ler

### Fatos principais

- 2026-12-24 18:17:42: container app: último término OOMKilled, exit 137; 5 restart(s)
- 2026-12-24 18:19:04: container app terminado: OOMKilled, exit 137
- 2026-12-24 18:19:04: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:19:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:19:04: Pod/oomkill-7df4bd888d-gf2tf: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-gf2tf_triagem-lab(97d08d62-cfee-421f-814f-ad483872aec1)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-gf2tf, container app

O container app foi morto por usar mais memória que o limite (64Mi), há 1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T21:17:42Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-gf2tf --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-gf2tf -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 18:16:09
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-24 18:16:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-24 18:19:04 | false | 5 | OOMKilled, exit 137, fim 2026-12-24 18:17:42 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:09 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:19:04 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:19:04 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Nó do pod: triagem-worker2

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
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-gf2tf | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-svcnr | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-jqfht | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-gvgcn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-96sl7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-l9b5q | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/oomkill-7df4bd888d-gf2tf | pod criado |
| 2026-12-24 18:16:09 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-gf2tf to triagem-worker2 |
| 2026-12-24 18:16:09 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 18:16:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gf2tf |
| 2026-12-24 18:16:14 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.888s (4.888s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 18:17:42 | container/app | execução anterior iniciou |
| 2026-12-24 18:17:42 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-24 18:17:42 |
| 2026-12-24 18:19:04 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-24 18:19:04 |
| 2026-12-24 18:19:04 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Created: Container created (6x, primeiro em 2026-12-24 18:16:14) |
| 2026-12-24 18:19:04 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Started: Container started (6x, primeiro em 2026-12-24 18:16:14) |
| 2026-12-24 18:19:04 | Pod/oomkill-7df4bd888d-gf2tf | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 18:16:15) |
| 2026-12-24 18:19:04 | Pod/oomkill-7df4bd888d-gf2tf | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-gf2tf_triagem-lab(97d08d62-cfee-421f-814f-ad483872aec1) (6x, primeiro em 2026-12-24 18:16:16) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- log anterior do container app indisponível: unable to retrieve container logs for containerd://f3c82cfe932b542b54ea424f5793b104c805affa84244a9ac2b5e7e788de1e25

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
