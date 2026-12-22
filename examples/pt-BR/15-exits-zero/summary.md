# Evidências: pod triagem-lab/exitszero-6765dbb7cb-wksrj

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:57:43
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-wksrj`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-wksrj
  - Pod triagem-lab/exitszero-6765dbb7cb-wksrj existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-wksrj, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (12 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `12`
- `evidence.json` `/events/11/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7)`
- `evidence.json` `/events/11/count`: `35`
- `raw/logs/app.previous.log` `L1`: `2026-12-22T03:55:38.607151361Z batch finished: 120 records`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-wksrj -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-wksrj`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Fatos principais

- container app em waiting: CrashLoopBackOff
- 2026-12-22 00:55:38: condição Ready=False (ContainersNotReady)
- 2026-12-22 00:55:38: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:55:38: Pod/exitszero-6765dbb7cb-wksrj: BackOff 35x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 00:18:52
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-22 00:18:52, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | Completed, exit 0, fim 2026-12-22 00:55:38 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:53 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:55:38 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:55:38 | containers with unready status: [app] |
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
| 2026-12-22 00:18:52 | Pod/exitszero-6765dbb7cb-wksrj | pod criado |
| 2026-12-22 00:18:52 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-wksrj to triagem-worker |
| 2026-12-22 00:18:52 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-wksrj |
| 2026-12-22 00:18:53 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:19:24 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.056s (31.759s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 00:35:16 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Created: Container created (9x, primeiro em 2026-12-22 00:19:24) |
| 2026-12-22 00:35:16 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Started: Container started (9x, primeiro em 2026-12-22 00:19:24) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, primeiro em 2026-12-22 00:18:51) |
| 2026-12-22 00:55:38 | container/app | execução anterior iniciou |
| 2026-12-22 00:55:38 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-22 00:55:38 |
| 2026-12-22 00:55:38 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (12x, primeiro em 2026-12-22 00:19:25) |
| 2026-12-22 00:55:38 | Pod/exitszero-6765dbb7cb-wksrj | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7) (35x, primeiro em 2026-12-22 00:19:26) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2026-12-22T03:55:38.607151361Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
