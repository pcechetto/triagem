# Evidências: pod triagem-lab/exitszero-6765dbb7cb-n6tsp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 19:49:24
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.7.0
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-n6tsp`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-n6tsp
  - Pod triagem-lab/exitszero-6765dbb7cb-n6tsp existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-n6tsp, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (5 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/7/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-n6tsp_triagem-lab(a4211579-61e1-4d2e-a535-04d5a9353245)`
- `evidence.json` `/events/7/count`: `7`
- `raw/logs/app.previous.log` `L1`: `2026-12-21T22:47:43.683461980Z batch finished: 120 records`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-n6tsp -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-n6tsp`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Fatos principais

- container app em waiting: CrashLoopBackOff
- 2026-12-21 19:47:43: condição Ready=False (ContainersNotReady)
- 2026-12-21 19:47:43: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:49:11: Pod/exitszero-6765dbb7cb-n6tsp: BackOff 7x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-n6tsp_triagem-lab(a4211579-61e1-4d2e-a535-04d5a9353245)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-21 19:45:04
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-21 19:45:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-21 19:47:43 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:05 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:47:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:47:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 19:45:04 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 19:39:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 19:39:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 19:39:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 19:40:08 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-gwvt2 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-9clz8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-n6tsp | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-9d4s4 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-hgw64 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-4k8xw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 19:39:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 19:40:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/exitszero-6765dbb7cb-n6tsp | pod criado |
| 2026-12-21 19:45:04 | Pod/exitszero-6765dbb7cb-n6tsp | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-n6tsp to triagem-worker |
| 2026-12-21 19:45:04 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-n6tsp |
| 2026-12-21 19:47:43 | container/app | execução anterior iniciou |
| 2026-12-21 19:47:43 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-21 19:47:43 |
| 2026-12-21 19:47:43 | Pod/exitszero-6765dbb7cb-n6tsp | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:47:43 | Pod/exitszero-6765dbb7cb-n6tsp | [Normal] Created: Container created (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:47:43 | Pod/exitszero-6765dbb7cb-n6tsp | [Normal] Started: Container started (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:49:11 | Pod/exitszero-6765dbb7cb-n6tsp | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-n6tsp_triagem-lab(a4211579-61e1-4d2e-a535-04d5a9353245) (7x, primeiro em 2026-12-21 19:45:06) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2026-12-21T22:47:43.683461980Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
