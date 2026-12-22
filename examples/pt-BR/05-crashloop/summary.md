# Evidências: pod triagem-lab/crashloop-7c6cd645cc-sp4br

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:50
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `crashloop-7c6cd645cc-sp4br`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-sp4br
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-sp4br" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-sp4br existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-sp4br, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `9`
- `raw/logs/app.previous.log` `L4`: `2026-12-22T16:51:08.363165064Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-sp4br -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-sp4br`

## Fatos principais

- 2026-12-22 13:51:08: container app: último término Error, exit 1; 9 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-22 13:51:09: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:51:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:53: Pod/crashloop-7c6cd645cc-sp4br: BackOff 23x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-sp4br_triagem-lab(2ec37150-29d2-4e05-a575-152134491681)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 13:29:39
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-22 13:29:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | Error, exit 1, fim 2026-12-22 13:51:08 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:39 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:51:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:51:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:39 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Pod/crashloop-7c6cd645cc-sp4br | pod criado |
| 2026-12-22 13:29:39 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-sp4br to triagem-worker |
| 2026-12-22 13:29:39 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-sp4br |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:49 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 4.012s (9.662s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:45:54 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Created: Container created (9x, primeiro em 2026-12-22 13:29:50) |
| 2026-12-22 13:45:54 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Started: Container started (9x, primeiro em 2026-12-22 13:29:51) |
| 2026-12-22 13:51:08 | container/app | execução anterior iniciou |
| 2026-12-22 13:51:08 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-22 13:51:08 |
| 2026-12-22 13:51:08 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (9x, primeiro em 2026-12-22 13:29:52) |
| 2026-12-22 13:54:53 | Pod/crashloop-7c6cd645cc-sp4br | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-sp4br_triagem-lab(2ec37150-29d2-4e05-a575-152134491681) (23x, primeiro em 2026-12-22 13:29:53) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-22T16:51:08.363148814Z starting application
2026-12-22T16:51:08.363165605Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-22T16:51:08.363168355Z Authorization: Bearer [MASKED]
2026-12-22T16:51:08.363165064Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
