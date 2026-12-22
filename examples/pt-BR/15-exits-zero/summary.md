# Evidências: pod triagem-lab/exitszero-6765dbb7cb-7xqvc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:22:44
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-7xqvc`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-7xqvc
  - Pod triagem-lab/exitszero-6765dbb7cb-7xqvc existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-7xqvc, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (5 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da última execução é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110)`
- `evidence.json` `/events/10/count`: `7`
- `raw/logs/app.log` `L1`: `2026-12-22T01:21:33.808509307Z batch finished: 120 records`

Próximos passos (os comandos só leem):

- leia o log inteiro da última execução: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-7xqvc -c app`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-7xqvc`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Fatos principais

- 2026-12-21 22:21:34: condição Ready=False (ContainersNotReady)
- 2026-12-21 22:21:34: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:21:34: Pod/exitszero-6765dbb7cb-7xqvc: BackOff 7x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-21 22:18:28
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-21 22:18:28, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: Completed, exit 0, fim 2026-12-21 22:21:33 | false | 5 | Completed, exit 0, fim 2026-12-21 22:20:12 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:21:34 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:21:34 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-l4bsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-49c5c | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7xqvc | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-k2k9z | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7jpqp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-glc67 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/exitszero-6765dbb7cb-7xqvc | pod criado |
| 2026-12-21 22:18:28 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-7xqvc to triagem-worker |
| 2026-12-21 22:18:28 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-7xqvc |
| 2026-12-21 22:18:29 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:39 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.046s (10.194s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:20:12 | container/app | execução anterior iniciou |
| 2026-12-21 22:20:12 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-21 22:20:12 |
| 2026-12-21 22:21:33 | container/app | terminou: Completed, exit 0, fim 2026-12-21 22:21:33 |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Created: Container created (6x, primeiro em 2026-12-21 22:18:39) |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Started: Container started (6x, primeiro em 2026-12-21 22:18:39) |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-21 22:18:39) |
| 2026-12-21 22:21:34 | Pod/exitszero-6765dbb7cb-7xqvc | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110) (7x, primeiro em 2026-12-21 22:18:40) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.log` (59 bytes).

````
2026-12-22T01:21:33.808509307Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- log anterior do container app indisponível: unable to retrieve container logs for containerd://857004789ad4c1ac88230eb68d04fad0e713a65fac5a0775aa00af7974a268e8

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
