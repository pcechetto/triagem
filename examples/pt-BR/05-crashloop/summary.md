# Evidências: pod triagem-lab/crashloop-7c6cd645cc-c6jt6

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 21:17:43
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0
- Alvo recebido: `crashloop-7c6cd645cc-c6jt6`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-c6jt6
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-c6jt6" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-c6jt6 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-c6jt6, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-17T00:15:53.993661148Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-c6jt6 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-c6jt6`

## Fatos principais

- 2026-12-16 21:15:53: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 21:15:54: condição Ready=False (ContainersNotReady)
- 2026-12-16 21:15:54: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 21:17:15: Pod/crashloop-7c6cd645cc-c6jt6: BackOff 8x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c6jt6_triagem-lab(2979638d-c643-4ea7-a34d-751a0a8ddc22)
- 2026-12-16 21:12:50: Pod/crashloop-7c6cd645cc-c6jt6: FailedScheduling 1x; última mensagem: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 21:12:50
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-16 21:12:50, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-16 21:15:53 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 21:12:58 |  |
| Initialized | True |  | 2026-12-16 21:12:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 21:15:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 21:15:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 21:12:57 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:57 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-t2xnb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c6jt6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7wngw | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-t5jjz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nr9pn | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-hpl48 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 21:12:45 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 21:12:47 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 21:12:50 | Pod/crashloop-7c6cd645cc-c6jt6 | pod criado |
| 2026-12-16 21:12:50 | Pod/crashloop-7c6cd645cc-c6jt6 | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:50 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-c6jt6 |
| 2026-12-16 21:12:57 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-c6jt6 to triagem-worker |
| 2026-12-16 21:12:57 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 21:12:58 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 21:13:01 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.67s (3.67s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 21:15:53 | container/app | execução anterior iniciou |
| 2026-12-16 21:15:53 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-16 21:15:53 |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Created: Container created (6x, primeiro em 2026-12-16 21:13:01) |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Started: Container started (6x, primeiro em 2026-12-16 21:13:01) |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 21:13:01) |
| 2026-12-16 21:17:15 | Pod/crashloop-7c6cd645cc-c6jt6 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c6jt6_triagem-lab(2979638d-c643-4ea7-a34d-751a0a8ddc22) (8x, primeiro em 2026-12-16 21:13:02) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-17T00:15:53.993661398Z starting application
2026-12-17T00:15:53.993733521Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-17T00:15:53.993736062Z Authorization: Bearer [MASKED]
2026-12-17T00:15:53.993661148Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
