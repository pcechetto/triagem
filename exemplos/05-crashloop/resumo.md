# Evidências: pod triagem-lab/crashloop-77bb5f6585-sbchn

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3
- Alvo recebido: `crashloop-77bb5f6585-sbchn`, resolvido como Pod triagem-lab/crashloop-77bb5f6585-sbchn
  - namespace triagem-lab encontrado buscando "crashloop-77bb5f6585-sbchn" em todos os namespaces
  - Pod triagem-lab/crashloop-77bb5f6585-sbchn existe

## Fatos principais

- 2026-12-15 10:11:32: container app: último término Error, exit 1; 2 restart(s)
- 2026-12-15 10:11:45: container app terminado: Error, exit 1
- 2026-12-15 10:11:45: condição Ready=False (ContainersNotReady)
- 2026-12-15 10:11:45: condição ContainersReady=False (ContainersNotReady)
- 2026-12-15 10:11:45: Pod/crashloop-77bb5f6585-sbchn: BackOff 3x; última mensagem: Back-off restarting failed container app in pod crashloop-77bb5f6585-sbchn_triagem-lab(883faffe-c62b-4acb-b209-f734e183ed6d)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-15 10:11:22
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-77bb5f6585 (revisão 1, criado em 2026-12-15 10:11:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: Error, exit 1, fim 2026-12-15 10:11:45 | false | 2 | Error, exit 1, fim 2026-12-15 10:11:32 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-15 10:11:22 |  |
| Initialized | True |  | 2026-12-15 10:11:22 |  |
| Ready | False | ContainersNotReady | 2026-12-15 10:11:45 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-15 10:11:45 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-15 10:11:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-15 10:11:05 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-15 10:11:05 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-15 10:11:05 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-15 10:11:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-sbchn | Running | 0/1 | 2 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-5jvfr | Running | 1/1 | 2 | Completed | 16 Mi |
| kube-system/kindnet-v9pzx | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-hn56h | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-lrs5v | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-15 10:11:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-15 10:11:22 | Pod/crashloop-77bb5f6585-sbchn | pod criado |
| 2026-12-15 10:11:22 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-77bb5f6585-sbchn to triagem-worker |
| 2026-12-15 10:11:22 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-15 10:11:22 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-sbchn |
| 2026-12-15 10:11:31 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.535s (9.39s including waiting). Image size: 1906887 bytes. |
| 2026-12-15 10:11:32 | container/app | execução anterior iniciou |
| 2026-12-15 10:11:32 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-15 10:11:32 |
| 2026-12-15 10:11:45 | container/app | terminou: Error, exit 1, fim 2026-12-15 10:11:45 |
| 2026-12-15 10:11:45 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Created: Container created (3x, primeiro em 2026-12-15 10:11:31) |
| 2026-12-15 10:11:45 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Started: Container started (3x, primeiro em 2026-12-15 10:11:32) |
| 2026-12-15 10:11:45 | Pod/crashloop-77bb5f6585-sbchn | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-15 10:11:32) |
| 2026-12-15 10:11:45 | Pod/crashloop-77bb5f6585-sbchn | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-77bb5f6585-sbchn_triagem-lab(883faffe-c62b-4acb-b209-f734e183ed6d) (3x, primeiro em 2026-12-15 10:11:33) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `bruto/logs/app.log` (263 bytes).

````
2026-12-15T13:11:45.475281902Z erro: variavel DB_URL ausente
2026-12-15T13:11:45.475291317Z iniciando aplicação
2026-12-15T13:11:45.475295775Z conectando em postgres://app:[MASCARADO]@db:5432/app
2026-12-15T13:11:45.475297025Z Authorization: Bearer [MASCARADO]
````

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `bruto/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://8fddf18ba49ee0639e2f8a40b4d9bae2e035bdfc6c9eb938e0ff3e5ae3249645
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
