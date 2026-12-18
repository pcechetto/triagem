# Evidências: pod triagem-lab/crashloop-7c6cd645cc-hzr5p

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 15:12:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.2
- Alvo recebido: `crashloop-7c6cd645cc-hzr5p`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-hzr5p
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-hzr5p" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-hzr5p existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-hzr5p, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-18T18:11:27.648990299Z error: DB_URL variable is missing`

Próximos passos (os comandos só leem):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-hzr5p -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-hzr5p`

## Fatos principais

- 2026-12-18 15:11:27: container app: último término Error, exit 1; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-18 15:11:28: condição Ready=False (ContainersNotReady)
- 2026-12-18 15:11:28: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 15:12:40: Pod/crashloop-7c6cd645cc-hzr5p: BackOff 8x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hzr5p_triagem-lab(7c524bc1-1178-4844-b0ba-3955b50f7e9c)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-18 15:08:42
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-18 15:08:42, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, fim 2026-12-18 15:11:27 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 15:08:42 |  |
| Initialized | True |  | 2026-12-18 15:08:42 |  |
| Ready | False | ContainersNotReady | 2026-12-18 15:11:28 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 15:11:28 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 15:08:42 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 15:07:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 15:07:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 15:07:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 15:08:07 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-n6qj4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hzr5p | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-k2b2k | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-dvs4j | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 15:07:55 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-18 15:07:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 15:08:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 15:08:42 | Pod/crashloop-7c6cd645cc-hzr5p | pod criado |
| 2026-12-18 15:08:42 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-hzr5p to triagem-worker2 |
| 2026-12-18 15:08:42 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-18 15:08:42 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-hzr5p |
| 2026-12-18 15:08:46 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.616s (3.616s including waiting). Image size: 1906887 bytes. |
| 2026-12-18 15:11:27 | container/app | execução anterior iniciou |
| 2026-12-18 15:11:27 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-18 15:11:27 |
| 2026-12-18 15:11:27 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Created: Container created (6x, primeiro em 2026-12-18 15:08:46) |
| 2026-12-18 15:11:27 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Started: Container started (6x, primeiro em 2026-12-18 15:08:46) |
| 2026-12-18 15:11:27 | Pod/crashloop-7c6cd645cc-hzr5p | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-18 15:08:46) |
| 2026-12-18 15:12:40 | Pod/crashloop-7c6cd645cc-hzr5p | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hzr5p_triagem-lab(7c524bc1-1178-4844-b0ba-3955b50f7e9c) (8x, primeiro em 2026-12-18 15:08:47) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-18T18:11:27.648955354Z starting application
2026-12-18T18:11:27.648963976Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-18T18:11:27.648965309Z Authorization: Bearer [MASKED]
2026-12-18T18:11:27.648990299Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
