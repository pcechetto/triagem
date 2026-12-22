# Evidências: pod triagem-lab/oomkill-7df4bd888d-q2mgb

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:21:16
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-q2mgb`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-q2mgb
  - Pod triagem-lab/oomkill-7df4bd888d-q2mgb existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-q2mgb, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-q2mgb --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-q2mgb -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-21 22:20:00: container app: último término OOMKilled, exit 137; 4 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-21 22:20:00: condição Ready=False (ContainersNotReady)
- 2026-12-21 22:20:00: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:21:15: Pod/oomkill-7df4bd888d-q2mgb: BackOff 5x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-q2mgb_triagem-lab(58e66ab9-eeee-48e2-bd71-38f04513d3c8)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-21 22:18:28
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-21 22:18:28, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, fim 2026-12-21 22:20:00 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:28 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:20:00 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:20:00 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-25bcg | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-q2mgb | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-4kldw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-gjdtf | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-976g2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-s8q74 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/oomkill-7df4bd888d-q2mgb | pod criado |
| 2026-12-21 22:18:28 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-q2mgb to triagem-worker2 |
| 2026-12-21 22:18:28 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-21 22:18:28 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-q2mgb |
| 2026-12-21 22:18:33 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.76s (4.76s including waiting). Image size: 18585591 bytes. |
| 2026-12-21 22:20:00 | container/app | execução anterior iniciou |
| 2026-12-21 22:20:00 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-21 22:20:00 |
| 2026-12-21 22:20:00 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Created: Container created (5x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:20:00 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Started: Container started (5x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:20:00 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-21 22:18:34) |
| 2026-12-21 22:21:15 | Pod/oomkill-7df4bd888d-q2mgb | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-q2mgb_triagem-lab(58e66ab9-eeee-48e2-bd71-38f04513d3c8) (5x, primeiro em 2026-12-21 22:18:35) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
