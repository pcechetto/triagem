# Evidências: pod triagem-lab/nodelost-7c748d696c-lcj9k

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:34:56
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.
- Fase: Running, no nó triagem-worker2
- Containers prontos: 2/2
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready
- Eventos Warning: NodeNotReady 1x em Pod/nodelost-7c748d696c-lcj9k, último em 2026-12-26 23:34:46
- Log de `app`: não foi possível ler
- Log de `agent`: não foi possível ler

### Fatos principais

- 2026-12-26 23:34:46: condição Ready=False (sem reason)
- 2026-12-26 23:34:46: nó triagem-worker2: condição Ready=Unknown (NodeStatusUnknown)
- 2026-12-26 23:34:46: Pod/nodelost-7c748d696c-lcj9k: NodeNotReady 1x; última mensagem: Node is not ready

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### NodeNotReady: Node/triagem-worker2

O nó triagem-worker2 perdeu contato com o control plane há <1 min (Kubelet stopped posting node status): provavelmente a máquina está desligada, o kubelet dela parou ou a rede entre os dois caiu; a fase e o estado dos containers dos pods dele são os últimos informados.

Evidências:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-27T02:34:46Z`
- `evidence.json` `/collectedAt`: `2026-12-27T02:34:56Z`
- `evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `evidence.json` `/events/14/message`: `Node triagem-worker2 status is now: NodeNotReady`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja se outros nós também não estão prontos, o que aponta para a rede ou o control plane, e não para esta máquina: `kubectl get nodes`
- veja as condições, os taints e os eventos do nó: `kubectl describe node triagem-worker2`
- confira se a máquina está ligada e, nela, o kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Pod

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

- Fase: Running
- Containers prontos: 2/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 23:33:55
- Owner: Deployment/nodelost (revisão 1, réplicas prontas 0/2, atualizadas 2) → ReplicaSet/nodelost-7c748d696c (revisão 1, criado em 2026-12-26 23:33:55, réplicas prontas 0/2) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running desde 2026-12-26 23:33:55 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running desde 2026-12-26 23:33:55 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
- **agent**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:33:55 |  |
| Initialized | True |  | 2026-12-26 23:33:55 |  |
| Ready | False |  | 2026-12-26 23:34:46 |  |
| ContainersReady | True |  | 2026-12-26 23:33:55 |  |
| PodScheduled | True |  | 2026-12-26 23:33:55 |  |

## Nó do pod: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-26 23:34:46 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-26 23:34:46 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-26 23:34:46 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-26 23:34:46 | Kubelet stopped posting node status. |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 330m | 8.3% | 0 | 0.0% |
| memory | 5.8 Gi | 322 Mi | 5.4% | 944 Mi | 16.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-2v26k | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-b2b9x | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bdvxx | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-cqpwr | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-mh65h | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tzdkv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 3 | OOMKilled | 32 Mi |
| kube-system/kindnet-rstbb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-ght5p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-vdc7r | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/nodelost-7c748d696c-dcbv6 | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-lcj9k | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/readiness-855686655b-nfltc | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-5kqvt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-5vvv8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6fq77 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6g6pc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-blgq7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dtmdc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftld6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n8twb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-v65qp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zbrlw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-4kdf5 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 23:33:11 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:33:21 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, primeiro em 2026-12-26 23:23:18) |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | pod criado |
| 2026-12-26 23:33:55 | container/app | execução atual iniciou |
| 2026-12-26 23:33:55 | container/agent | execução atual iniciou |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-lcj9k to triagem-worker2 |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Created: Container created |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Started: Container started |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Created: Container created |
| 2026-12-26 23:33:55 | Pod/nodelost-7c748d696c-lcj9k | [Normal] Started: Container started |
| 2026-12-26 23:33:55 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-lcj9k |
| 2026-12-26 23:33:55 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-dcbv6 |
| 2026-12-26 23:34:46 | Pod/nodelost-7c748d696c-lcj9k | [Warning] NodeNotReady: Node is not ready |
| 2026-12-26 23:34:46 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (3x, primeiro em 2026-12-26 23:28:55) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- logs deste pod indisponíveis: o nó triagem-worker2 perdeu contato com o control plane, e o kubelet dele não respondeu

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
- O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.
