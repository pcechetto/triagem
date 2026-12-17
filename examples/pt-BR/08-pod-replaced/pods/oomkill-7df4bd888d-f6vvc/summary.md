# Evidências: pod triagem-lab/oomkill-7df4bd888d-f6vvc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 22:59:04
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f6vvc, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f6vvc --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f6vvc -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-16 22:59:02: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 22:59:03: container app terminado: OOMKilled, exit 137
- 2026-12-16 22:59:04: condição Ready=False (ContainersNotReady)
- 2026-12-16 22:59:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:59:04: Pod/oomkill-7df4bd888d-f6vvc: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-f6vvc_triagem-lab(ff16285b-de23-4bba-aea5-5e1c9ac2654f)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 22:58:57
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-16 22:54:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-16 22:59:03 | false | 1 | OOMKilled, exit 137, fim 2026-12-16 22:59:02 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:58:58 |  |
| Initialized | True |  | 2026-12-16 22:58:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:59:04 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:59:04 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 22:58:57 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-pdzjn | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5fnlm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f6vvc | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-htltz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-4rzb8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 22:54:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 22:54:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-mr9rh |
| 2026-12-16 22:58:57 | Pod/oomkill-7df4bd888d-f6vvc | pod criado |
| 2026-12-16 22:58:57 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-f6vvc to triagem-worker |
| 2026-12-16 22:58:57 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f6vvc |
| 2026-12-16 22:58:58 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 22:59:02 | container/app | execução anterior iniciou |
| 2026-12-16 22:59:02 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 22:59:02 |
| 2026-12-16 22:59:02 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.495s (4.495s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 22:59:03 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-16 22:59:03 |
| 2026-12-16 22:59:03 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Created: Container created (2x, primeiro em 2026-12-16 22:59:02) |
| 2026-12-16 22:59:03 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Started: Container started (2x, primeiro em 2026-12-16 22:59:02) |
| 2026-12-16 22:59:03 | Pod/oomkill-7df4bd888d-f6vvc | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-16 22:59:04 | Pod/oomkill-7df4bd888d-f6vvc | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-f6vvc_triagem-lab(ff16285b-de23-4bba-aea5-5e1c9ac2654f) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://1ebb367f434f1ea01c5cd22e402df9821a13bda7ae9e3af2df46d78136f4d8bd
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
