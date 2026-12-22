# Evidências: pod triagem-lab/nodelost-7c748d696c-rv4jz

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:58:38
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### NodeNotReady: Node/triagem-worker2

O nó triagem-worker2 perdeu contato com o control plane há <1 min (Kubelet stopped posting node status): a máquina está desligada, o kubelet dela parou ou a rede entre os dois caiu; a fase e o estado dos containers dos pods dele são os últimos informados.

Evidências:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-22T03:58:28Z`
- `evidence.json` `/collectedAt`: `2026-12-22T03:58:38Z`
- `evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `evidence.json` `/events/13/message`: `Node triagem-worker2 status is now: NodeNotReady`

Próximos passos (os comandos só leem):

- veja se outros nós também não estão prontos, o que aponta para a rede ou o control plane, e não para esta máquina: `kubectl get nodes`
- veja as condições, os taints e os eventos do nó: `kubectl describe node triagem-worker2`
- confira se a máquina está ligada e, nela, o kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Fatos principais

- 2026-12-22 00:58:28: condição Ready=False (sem reason)
- 2026-12-22 00:58:28: nó triagem-worker2: condição Ready=Unknown (NodeStatusUnknown)
- 2026-12-22 00:58:28: Pod/nodelost-7c748d696c-rv4jz: NodeNotReady 1x; última mensagem: Node is not ready

## Pod

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

- Fase: Running
- Containers prontos: 2/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 00:57:43
- Owner: Deployment/nodelost (revisão 1, réplicas prontas 0/2, atualizadas 2) → ReplicaSet/nodelost-7c748d696c (revisão 1, criado em 2026-12-22 00:57:43, réplicas prontas 0/2) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running desde 2026-12-22 00:57:43 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running desde 2026-12-22 00:57:43 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
- **agent**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:57:43 |  |
| Initialized | True |  | 2026-12-22 00:57:43 |  |
| Ready | False |  | 2026-12-22 00:58:28 |  |
| ContainersReady | True |  | 2026-12-22 00:57:43 |  |
| PodScheduled | True |  | 2026-12-22 00:57:43 |  |

## Nó do pod: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-22 00:58:28 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-22 00:58:28 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-22 00:58:28 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-22 00:58:28 | Kubelet stopped posting node status. |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 432 Mi | 7.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 11 | 10.0% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-8bkhv | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-44k7n | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-v8bpv | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pcvzp | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/nodelost-7c748d696c-jbbh9 | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-rv4jz | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/readiness-855686655b-gqh84 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-8nc5r | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:40 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 00:50:01 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 00:51:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (6x, primeiro em 2026-12-22 00:18:50) |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | pod criado |
| 2026-12-22 00:57:43 | container/app | execução atual iniciou |
| 2026-12-22 00:57:43 | container/agent | execução atual iniciou |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-rv4jz to triagem-worker2 |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Created: Container created |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Started: Container started |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Created: Container created |
| 2026-12-22 00:57:43 | Pod/nodelost-7c748d696c-rv4jz | [Normal] Started: Container started |
| 2026-12-22 00:57:43 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-rv4jz |
| 2026-12-22 00:57:43 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-jbbh9 |
| 2026-12-22 00:58:28 | Pod/nodelost-7c748d696c-rv4jz | [Warning] NodeNotReady: Node is not ready |
| 2026-12-22 00:58:28 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (6x, primeiro em 2026-12-22 00:20:02) |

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
