# Evidências: pod triagem-lab/crashloop-77bb5f6585-7mtch

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-6-g0feff32-dirty
- Alvo recebido: `crashloop-77bb5f6585-7mtch`, resolvido como Pod triagem-lab/crashloop-77bb5f6585-7mtch
  - namespace triagem-lab encontrado buscando "crashloop-77bb5f6585-7mtch" em todos os namespaces
  - Pod triagem-lab/crashloop-77bb5f6585-7mtch existe

## Fatos principais

- 2026-12-16 12:41:47: container app: último término Error, exit 1; 1 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 12:41:48: condição Ready=False (ContainersNotReady)
- 2026-12-16 12:41:48: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:49: Pod/crashloop-77bb5f6585-7mtch: BackOff 2x; última mensagem: Back-off restarting failed container app in pod crashloop-77bb5f6585-7mtch_triagem-lab(25827525-7c56-45e9-b9d9-e9acc9f33396)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 12:41:38
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-77bb5f6585 (revisão 1, criado em 2026-12-16 12:41:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | Error, exit 1, fim 2026-12-16 12:41:47 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `SENHA_FAKE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:48 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:48 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:03 | kubelet is posting ready status |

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
| triagem-lab/crashloop-77bb5f6585-7mtch | Running | 0/1 | 1 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-mnnwn | Running | 1/1 | 1 | Completed | 16 Mi |
| kube-system/kindnet-5nf7d | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-md28c | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:40:53 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 12:41:03 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/crashloop-77bb5f6585-7mtch | pod criado |
| 2026-12-16 12:41:38 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-77bb5f6585-7mtch to triagem-worker |
| 2026-12-16 12:41:38 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-7mtch |
| 2026-12-16 12:41:39 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 12:41:47 | container/app | execução anterior iniciou |
| 2026-12-16 12:41:47 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-16 12:41:47 |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.491s (7.913s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Created: Container created (2x, primeiro em 2026-12-16 12:41:47) |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Started: Container started (2x, primeiro em 2026-12-16 12:41:47) |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-16 12:41:49 | Pod/crashloop-77bb5f6585-7mtch | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-77bb5f6585-7mtch_triagem-lab(25827525-7c56-45e9-b9d9-e9acc9f33396) (2x, primeiro em 2026-12-16 12:41:48) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (257 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (257 bytes).

````
2026-12-16T15:41:47.846618113Z iniciando aplicação
2026-12-16T15:41:47.846880744Z conectando em postgres://app:[MASKED]@db:5432/app
2026-12-16T15:41:47.846882911Z Authorization: Bearer [MASKED]
2026-12-16T15:41:47.846618196Z erro: variavel DB_URL ausente
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
