# Evidências: pod triagem-lab/oomkill-7df4bd888d-np86q

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:48:25
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` terminated: OOMKilled, exit 137, fim 2026-12-26 17:48:23)
- Restarts: 1
- Último término: `app` OOMKilled, exit 137, fim 2026-12-26 17:48:22
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 1x em Pod/oomkill-7df4bd888d-np86q, último em 2026-12-26 17:48:24
- Log de `app`: vazio
- Log da execução anterior de `app`: não foi possível ler

### Fatos principais

- 2026-12-26 17:48:22: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-26 17:48:23: container app terminado: OOMKilled, exit 137
- 2026-12-26 17:48:24: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:48:24: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:48:24: Pod/oomkill-7df4bd888d-np86q: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-np86q_triagem-lab(e4244d15-965e-4929-a72d-1012a0e828bf)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-np86q, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T20:48:22Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-np86q --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-np86q -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 17:48:22
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-26 17:45:21, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-26 17:48:23 | false | 1 | OOMKilled, exit 137, fim 2026-12-26 17:48:22 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:48:22 |  |
| Initialized | True |  | 2026-12-26 17:48:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:48:24 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:48:24 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:48:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 25 | 22.7% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/rollout-657959664b-bnsw4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/noprogram-595fddb85c-bvdr9 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-bjgs2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gtnp2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-ll45p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s8x5n | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-t24xx | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xglch | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-np86q | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-b88zv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-6sdhz | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-z6794 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-6gfvv | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-hxdjf | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xbbv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6zjlt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-75hqh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8kf9c | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n6dj4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pgr2t | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qmphg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qtjn6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zh7bj | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-j5fbw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-gkhrr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jptrd |
| 2026-12-26 17:48:22 | Pod/oomkill-7df4bd888d-np86q | pod criado |
| 2026-12-26 17:48:22 | container/app | execução anterior iniciou |
| 2026-12-26 17:48:22 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-26 17:48:22 |
| 2026-12-26 17:48:22 | Pod/oomkill-7df4bd888d-np86q | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-np86q to triagem-worker |
| 2026-12-26 17:48:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-np86q |
| 2026-12-26 17:48:23 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-26 17:48:23 |
| 2026-12-26 17:48:23 | Pod/oomkill-7df4bd888d-np86q | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-26 17:48:22) |
| 2026-12-26 17:48:23 | Pod/oomkill-7df4bd888d-np86q | [Normal] Created: Container created (2x, primeiro em 2026-12-26 17:48:22) |
| 2026-12-26 17:48:23 | Pod/oomkill-7df4bd888d-np86q | [Normal] Started: Container started (2x, primeiro em 2026-12-26 17:48:22) |
| 2026-12-26 17:48:24 | Pod/oomkill-7df4bd888d-np86q | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-np86q_triagem-lab(e4244d15-965e-4929-a72d-1012a0e828bf) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- log anterior do container app indisponível: unable to retrieve container logs for containerd://cebb78f7ae0f06c1d27367df91fee28b7a05c8388acd67184f1fb992f22b4c66

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
