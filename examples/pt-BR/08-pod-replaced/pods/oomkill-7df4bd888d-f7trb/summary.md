# Evidências: pod triagem-lab/oomkill-7df4bd888d-f7trb

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 1/1
- Restarts: 1
- Último término: `app` OOMKilled, exit 137, fim 2026-12-26 15:37:13
- Condições do pod em False: nenhuma
- Eventos Warning: nenhum na API no momento da coleta
- Log de `app`: vazio
- Log da execução anterior de `app`: vazio

### Fatos principais

- 2026-12-26 15:37:13: container app: último término OOMKilled, exit 137; 1 restart(s)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f7trb, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T18:37:13Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f7trb --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f7trb -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 1/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 15:37:09
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 1/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-26 15:34:24, réplicas prontas 1/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running desde 2026-12-26 15:37:14 | true | 1 | OOMKilled, exit 137, fim 2026-12-26 15:37:13 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:37:09 |  |
| Initialized | True |  | 2026-12-26 15:37:09 |  |
| Ready | True |  | 2026-12-26 15:37:14 |  |
| ContainersReady | True |  | 2026-12-26 15:37:14 |  |
| PodScheduled | True |  | 2026-12-26 15:37:09 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f7trb | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hpk9s |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | pod criado |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-f7trb to triagem-worker2 |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 15:37:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f7trb |
| 2026-12-26 15:37:13 | container/app | execução anterior iniciou |
| 2026-12-26 15:37:13 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-26 15:37:13 |
| 2026-12-26 15:37:13 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.189s (4.189s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 15:37:14 | container/app | execução atual iniciou |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Created: Container created (2x, primeiro em 2026-12-26 15:37:13) |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Started: Container started (2x, primeiro em 2026-12-26 15:37:13) |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
