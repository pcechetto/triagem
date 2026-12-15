# Evidências: pod triagem-lab/oomkill-6bfff64ccd-td5xn

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-td5xn`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-td5xn
  - Pod triagem-lab/oomkill-6bfff64ccd-td5xn existe

## Fatos principais

- 2026-12-15 10:11:28: container app: último término OOMKilled, exit 137; 2 restart(s)
- 2026-12-15 10:11:42: container app terminado: OOMKilled, exit 137
- 2026-12-15 10:11:43: condição Ready=False (ContainersNotReady)
- 2026-12-15 10:11:43: condição ContainersReady=False (ContainersNotReady)
- 2026-12-15 10:11:43: Pod/oomkill-6bfff64ccd-td5xn: BackOff 3x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-td5xn_triagem-lab(03772d4f-5283-42bf-84d2-d8e0f327346f)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-15 10:11:22
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-15 10:11:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-15 10:11:42 | false | 2 | OOMKilled, exit 137, fim 2026-12-15 10:11:28 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:bc21b0346f53`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-15 10:11:22 |  |
| Initialized | True |  | 2026-12-15 10:11:22 |  |
| Ready | False | ContainersNotReady | 2026-12-15 10:11:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-15 10:11:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-15 10:11:22 |  |

## Nó do pod: triagem-worker2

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
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-6bfff64ccd-td5xn | Running | 0/1 | 2 | OOMKilled | 32 Mi |
| kube-system/kindnet-9rc4f | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-wj5jj | Running | 1/1 | 0 | - | 0 |
| triagem-lab/readiness-5c86f76c84-nxsc5 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:05 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-15 10:11:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-15 10:11:18 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-15 10:11:22 | Pod/oomkill-6bfff64ccd-td5xn | pod criado |
| 2026-12-15 10:11:22 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-td5xn to triagem-worker2 |
| 2026-12-15 10:11:22 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-15 10:11:22 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-td5xn |
| 2026-12-15 10:11:27 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.046s (5.046s including waiting). Image size: 18578230 bytes. |
| 2026-12-15 10:11:28 | container/app | execução anterior iniciou |
| 2026-12-15 10:11:28 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-15 10:11:28 |
| 2026-12-15 10:11:42 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-15 10:11:42 |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Created: Container created (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Started: Container started (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-15 10:11:28) |
| 2026-12-15 10:11:43 | Pod/oomkill-6bfff64ccd-td5xn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-td5xn_triagem-lab(03772d4f-5283-42bf-84d2-d8e0f327346f) (3x, primeiro em 2026-12-15 10:11:29) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `bruto/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://7de5fa71b28e8eddc16112806b5d563f6b0f1ec09350b937e34a184602d80024
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
