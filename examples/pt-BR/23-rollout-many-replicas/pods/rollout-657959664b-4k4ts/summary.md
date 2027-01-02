# Evidências: pod triagem-lab/rollout-657959664b-4k4ts

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Error, exit 1, fim 2027-01-01 22:41:54
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 5x em Pod/rollout-657959664b-4k4ts, último em 2027-01-01 22:41:54; BackOff 13x em Pod/rollout-657959664b-4k4ts, último em 2027-01-01 22:43:01
- Log de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2027-01-01 22:41:54: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2027-01-01 22:39:02: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:39:02: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:43:01: Pod/rollout-657959664b-4k4ts: BackOff 13x; última mensagem: Back-off restarting failed container app in pod rollout-657959664b-4k4ts_triagem-lab(35a3da5b-025d-49e4-a981-8f019d9246e1)
- 2027-01-01 22:41:54: Pod/rollout-657959664b-4k4ts: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/rollout-657959664b-4k4ts, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L2`: `2027-01-02T01:41:54.860864765Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-4k4ts -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-4k4ts`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2027-01-01 22:39:02
- Owner: Deployment/rollout (revisão 2, réplicas prontas 21/28, atualizadas 14) → ReplicaSet/rollout-657959664b (revisão 2, criado em 2027-01-01 22:39:02, réplicas prontas 0/14) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2027-01-01 22:41:54 | cpu=5m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:39:03 |  |
| Initialized | True |  | 2027-01-01 22:39:02 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:39:02 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:39:02 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:39:02 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 260m | 6.5% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:39:02 | Pod/rollout-657959664b-4k4ts | pod criado |
| 2027-01-01 22:39:02 | Pod/rollout-657959664b-4k4ts | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-4k4ts to triagem-worker |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-4k4ts |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-zttfq |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-w7pgf |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7xsn7 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7bn9d |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-x7np4 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-j66jn |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-gvbxp |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-twmr8 |
| 2027-01-01 22:39:03 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-7wnw6 (5x, primeiro em 2027-01-01 22:39:02) |
| 2027-01-01 22:40:33 | Pod/rollout-657959664b-4k4ts | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 14004e5e19da276466b8e124e5c29f60076d36ee24b60bee3de6654aa8b8785d not found |
| 2027-01-01 22:41:54 | container/app | execução anterior iniciou |
| 2027-01-01 22:41:54 | container/app | execução anterior terminou: Error, exit 1, fim 2027-01-01 22:41:54 |
| 2027-01-01 22:41:54 | Pod/rollout-657959664b-4k4ts | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2027-01-01 22:39:03) |
| 2027-01-01 22:41:54 | Pod/rollout-657959664b-4k4ts | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:39:03) |
| 2027-01-01 22:41:54 | Pod/rollout-657959664b-4k4ts | [Normal] Started: Container started (6x, primeiro em 2027-01-01 22:39:04) |
| 2027-01-01 22:41:54 | Pod/rollout-657959664b-4k4ts | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (4x, primeiro em 2027-01-01 22:39:04) |
| 2027-01-01 22:43:01 | Pod/rollout-657959664b-4k4ts | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-4k4ts_triagem-lab(35a3da5b-025d-49e4-a981-8f019d9246e1) (13x, primeiro em 2027-01-01 22:39:06) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (118 bytes).

### app, execução anterior (previous)

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (118 bytes).

````
2027-01-02T01:41:54.860853315Z starting release 2
2027-01-02T01:41:54.860864765Z error: CACHE_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
