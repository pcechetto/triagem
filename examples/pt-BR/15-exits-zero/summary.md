# Evidências: pod triagem-lab/exitszero-6765dbb7cb-84mll

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:27
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-84mll`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-84mll
  - Pod triagem-lab/exitszero-6765dbb7cb-84mll existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Completed, exit 0, fim 2026-12-24 19:56:35
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/exitszero-6765dbb7cb-84mll, último em 2026-12-24 19:57:56
- Log de `app`: 1 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `app`: 1 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- container app em waiting: CrashLoopBackOff
- 2026-12-24 19:56:35: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:56:35: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:57:56: Pod/exitszero-6765dbb7cb-84mll: BackOff 6x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-84mll_triagem-lab(5272e001-ecfc-46e7-b064-c4fd42c4ca15)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-84mll, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (5 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/9/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-84mll_triagem-lab(5272e001-ecfc-46e7-b064-c4fd42c4ca15)`
- `evidence.json` `/events/9/count`: `6`
- `raw/logs/app.previous.log` `L1`: `2026-12-24T22:56:35.122000312Z batch finished: 120 records`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-84mll -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-84mll`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-24 19:56:35 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:09 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:35 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:35 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 98 Mi | 1.7% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-qnjc4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-84mll | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-9l2r5 | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-jt9kp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/migration-t5jd2 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-bqmfm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-pt784 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:43 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/exitszero-6765dbb7cb-84mll | pod criado |
| 2026-12-24 19:53:08 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-84mll to triagem-worker |
| 2026-12-24 19:53:08 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-84mll |
| 2026-12-24 19:53:09 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:47 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.014s (38.09s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:56:35 | container/app | execução anterior iniciou |
| 2026-12-24 19:56:35 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-24 19:56:35 |
| 2026-12-24 19:56:35 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:47) |
| 2026-12-24 19:56:35 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:47) |
| 2026-12-24 19:56:35 | Pod/exitszero-6765dbb7cb-84mll | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:48) |
| 2026-12-24 19:57:56 | Pod/exitszero-6765dbb7cb-84mll | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-84mll_triagem-lab(5272e001-ecfc-46e7-b064-c4fd42c4ca15) (6x, primeiro em 2026-12-24 19:53:49) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2026-12-24T22:56:35.122000312Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
