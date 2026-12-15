# Evidências: pod triagem-lab/crashloop-77bb5f6585-ppvgk

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:30:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 025092c-dirty
- Alvo recebido: `crashloop-77bb5f6585-ppvgk`, resolvido como Pod triagem-lab/crashloop-77bb5f6585-ppvgk
  - namespace triagem-lab encontrado buscando "crashloop-77bb5f6585-ppvgk" em todos os namespaces
  - Pod triagem-lab/crashloop-77bb5f6585-ppvgk existe

## Fatos principais

- 2026-12-14 21:27:30: container app: último término Error, exit 1; 10 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-14 21:27:30: condição Ready=False (ContainersNotReady)
- 2026-12-14 21:27:30: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 21:29:51: Pod/crashloop-77bb5f6585-ppvgk: BackOff 30x; última mensagem: Back-off restarting failed container app in pod crashloop-77bb5f6585-ppvgk_triagem-lab(661ea0ff-05f4-475f-9aab-ef5a247b993c)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 21:01:20
- Owner: Deployment/crashloop (revisão 2, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-77bb5f6585 (revisão 2, criado em 2026-12-14 21:01:20, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 10 | Error, exit 1, fim 2026-12-14 21:27:30 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 21:01:21 |  |
| Initialized | True |  | 2026-12-14 21:01:20 |  |
| Ready | False | ContainersNotReady | 2026-12-14 21:27:30 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 21:27:30 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-14 21:01:20 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:35 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-ppvgk | Running | 0/1 | 10 | Error | 8 Mi |
| triagem-lab/oomkill-6bfff64ccd-64j7m | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 1 | Completed | 24 Mi |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 21:01:20 | Pod/crashloop-77bb5f6585-ppvgk | pod criado |
| 2026-12-14 21:01:20 | Pod/crashloop-77bb5f6585-ppvgk | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-77bb5f6585-ppvgk to triagem-worker |
| 2026-12-14 21:01:20 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-ppvgk |
| 2026-12-14 21:17:26 | Pod/crashloop-77bb5f6585-ppvgk | [Normal] Started: Container started (9x, primeiro em 2026-12-14 21:01:21) |
| 2026-12-14 21:22:29 | Pod/crashloop-77bb5f6585-ppvgk | [Normal] Created: Container created (10x, primeiro em 2026-12-14 21:01:21) |
| 2026-12-14 21:27:30 | container/app | execução anterior iniciou |
| 2026-12-14 21:27:30 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-14 21:27:30 |
| 2026-12-14 21:27:30 | Pod/crashloop-77bb5f6585-ppvgk | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (11x, primeiro em 2026-12-14 21:01:21) |
| 2026-12-14 21:29:51 | Pod/crashloop-77bb5f6585-ppvgk | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-77bb5f6585-ppvgk_triagem-lab(661ea0ff-05f4-475f-9aab-ef5a247b993c) (30x, primeiro em 2026-12-14 21:01:23) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `bruto/logs/app.log` (263 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `bruto/logs/app.previous.log` (263 bytes).

````
2026-12-15T00:27:30.678919768Z iniciando aplicação
2026-12-15T00:27:30.678930351Z conectando em postgres://app:[MASCARADO]@db:5432/app
2026-12-15T00:27:30.678932268Z Authorization: Bearer [MASCARADO]
2026-12-15T00:27:30.678975727Z erro: variavel DB_URL ausente
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
