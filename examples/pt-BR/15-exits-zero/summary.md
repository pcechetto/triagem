# Evidências: pod triagem-lab/exitszero-6765dbb7cb-5cc5m

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:06
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-5cc5m`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-5cc5m
  - Pod triagem-lab/exitszero-6765dbb7cb-5cc5m existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Completed, exit 0, fim 2027-01-01 22:41:42
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/exitszero-6765dbb7cb-5cc5m, último em 2027-01-01 22:43:06
- Log de `app`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container app em waiting: CrashLoopBackOff
- 2027-01-01 22:41:43: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:41:43: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:43:06: Pod/exitszero-6765dbb7cb-5cc5m: BackOff 6x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-5cc5m, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (5 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/9/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e)`
- `evidence.json` `/events/9/count`: `6`
- `raw/logs/app.previous.log` `L1`: `2027-01-02T01:41:42.884170829Z batch finished: 120 records`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-5cc5m -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-5cc5m`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2027-01-01 22:38:39
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2027-01-01 22:38:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2027-01-01 22:41:42 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:39 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:41:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:41:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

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
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | pod criado |
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-5cc5m to triagem-worker |
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2027-01-01 22:38:39 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-5cc5m |
| 2027-01-01 22:38:49 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.001s (9.984s including waiting). Image size: 1906887 bytes. |
| 2027-01-01 22:41:42 | container/app | execução anterior iniciou |
| 2027-01-01 22:41:42 | container/app | execução anterior terminou: Completed, exit 0, fim 2027-01-01 22:41:42 |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:38:49) |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Started: Container started (6x, primeiro em 2027-01-01 22:38:49) |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2027-01-01 22:38:50) |
| 2027-01-01 22:43:06 | Pod/exitszero-6765dbb7cb-5cc5m | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e) (6x, primeiro em 2027-01-01 22:38:51) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2027-01-02T01:41:42.884170829Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
