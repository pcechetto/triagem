# Evidências: pod triagem-lab/oomkill-7df4bd888d-7cfw6

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:51
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Fatos principais

- 2026-12-16 13:46:49: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 13:46:49: container app terminado: OOMKilled, exit 137
- 2026-12-16 13:46:50: condição Ready=False (ContainersNotReady)
- 2026-12-16 13:46:50: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:50: Pod/oomkill-7df4bd888d-7cfw6: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-7cfw6_triagem-lab(2e90860a-0d56-4a4a-94aa-7789b1af2aa9)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 13:46:48
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-16 13:39:44, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-16 13:46:49 | false | 1 | OOMKilled, exit 137, fim 2026-12-16 13:46:49 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:46:49 |  |
| Initialized | True |  | 2026-12-16 13:46:48 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:46:50 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:46:50 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 13:46:48 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:40 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-7cfw6 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7tcbp | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-4rnnq | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-cdpt8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-42rk7 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:30 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 13:39:40 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-pgfmz |
| 2026-12-16 13:44:05 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wcng8 |
| 2026-12-16 13:46:48 | Pod/oomkill-7df4bd888d-7cfw6 | pod criado |
| 2026-12-16 13:46:48 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7cfw6 to triagem-worker2 |
| 2026-12-16 13:46:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7cfw6 |
| 2026-12-16 13:46:49 | container/app | execução anterior iniciou |
| 2026-12-16 13:46:49 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 13:46:49 |
| 2026-12-16 13:46:49 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-16 13:46:49 |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-16 13:46:49) |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Created: Container created (2x, primeiro em 2026-12-16 13:46:49) |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Started: Container started (2x, primeiro em 2026-12-16 13:46:49) |
| 2026-12-16 13:46:50 | Pod/oomkill-7df4bd888d-7cfw6 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7cfw6_triagem-lab(2e90860a-0d56-4a4a-94aa-7789b1af2aa9) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://a8cc526613224a92a9256371cc9b65adff4d7019ec846705f3e0a908ab8dd2fd
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
