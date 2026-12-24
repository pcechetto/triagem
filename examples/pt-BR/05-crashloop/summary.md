# Evidências: pod triagem-lab/crashloop-7c6cd645cc-qnjc4

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:19
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `crashloop-7c6cd645cc-qnjc4`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-qnjc4
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-qnjc4" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-qnjc4 existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Error, exit 1, fim 2026-12-24 19:56:50
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 7x em Pod/crashloop-7c6cd645cc-qnjc4, último em 2026-12-24 19:58:19
- Log de `app`: 4 linha(s) coletada(s), 1 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `app`: 4 linha(s) coletada(s), 1 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- 2026-12-24 19:56:50: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-24 19:56:50: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:56:50: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:19: Pod/crashloop-7c6cd645cc-qnjc4: BackOff 7x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-qnjc4_triagem-lab(b96170a9-c1c2-4b29-95d7-3296242153ab)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-qnjc4, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-24T22:56:50.126326689Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-qnjc4 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-qnjc4`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-24 19:56:50 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:50 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:50 | containers with unready status: [app] |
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
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-qnjc4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-84mll | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-9l2r5 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-6gpbp | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jt9kp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/migration-t5jd2 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-bqmfm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-pt784 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:43 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | pod criado |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-qnjc4 to triagem-worker |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:08 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-qnjc4 |
| 2026-12-24 19:53:45 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 31.938s (36.416s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:56:50 | container/app | execução anterior iniciou |
| 2026-12-24 19:56:50 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-24 19:56:50 |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:45) |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:45) |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:45) |
| 2026-12-24 19:58:19 | Pod/crashloop-7c6cd645cc-qnjc4 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-qnjc4_triagem-lab(b96170a9-c1c2-4b29-95d7-3296242153ab) (7x, primeiro em 2026-12-24 19:53:46) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-24T22:56:50.126297178Z starting application
2026-12-24T22:56:50.126306974Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-24T22:56:50.126308766Z Authorization: Bearer [MASKED]
2026-12-24T22:56:50.126326689Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
