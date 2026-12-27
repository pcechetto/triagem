# Evidências: pod triagem-lab/rollout-657959664b-7h82b

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:15
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `app` Error, exit 1, fim 2026-12-26 23:29:24
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 7x em Pod/rollout-657959664b-7h82b, último em 2026-12-26 23:29:24; BackOff 15x em Pod/rollout-657959664b-7h82b, último em 2026-12-26 23:32:11
- Log de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 23:29:24: container app: último término Error, exit 1; 6 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 23:23:47: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:23:47: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:32:11: Pod/rollout-657959664b-7h82b: BackOff 15x; última mensagem: Back-off restarting failed container app in pod rollout-657959664b-7h82b_triagem-lab(65448469-2757-445d-872c-c4b65853a8a2)
- 2026-12-26 23:29:24: Pod/rollout-657959664b-7h82b: Unhealthy 7x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/rollout-657959664b-7h82b, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L1`: `2026-12-27T02:29:24.173905797Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-7h82b -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-7h82b`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 23:23:47
- Owner: Deployment/rollout (revisão 2, réplicas prontas 21/28, atualizadas 14) → ReplicaSet/rollout-657959664b (revisão 2, criado em 2026-12-26 23:23:47, réplicas prontas 0/14) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, fim 2026-12-26 23:29:24 | cpu=5m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:47 |  |
| Initialized | True |  | 2026-12-26 23:23:47 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:47 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:29:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:29:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:29:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:29:16 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 305m | 7.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-2v26k | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-b2b9x | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bdvxx | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-cqpwr | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-mh65h | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tzdkv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-rstbb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-ght5p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-vdc7r | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-nfltc | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-5kqvt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-5vvv8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6fq77 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6g6pc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-blgq7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dtmdc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftld6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n8twb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-v65qp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zbrlw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-4kdf5 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-7h82b | pod criado |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-7h82b | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-7h82b to triagem-worker2 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7h82b |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-sg9zv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7k2gg |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-mh65h |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-cqpwr |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-fbh2k |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-tzdkv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-h7k56 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-2k9m8 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-67hh9 (5x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:25:13 | Pod/rollout-657959664b-7h82b | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (5x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:28:55 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:29:16 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (2x, primeiro em 2026-12-26 23:23:18) |
| 2026-12-26 23:29:24 | container/app | execução anterior iniciou |
| 2026-12-26 23:29:24 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-26 23:29:24 |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Created: Container created (7x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Started: Container started (7x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found (2x, primeiro em 2026-12-26 23:29:24) |
| 2026-12-26 23:32:11 | Pod/rollout-657959664b-7h82b | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-7h82b_triagem-lab(65448469-2757-445d-872c-c4b65853a8a2) (15x, primeiro em 2026-12-26 23:23:49) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (118 bytes).

### app, execução anterior (previous)

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (118 bytes).

````
2026-12-27T02:29:24.173905797Z error: CACHE_URL variable is missing
2026-12-27T02:29:24.173913005Z starting release 2
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
