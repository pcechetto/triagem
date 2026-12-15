# Evidências: pod triagem-lab/oomkill-6bfff64ccd-4hlc6

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:05:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 274c9e7-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-4hlc6`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-4hlc6
  - Pod triagem-lab/oomkill-6bfff64ccd-4hlc6 existe

## Fatos principais

- 2026-12-14 21:05:03: container app: último término OOMKilled, exit 137; 2 restart(s)
- 2026-12-14 21:05:14: container app terminado: OOMKilled, exit 137
- 2026-12-14 21:05:14: condição Ready=False (ContainersNotReady)
- 2026-12-14 21:05:14: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 21:05:14: Pod/oomkill-6bfff64ccd-4hlc6: BackOff 2x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-4hlc6_triagem-lab(fc671623-d4fd-4932-ad93-7adb15caf3d9)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 21:05:03
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-14 20:00:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-14 21:05:14 | false | 2 | OOMKilled, exit 137, fim 2026-12-14 21:05:03 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:bc21b0346f53`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 21:05:03 |  |
| Initialized | True |  | 2026-12-14 21:05:03 |  |
| Ready | False | ContainersNotReady | 2026-12-14 21:05:14 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 21:05:14 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-14 21:05:03 |  |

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
| triagem-lab/crashloop-77bb5f6585-ppvgk | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-6bfff64ccd-4hlc6 | Running | 0/1 | 2 | OOMKilled | 32 Mi |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 1 | Completed | 24 Mi |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:41:48 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-42s58 |
| 2026-12-14 21:04:17 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-bmqp6 |
| 2026-12-14 21:05:03 | Pod/oomkill-6bfff64ccd-4hlc6 | pod criado |
| 2026-12-14 21:05:03 | container/app | execução anterior iniciou |
| 2026-12-14 21:05:03 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-14 21:05:03 |
| 2026-12-14 21:05:03 | Pod/oomkill-6bfff64ccd-4hlc6 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-4hlc6 to triagem-worker |
| 2026-12-14 21:05:03 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-4hlc6 |
| 2026-12-14 21:05:14 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-14 21:05:14 |
| 2026-12-14 21:05:14 | Pod/oomkill-6bfff64ccd-4hlc6 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (3x, primeiro em 2026-12-14 21:05:03) |
| 2026-12-14 21:05:14 | Pod/oomkill-6bfff64ccd-4hlc6 | [Normal] Created: Container created (3x, primeiro em 2026-12-14 21:05:03) |
| 2026-12-14 21:05:14 | Pod/oomkill-6bfff64ccd-4hlc6 | [Normal] Started: Container started (3x, primeiro em 2026-12-14 21:05:03) |
| 2026-12-14 21:05:14 | Pod/oomkill-6bfff64ccd-4hlc6 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-4hlc6_triagem-lab(fc671623-d4fd-4932-ad93-7adb15caf3d9) (2x, primeiro em 2026-12-14 21:05:04) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `bruto/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://34414b96e8cafb7591e08a60c9f81c34eabca0719b18d96d6f817c6f4457f5a1
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
