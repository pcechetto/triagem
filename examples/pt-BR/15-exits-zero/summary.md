# Evidências: pod triagem-lab/exitszero-6765dbb7cb-2lhqg

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:54
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-2lhqg`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-2lhqg
  - Pod triagem-lab/exitszero-6765dbb7cb-2lhqg existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-2lhqg, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (9 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `9`
- `evidence.json` `/events/12/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af)`
- `evidence.json` `/events/12/count`: `25`
- `raw/logs/app.previous.log` `L1`: `2026-12-22T16:51:30.400741482Z batch finished: 120 records`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-2lhqg -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-2lhqg`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Fatos principais

- container app em waiting: CrashLoopBackOff
- 2026-12-22 13:51:30: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:51:30: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:15: Pod/exitszero-6765dbb7cb-2lhqg: BackOff 25x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 13:29:40
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-22 13:29:40, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | Completed, exit 0, fim 2026-12-22 13:51:30 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:51:30 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:51:30 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-thg4p | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | pod criado |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-2lhqg to triagem-worker2 |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:40 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-2lhqg |
| 2026-12-22 13:29:50 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 4.202s (9.88s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, primeiro em 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, primeiro em 2026-12-22 13:29:37) |
| 2026-12-22 13:46:29 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Created: Container created (9x, primeiro em 2026-12-22 13:29:50) |
| 2026-12-22 13:46:29 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Started: Container started (9x, primeiro em 2026-12-22 13:29:51) |
| 2026-12-22 13:51:30 | container/app | execução anterior iniciou |
| 2026-12-22 13:51:30 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-22 13:51:30 |
| 2026-12-22 13:51:30 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (9x, primeiro em 2026-12-22 13:29:52) |
| 2026-12-22 13:55:15 | Pod/exitszero-6765dbb7cb-2lhqg | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af) (25x, primeiro em 2026-12-22 13:29:53) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2026-12-22T16:51:30.400741482Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
