# Evidências: pod triagem-lab/crashloop-7c6cd645cc-6hkg5

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:20:30
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `crashloop-7c6cd645cc-6hkg5`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-6hkg5
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-6hkg5" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-6hkg5 existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Error, exit 1, fim 2026-12-24 18:19:08
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 7x em Pod/crashloop-7c6cd645cc-6hkg5, último em 2026-12-24 18:20:28
- Log de `app`: 4 linha(s) coletada(s), 1 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `app`: 4 linha(s) coletada(s), 1 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- 2026-12-24 18:19:08: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-24 18:19:08: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:19:08: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:28: Pod/crashloop-7c6cd645cc-6hkg5: BackOff 7x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-6hkg5_triagem-lab(7b0975ad-f87c-466a-afaf-876333b17e75)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-6hkg5, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-24T21:19:08.407432599Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-6hkg5 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-6hkg5`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 18:16:09
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-24 18:16:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-24 18:19:08 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:10 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:19:08 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:19:08 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/crashloop-7c6cd645cc-6hkg5 | pod criado |
| 2026-12-24 18:16:09 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-6hkg5 to triagem-worker |
| 2026-12-24 18:16:09 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-6hkg5 |
| 2026-12-24 18:16:10 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 18:16:18 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.303s (7.996s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 18:19:08 | container/app | execução anterior iniciou |
| 2026-12-24 18:19:08 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-24 18:19:08 |
| 2026-12-24 18:19:08 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Created: Container created (6x, primeiro em 2026-12-24 18:16:18) |
| 2026-12-24 18:19:08 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Started: Container started (6x, primeiro em 2026-12-24 18:16:18) |
| 2026-12-24 18:19:08 | Pod/crashloop-7c6cd645cc-6hkg5 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 18:16:18) |
| 2026-12-24 18:20:28 | Pod/crashloop-7c6cd645cc-6hkg5 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-6hkg5_triagem-lab(7b0975ad-f87c-466a-afaf-876333b17e75) (7x, primeiro em 2026-12-24 18:16:19) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-24T21:19:08.407394306Z starting application
2026-12-24T21:19:08.407408640Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-24T21:19:08.407410431Z Authorization: Bearer [MASKED]
2026-12-24T21:19:08.407432599Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
