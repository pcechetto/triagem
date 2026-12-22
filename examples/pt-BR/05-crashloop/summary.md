# Evidências: pod triagem-lab/crashloop-7c6cd645cc-cqnct

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:57:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `crashloop-7c6cd645cc-cqnct`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-cqnct
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-cqnct" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-cqnct existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-cqnct, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `12`
- `raw/logs/app.previous.log` `L4`: `2026-12-22T03:56:11.580693572Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-cqnct -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-cqnct`

## Fatos principais

- 2026-12-22 00:56:11: container app: último término Error, exit 1; 12 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-22 00:56:11: condição Ready=False (ContainersNotReady)
- 2026-12-22 00:56:11: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:54:21: Pod/crashloop-7c6cd645cc-cqnct: BackOff 33x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-cqnct_triagem-lab(725bc57c-c4ac-47ef-9cde-86ce15cd3151)
- 2026-12-22 00:19:16: Pod/crashloop-7c6cd645cc-cqnct: Failed 3x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 00:18:52
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-22 00:18:52, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | Error, exit 1, fim 2026-12-22 00:56:11 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:56:11 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:56:11 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:54:31 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:54:31 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:54:31 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:54:31 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-77lsj | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-cqnct | Running | 0/1 | 12 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-wksrj | Running | 0/1 | 12 | Completed | 16 Mi |
| kube-system/kindnet-2hhn6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-7djhz | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7bcb4c4c96-7h2hg | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-sq459 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | pod criado |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-cqnct to triagem-worker |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:18:52 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-cqnct |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Failed to pull image "busybox:1.36": failed to pull and unpack image "docker.io/library/busybox:1.36": failed to resolve reference "docker.io/library/busybox:1.36": failed to authorize: failed to fetch anonymous token: Get "https://auth.docker.io/token?scope=%5BREDACTED%5D&service=%5BREDACTED%5D": net/http: TLS handshake timeout |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Error: ErrImagePull |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] BackOff: Back-off pulling image "busybox:1.36" |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Error: ImagePullBackOff |
| 2026-12-22 00:30:29 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Started: Container started (8x, primeiro em 2026-12-22 00:19:30) |
| 2026-12-22 00:35:41 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Created: Container created (9x, primeiro em 2026-12-22 00:19:30) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-cqnct_triagem-lab(725bc57c-c4ac-47ef-9cde-86ce15cd3151) (33x, primeiro em 2026-12-22 00:19:31) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, primeiro em 2026-12-22 00:18:51) |
| 2026-12-22 00:56:11 | container/app | execução anterior iniciou |
| 2026-12-22 00:56:11 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-22 00:56:11 |
| 2026-12-22 00:56:11 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (13x, primeiro em 2026-12-22 00:19:30) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-22T03:56:11.580662739Z starting application
2026-12-22T03:56:11.580672322Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-22T03:56:11.580673864Z Authorization: Bearer [MASKED]
2026-12-22T03:56:11.580693572Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
