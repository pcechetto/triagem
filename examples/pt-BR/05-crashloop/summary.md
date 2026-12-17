# Evidências: pod triagem-lab/crashloop-7c6cd645cc-784rw

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 23:06:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.0
- Alvo recebido: `crashloop-7c6cd645cc-784rw`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-784rw
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-784rw" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-784rw existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-784rw, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-17T02:05:10.344179426Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-784rw -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-784rw`

## Fatos principais

- 2026-12-16 23:05:10: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 23:05:10: condição Ready=False (ContainersNotReady)
- 2026-12-16 23:05:10: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:06:39: Pod/crashloop-7c6cd645cc-784rw: BackOff 7x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-784rw_triagem-lab(b0394e04-0b72-4297-8e20-d5a819495345)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 23:02:15
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-16 23:02:15, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-16 23:05:10 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 23:02:16 |  |
| Initialized | True |  | 2026-12-16 23:02:15 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:05:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:05:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 23:02:15 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 23:01:58 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 23:01:58 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 23:01:58 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 23:02:11 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-xf6fc | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-784rw | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-p5cz4 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-2nxrz | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 23:02:15 | Pod/crashloop-7c6cd645cc-784rw | pod criado |
| 2026-12-16 23:02:15 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-784rw to triagem-worker2 |
| 2026-12-16 23:02:15 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-784rw |
| 2026-12-16 23:02:16 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 23:02:24 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.405s (7.887s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 23:05:10 | container/app | execução anterior iniciou |
| 2026-12-16 23:05:10 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-16 23:05:10 |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Created: Container created (6x, primeiro em 2026-12-16 23:02:24) |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Started: Container started (6x, primeiro em 2026-12-16 23:02:24) |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 23:02:24) |
| 2026-12-16 23:06:39 | Pod/crashloop-7c6cd645cc-784rw | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-784rw_triagem-lab(b0394e04-0b72-4297-8e20-d5a819495345) (7x, primeiro em 2026-12-16 23:02:25) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-17T02:05:10.344171264Z starting application
2026-12-17T02:05:10.344182008Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-17T02:05:10.344183965Z Authorization: Bearer [MASKED]
2026-12-17T02:05:10.344179426Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
