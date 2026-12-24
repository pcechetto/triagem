# Evidências: pod triagem-lab/oomkill-7df4bd888d-6gpbp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:57:29
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-6gpbp`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-6gpbp
  - Pod triagem-lab/oomkill-7df4bd888d-6gpbp existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` OOMKilled, exit 137, fim 2026-12-24 19:56:04
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 7x em Pod/oomkill-7df4bd888d-6gpbp, último em 2026-12-24 19:57:22
- Log de `app`: vazio
- Log da execução anterior de `app`: vazio

### Fatos principais

- 2026-12-24 19:56:04: container app: último término OOMKilled, exit 137; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-24 19:56:04: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:56:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:57:22: Pod/oomkill-7df4bd888d-6gpbp: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-6gpbp, container app

O container app foi morto por usar mais memória que o limite (64Mi), há 1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T22:56:04Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-6gpbp --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-6gpbp -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, fim 2026-12-24 19:56:04 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:04 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:04 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-qnjc4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-84mll | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-9l2r5 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-6gpbp | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jt9kp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/migration-t5jd2 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-bqmfm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-pt784 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:43 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | pod criado |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-6gpbp to triagem-worker |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6gpbp |
| 2026-12-24 19:53:13 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.598s (4.598s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 19:56:04 | container/app | execução anterior iniciou |
| 2026-12-24 19:56:04 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-24 19:56:04 |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:14) |
| 2026-12-24 19:57:22 | Pod/oomkill-7df4bd888d-6gpbp | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c) (7x, primeiro em 2026-12-24 19:53:15) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
