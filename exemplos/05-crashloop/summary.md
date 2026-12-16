# Evidências: pod triagem-lab/crashloop-77bb5f6585-xdt7q

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:03
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `crashloop-77bb5f6585-xdt7q`, resolvido como Pod triagem-lab/crashloop-77bb5f6585-xdt7q
  - namespace triagem-lab encontrado buscando "crashloop-77bb5f6585-xdt7q" em todos os namespaces
  - Pod triagem-lab/crashloop-77bb5f6585-xdt7q existe

## Fatos principais

- 2026-12-16 11:55:51: container app: último término Error, exit 1; 1 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 11:55:52: condição Ready=False (ContainersNotReady)
- 2026-12-16 11:55:52: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 11:55:53: Pod/crashloop-77bb5f6585-xdt7q: BackOff 2x; última mensagem: Back-off restarting failed container app in pod crashloop-77bb5f6585-xdt7q_triagem-lab(749fd097-5b93-451c-9dcd-ae454e07b34d)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 11:55:46
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-77bb5f6585 (revisão 1, criado em 2026-12-16 11:55:46, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | Error, exit 1, fim 2026-12-16 11:55:51 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 11:55:46 |  |
| Initialized | True |  | 2026-12-16 11:55:46 |  |
| Ready | False | ContainersNotReady | 2026-12-16 11:55:52 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 11:55:52 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 11:55:46 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 11:52:29 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 11:52:29 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 11:52:29 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 11:52:41 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-6bfff64ccd-7jpjn | Running | 0/1 | 2 | OOMKilled | 32 Mi |
| triagem-lab/crashloop-77bb5f6585-xdt7q | Running | 0/1 | 1 | Error | 8 Mi |
| kube-system/kindnet-d8qjj | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-mx7mg | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 11:52:31 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 11:52:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 11:55:46 | Pod/crashloop-77bb5f6585-xdt7q | pod criado |
| 2026-12-16 11:55:46 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-77bb5f6585-xdt7q to triagem-worker2 |
| 2026-12-16 11:55:46 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 11:55:46 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-xdt7q |
| 2026-12-16 11:55:50 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.529s (3.529s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 11:55:51 | container/app | execução anterior iniciou |
| 2026-12-16 11:55:51 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-16 11:55:51 |
| 2026-12-16 11:55:51 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Created: Container created (2x, primeiro em 2026-12-16 11:55:50) |
| 2026-12-16 11:55:51 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Started: Container started (2x, primeiro em 2026-12-16 11:55:50) |
| 2026-12-16 11:55:51 | Pod/crashloop-77bb5f6585-xdt7q | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-16 11:55:53 | Pod/crashloop-77bb5f6585-xdt7q | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-77bb5f6585-xdt7q_triagem-lab(749fd097-5b93-451c-9dcd-ae454e07b34d) (2x, primeiro em 2026-12-16 11:55:52) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (263 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (263 bytes).

````
2026-12-16T14:55:51.482700870Z iniciando aplicação
2026-12-16T14:55:51.482714578Z conectando em postgres://app:[MASCARADO]@db:5432/app
2026-12-16T14:55:51.482716703Z Authorization: Bearer [MASCARADO]
2026-12-16T14:55:51.482727370Z erro: variavel DB_URL ausente
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
