# Evidências: pod triagem-lab/crashloop-7c6cd645cc-hwdf5

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-16-gcd2e5a5-dirty
- Alvo recebido: `crashloop-7c6cd645cc-hwdf5`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-hwdf5
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-hwdf5" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-hwdf5 existe

## Fatos principais

- 2026-12-16 13:45:32: container app: último término Error, exit 1; 6 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 13:45:33: condição Ready=False (ContainersNotReady)
- 2026-12-16 13:45:33: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:41: Pod/crashloop-7c6cd645cc-hwdf5: BackOff 10x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hwdf5_triagem-lab(1a691a6b-5692-4a17-8ee5-26c946e96d6f)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 13:39:44
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-16 13:39:44, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, fim 2026-12-16 13:45:32 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:39:44 |  |
| Initialized | True |  | 2026-12-16 13:39:44 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:45:33 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:45:33 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 13:39:44 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:39 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-bbbfs | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hwdf5 | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-hksx7 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-r96ld | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:29 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 13:39:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | pod criado |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-hwdf5 to triagem-worker |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 13:39:44 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-hwdf5 |
| 2026-12-16 13:39:52 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.511s (8.307s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 13:45:32 | container/app | execução anterior iniciou |
| 2026-12-16 13:45:32 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-16 13:45:32 |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Created: Container created (7x, primeiro em 2026-12-16 13:39:52) |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Started: Container started (7x, primeiro em 2026-12-16 13:39:52) |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-16 13:39:53) |
| 2026-12-16 13:46:41 | Pod/crashloop-7c6cd645cc-hwdf5 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hwdf5_triagem-lab(1a691a6b-5692-4a17-8ee5-26c946e96d6f) (10x, primeiro em 2026-12-16 13:39:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-16T16:45:32.724355500Z error: DB_URL variable is missing
2026-12-16T16:45:32.724385209Z starting application
2026-12-16T16:45:32.724420459Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-16T16:45:32.724422625Z Authorization: Bearer [MASKED]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
