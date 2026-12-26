# Evidências: pod triagem-lab/crashloop-7c6cd645cc-jmpqr

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:08:11
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `crashloop-7c6cd645cc-jmpqr`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-jmpqr
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-jmpqr" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-jmpqr existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 4
- Último término: `app` Error, exit 1, fim 2026-12-26 13:06:54
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/crashloop-7c6cd645cc-jmpqr, último em 2026-12-26 13:08:10
- Log de `app`: 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 13:06:54: container app: último término Error, exit 1; 4 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 13:06:54: condição Ready=False (ContainersNotReady)
- 2026-12-26 13:06:54: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:08:10: Pod/crashloop-7c6cd645cc-jmpqr: BackOff 6x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-jmpqr_triagem-lab(ca2ef4eb-f4ea-4cb2-a4f9-a48a33bdba45)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-jmpqr, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `4`
- `raw/logs/app.previous.log` `L1`: `2026-12-26T16:06:54.553921530Z error: DB_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-jmpqr -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-jmpqr`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 13:05:08
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-26 13:05:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | Error, exit 1, fim 2026-12-26 13:06:54 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | True |  | 2026-12-26 13:05:08 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:06:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:06:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 13:05:08 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dp7tb | Running | 1/1 | 6 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-96vzs | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xlvd2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-jmpqr | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-79sjx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-mdzkp | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:04:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 13:05:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 13:05:08 | Pod/crashloop-7c6cd645cc-jmpqr | pod criado |
| 2026-12-26 13:05:08 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-jmpqr to triagem-worker2 |
| 2026-12-26 13:05:08 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-jmpqr |
| 2026-12-26 13:05:09 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 13:05:17 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.445s (8.093s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 13:06:54 | container/app | execução anterior iniciou |
| 2026-12-26 13:06:54 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-26 13:06:54 |
| 2026-12-26 13:06:54 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Created: Container created (5x, primeiro em 2026-12-26 13:05:17) |
| 2026-12-26 13:06:54 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Started: Container started (5x, primeiro em 2026-12-26 13:05:17) |
| 2026-12-26 13:06:54 | Pod/crashloop-7c6cd645cc-jmpqr | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-26 13:05:17) |
| 2026-12-26 13:08:10 | Pod/crashloop-7c6cd645cc-jmpqr | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-jmpqr_triagem-lab(ca2ef4eb-f4ea-4cb2-a4f9-a48a33bdba45) (6x, primeiro em 2026-12-26 13:05:18) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-26T16:06:54.553921530Z error: DB_URL variable is missing
2026-12-26T16:06:54.553939783Z starting application
2026-12-26T16:06:54.553941200Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-26T16:06:54.553951451Z Authorization: Bearer [MASKED]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
