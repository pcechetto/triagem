# Evidências: pod triagem-lab/oomkill-7df4bd888d-tfs22

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-20 21:23:34
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-tfs22, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-tfs22 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-tfs22 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-20 21:23:32: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-20 21:23:33: container app terminado: OOMKilled, exit 137
- 2026-12-20 21:23:34: condição Ready=False (ContainersNotReady)
- 2026-12-20 21:23:34: condição ContainersReady=False (ContainersNotReady)
- 2026-12-20 21:23:34: Pod/oomkill-7df4bd888d-tfs22: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-tfs22_triagem-lab(35c08f12-840e-4365-8991-c387e32864da)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-20 21:23:31
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-20 21:19:10, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-20 21:23:33 | false | 1 | OOMKilled, exit 137, fim 2026-12-20 21:23:32 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-20 21:23:32 |  |
| Initialized | True |  | 2026-12-20 21:23:31 |  |
| Ready | False | ContainersNotReady | 2026-12-20 21:23:34 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-20 21:23:34 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-20 21:23:31 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-20 21:18:52 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-20 21:18:52 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-20 21:18:52 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-20 21:19:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-tfs22 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs72h | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-xb2pk | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-cd6p9 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-vl6t6 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-20 21:18:55 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-20 21:19:05 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-20 21:19:10 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-xk6pk |
| 2026-12-20 21:23:31 | Pod/oomkill-7df4bd888d-tfs22 | pod criado |
| 2026-12-20 21:23:31 | Pod/oomkill-7df4bd888d-tfs22 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-tfs22 to triagem-worker2 |
| 2026-12-20 21:23:31 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-tfs22 |
| 2026-12-20 21:23:32 | container/app | execução anterior iniciou |
| 2026-12-20 21:23:32 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-20 21:23:32 |
| 2026-12-20 21:23:33 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-20 21:23:33 |
| 2026-12-20 21:23:33 | Pod/oomkill-7df4bd888d-tfs22 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-20 21:23:32) |
| 2026-12-20 21:23:33 | Pod/oomkill-7df4bd888d-tfs22 | [Normal] Created: Container created (2x, primeiro em 2026-12-20 21:23:32) |
| 2026-12-20 21:23:33 | Pod/oomkill-7df4bd888d-tfs22 | [Normal] Started: Container started (2x, primeiro em 2026-12-20 21:23:32) |
| 2026-12-20 21:23:34 | Pod/oomkill-7df4bd888d-tfs22 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-tfs22_triagem-lab(35c08f12-840e-4365-8991-c387e32864da) |

## Lacunas da coleta

- log anterior do container app indisponível: unable to retrieve container logs for containerd://cd201c089e3ed4ab5553effe0c2f04749be390ac60b64d77e407e0c1b8927bcb
- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
