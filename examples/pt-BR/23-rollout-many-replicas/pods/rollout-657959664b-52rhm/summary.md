# Evidências: pod triagem-lab/rollout-657959664b-52rhm

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:49:55
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Error, exit 1, fim 2026-12-26 17:48:42
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 5x em Pod/rollout-657959664b-52rhm, último em 2026-12-26 17:48:42; BackOff 12x em Pod/rollout-657959664b-52rhm, último em 2026-12-26 17:49:49
- Log de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 17:48:42: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 17:45:45: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:45:45: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:49:49: Pod/rollout-657959664b-52rhm: BackOff 12x; última mensagem: Back-off restarting failed container app in pod rollout-657959664b-52rhm_triagem-lab(5abef01b-3b33-4b19-a2d2-f86ff6976f23)
- 2026-12-26 17:48:42: Pod/rollout-657959664b-52rhm: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/rollout-657959664b-52rhm, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L2`: `2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-52rhm -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-52rhm`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 17:45:45
- Owner: Deployment/rollout (revisão 2, réplicas prontas 21/28, atualizadas 14) → ReplicaSet/rollout-657959664b (revisão 2, criado em 2026-12-26 17:45:45, réplicas prontas 0/14) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-26 17:48:42 | cpu=5m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:46 |  |
| Initialized | True |  | 2026-12-26 17:45:45 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:45 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:45 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:45:45 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:45 | Pod/rollout-657959664b-52rhm | pod criado |
| 2026-12-26 17:45:45 | Pod/rollout-657959664b-52rhm | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-52rhm to triagem-worker2 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jf4vb |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-ll45p |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-dmpcg |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-52rhm |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-xglch |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bnsw4 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-77mvc |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjgs2 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-t24xx |
| 2026-12-26 17:45:46 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-s8x5n (5x, primeiro em 2026-12-26 17:45:45) |
| 2026-12-26 17:45:47 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to create exec "03e228c80c12ac916ee480dc16798da36ed6de90b531099d90d8a7ad98194190": task f3ca33a72dde69cfa868bddc006ccd88bdd4ae86336b1eaf6945e077b3cb53cc not found |
| 2026-12-26 17:45:48 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 4de23dd2844402fcca300781c67d7acd1d96b57f77fd4aeec7f8622d9c29bcd1 not found |
| 2026-12-26 17:46:22 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 0df56173e64b40918dbb108cda0ad3b4d38dca31488a617af28d6d2c04ac30a3 not found |
| 2026-12-26 17:48:42 | container/app | execução anterior iniciou |
| 2026-12-26 17:48:42 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-26 17:48:42 |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Created: Container created (6x, primeiro em 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Started: Container started (6x, primeiro em 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (2x, primeiro em 2026-12-26 17:47:21) |
| 2026-12-26 17:49:49 | Pod/rollout-657959664b-52rhm | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-52rhm_triagem-lab(5abef01b-3b33-4b19-a2d2-f86ff6976f23) (12x, primeiro em 2026-12-26 17:45:48) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (118 bytes).

### app, execução anterior (previous)

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (118 bytes).

````
2026-12-26T20:48:42.462944689Z starting release 2
2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
