# Evidências: pod triagem-lab/oomkill-7df4bd888d-5tqxp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-19 00:37:21
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.6.1
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-5tqxp`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-5tqxp
  - Pod triagem-lab/oomkill-7df4bd888d-5tqxp existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-5tqxp, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `9`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-5tqxp --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-5tqxp -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-19 00:35:57: container app: último término OOMKilled, exit 137; 9 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-19 00:35:58: condição Ready=False (ContainersNotReady)
- 2026-12-19 00:35:58: condição ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:37:05: Pod/oomkill-7df4bd888d-5tqxp: BackOff 21x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-5tqxp_triagem-lab(7696b68a-33d4-43dd-8cb8-890c002834ca)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-19 00:14:43
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-19 00:14:43, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | OOMKilled, exit 137, fim 2026-12-19 00:35:57 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:14:43 |  |
| Initialized | True |  | 2026-12-19 00:14:43 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:35:58 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:35:58 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-19 00:14:43 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:33 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 736 Mi | 12.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-5tqxp | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| kube-system/kindnet-xpzdp | Running | 1/1 | 0 | - | 50 Mi |
| triagem/triagem-54d4c77997-xcgwz | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/imagepull-949f7965b-vdpk8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-5qbv5 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-19 00:14:21 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-19 00:14:23 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-19 00:14:33 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | pod criado |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-5tqxp to triagem-worker |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-19 00:14:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-5tqxp |
| 2026-12-19 00:14:48 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.614s (4.614s including waiting). Image size: 18585591 bytes. |
| 2026-12-19 00:30:55 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Created: Container created (9x, primeiro em 2026-12-19 00:14:48) |
| 2026-12-19 00:30:55 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Started: Container started (9x, primeiro em 2026-12-19 00:14:48) |
| 2026-12-19 00:35:57 | container/app | execução anterior iniciou |
| 2026-12-19 00:35:57 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-19 00:35:57 |
| 2026-12-19 00:35:57 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (9x, primeiro em 2026-12-19 00:14:49) |
| 2026-12-19 00:37:05 | Pod/oomkill-7df4bd888d-5tqxp | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-5tqxp_triagem-lab(7696b68a-33d4-43dd-8cb8-890c002834ca) (21x, primeiro em 2026-12-19 00:14:50) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
