# Evidências: pod triagem-lab/oomkill-6bfff64ccd-7jpjn

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:03
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-7jpjn`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-7jpjn
  - Pod triagem-lab/oomkill-6bfff64ccd-7jpjn existe

## Fatos principais

- 2026-12-16 11:55:47: container app: último término OOMKilled, exit 137; 2 restart(s)
- 2026-12-16 11:56:00: container app terminado: OOMKilled, exit 137
- 2026-12-16 11:56:01: condição Ready=False (ContainersNotReady)
- 2026-12-16 11:56:01: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 11:56:01: Pod/oomkill-6bfff64ccd-7jpjn: BackOff 2x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-7jpjn_triagem-lab(eb0909b9-bdb9-4fc4-974a-696beb8f1ab7)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 11:55:46
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-16 11:55:46, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-16 11:56:00 | false | 2 | OOMKilled, exit 137, fim 2026-12-16 11:55:47 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 11:55:46 |  |
| Initialized | True |  | 2026-12-16 11:55:46 |  |
| Ready | False | ContainersNotReady | 2026-12-16 11:56:01 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 11:56:01 | containers with unready status: [app] |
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
| 2026-12-16 11:55:46 | Pod/oomkill-6bfff64ccd-7jpjn | pod criado |
| 2026-12-16 11:55:46 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-7jpjn to triagem-worker2 |
| 2026-12-16 11:55:46 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-7jpjn |
| 2026-12-16 11:55:47 | container/app | execução anterior iniciou |
| 2026-12-16 11:55:47 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 11:55:47 |
| 2026-12-16 11:56:00 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-16 11:56:00 |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Created: Container created (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Started: Container started (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:01 | Pod/oomkill-6bfff64ccd-7jpjn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-7jpjn_triagem-lab(eb0909b9-bdb9-4fc4-974a-696beb8f1ab7) (2x, primeiro em 2026-12-16 11:55:48) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://a814db0f3768ff32dd9bbea96b6fbdcbe939a4292004523486c6687566387370
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
