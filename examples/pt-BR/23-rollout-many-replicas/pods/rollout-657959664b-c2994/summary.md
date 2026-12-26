# Evidências: pod triagem-lab/rollout-657959664b-c2994

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Error, exit 1, fim 2026-12-26 16:06:43
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 5x em Pod/rollout-657959664b-c2994, último em 2026-12-26 16:06:43; BackOff 11x em Pod/rollout-657959664b-c2994, último em 2026-12-26 16:06:45
- Log de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 16:06:43: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 16:03:55: condição Ready=False (ContainersNotReady)
- 2026-12-26 16:03:55: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:06:45: Pod/rollout-657959664b-c2994: BackOff 11x; última mensagem: Back-off restarting failed container app in pod rollout-657959664b-c2994_triagem-lab(e1aa66af-e83e-48d1-bac6-f897e0a9d629)
- 2026-12-26 16:06:43: Pod/rollout-657959664b-c2994: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/rollout-657959664b-c2994, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L2`: `2026-12-26T19:06:43.532317039Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-c2994 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-c2994`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 16:03:55
- Owner: Deployment/rollout (revisão 2, réplicas prontas 21/28, atualizadas 14) → ReplicaSet/rollout-657959664b (revisão 2, criado em 2026-12-26 16:03:55, réplicas prontas 0/14) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-26 16:06:43 | cpu=5m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:55 |  |
| Initialized | True |  | 2026-12-26 16:03:55 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 16:03:55 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:55 | Pod/rollout-657959664b-c2994 | pod criado |
| 2026-12-26 16:03:55 | Pod/rollout-657959664b-c2994 | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-c2994 to triagem-worker |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jdldt |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-hl76r |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-c2994 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-95kns |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-f7xrb |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-s86r5 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-kgr4p |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjr4f |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-psd27 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-d8bpn (5x, primeiro em 2026-12-26 16:03:55) |
| 2026-12-26 16:03:56 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to create exec "78423eaf49ec741bbf9258cc8dcbe915ee0204ffe50e6049de07fb87a633c7af": cannot exec in a stopped state |
| 2026-12-26 16:05:21 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (3x, primeiro em 2026-12-26 16:04:08) |
| 2026-12-26 16:06:43 | container/app | execução anterior iniciou |
| 2026-12-26 16:06:43 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-26 16:06:43 |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-26 16:03:55) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Created: Container created (6x, primeiro em 2026-12-26 16:03:56) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Started: Container started (6x, primeiro em 2026-12-26 16:03:56) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found |
| 2026-12-26 16:06:45 | Pod/rollout-657959664b-c2994 | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-c2994_triagem-lab(e1aa66af-e83e-48d1-bac6-f897e0a9d629) (11x, primeiro em 2026-12-26 16:03:57) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (118 bytes).

### app, execução anterior (previous)

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (118 bytes).

````
2026-12-26T19:06:43.532307789Z starting release 2
2026-12-26T19:06:43.532317039Z error: CACHE_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
