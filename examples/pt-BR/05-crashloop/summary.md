# Evidências: pod triagem-lab/crashloop-7c6cd645cc-9clz8

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 19:49:16
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.7.0
- Alvo recebido: `crashloop-7c6cd645cc-9clz8`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-9clz8
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-9clz8" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-9clz8 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-9clz8, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L1`: `2026-12-21T22:47:53.702373737Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-9clz8 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-9clz8`

## Fatos principais

- 2026-12-21 19:47:53: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-21 19:47:53: condição Ready=False (ContainersNotReady)
- 2026-12-21 19:47:53: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:49:09: Pod/crashloop-7c6cd645cc-9clz8: BackOff 7x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-9clz8_triagem-lab(557444a3-d787-4092-805f-75bcf0e1e803)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-21 19:45:04
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-21 19:45:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-21 19:47:53 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:04 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:47:53 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:47:53 | containers with unready status: [app] |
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
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-gwvt2 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-9clz8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-n6tsp | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-hgw64 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-4k8xw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 19:39:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 19:40:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/crashloop-7c6cd645cc-9clz8 | pod criado |
| 2026-12-21 19:45:04 | Pod/crashloop-7c6cd645cc-9clz8 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-9clz8 to triagem-worker |
| 2026-12-21 19:45:04 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-9clz8 |
| 2026-12-21 19:47:53 | container/app | execução anterior iniciou |
| 2026-12-21 19:47:53 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-21 19:47:53 |
| 2026-12-21 19:47:53 | Pod/crashloop-7c6cd645cc-9clz8 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:47:53 | Pod/crashloop-7c6cd645cc-9clz8 | [Normal] Created: Container created (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:47:53 | Pod/crashloop-7c6cd645cc-9clz8 | [Normal] Started: Container started (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:49:09 | Pod/crashloop-7c6cd645cc-9clz8 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-9clz8_triagem-lab(557444a3-d787-4092-805f-75bcf0e1e803) (7x, primeiro em 2026-12-21 19:45:06) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-21T22:47:53.702373737Z error: DB_URL variable is missing
2026-12-21T22:47:53.702386737Z starting application
2026-12-21T22:47:53.702389946Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-21T22:47:53.702391654Z Authorization: Bearer [MASKED]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
