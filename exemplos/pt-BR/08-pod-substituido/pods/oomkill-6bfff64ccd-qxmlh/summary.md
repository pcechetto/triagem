# Evidências: pod triagem-lab/oomkill-6bfff64ccd-qxmlh

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:59
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Fatos principais

- 2026-12-16 12:41:58: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 12:41:58: container app terminado: OOMKilled, exit 137
- 2026-12-16 12:41:59: condição Ready=False (ContainersNotReady)
- 2026-12-16 12:41:59: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:59: Pod/oomkill-6bfff64ccd-qxmlh: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-qxmlh_triagem-lab(e2c5e140-a5a1-4a02-95c0-227c15b2a81b)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 12:41:58
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-16 12:41:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-16 12:41:58 | false | 1 | OOMKilled, exit 137, fim 2026-12-16 12:41:58 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:58 |  |
| Initialized | True |  | 2026-12-16 12:41:58 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:59 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:59 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:58 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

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
| triagem-lab/oomkill-6bfff64ccd-qxmlh | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | pod criado |
| 2026-12-16 12:41:58 | container/app | execução anterior iniciou |
| 2026-12-16 12:41:58 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 12:41:58 |
| 2026-12-16 12:41:58 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-16 12:41:58 |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-qxmlh to triagem-worker2 |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Created: Container created (2x, primeiro em 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Started: Container started (2x, primeiro em 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-qxmlh |
| 2026-12-16 12:41:59 | Pod/oomkill-6bfff64ccd-qxmlh | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-qxmlh_triagem-lab(e2c5e140-a5a1-4a02-95c0-227c15b2a81b) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://dc9f30fbe63d29646fcd8caefe5dde2d0bc2ffc03fe5bf24e95a549ef5439c49
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
