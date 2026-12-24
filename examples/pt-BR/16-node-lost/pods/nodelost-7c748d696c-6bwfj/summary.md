# Evidências: pod triagem-lab/nodelost-7c748d696c-6bwfj

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 23:12:15
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### NodeNotReady: Node/triagem-worker2

O nó triagem-worker2 perdeu contato com o control plane há <1 min (Kubelet stopped posting node status): a máquina está desligada, o kubelet dela parou ou a rede entre os dois caiu; a fase e o estado dos containers dos pods dele são os últimos informados.

Evidências:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-24T02:12:10Z`
- `evidence.json` `/collectedAt`: `2026-12-24T02:12:15Z`
- `evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `evidence.json` `/events/12/message`: `Node triagem-worker2 status is now: NodeNotReady`

Próximos passos (os comandos só leem):

- veja se outros nós também não estão prontos, o que aponta para a rede ou o control plane, e não para esta máquina: `kubectl get nodes`
- veja as condições, os taints e os eventos do nó: `kubectl describe node triagem-worker2`
- confira se a máquina está ligada e, nela, o kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Fatos principais

- 2026-12-23 23:12:10: condição Ready=False (sem reason)
- 2026-12-23 23:12:10: nó triagem-worker2: condição Ready=Unknown (NodeStatusUnknown)
- 2026-12-23 23:12:10: Pod/nodelost-7c748d696c-6bwfj: NodeNotReady 1x; última mensagem: Node is not ready

## Pod

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

- Fase: Running
- Containers prontos: 2/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-23 23:11:14
- Owner: Deployment/nodelost (revisão 1, réplicas prontas 0/2, atualizadas 2) → ReplicaSet/nodelost-7c748d696c (revisão 1, criado em 2026-12-23 23:11:14, réplicas prontas 0/2) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running desde 2026-12-23 23:11:14 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running desde 2026-12-23 23:11:15 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
- **agent**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 23:11:14 |  |
| Initialized | True |  | 2026-12-23 23:11:14 |  |
| Ready | False |  | 2026-12-23 23:12:10 |  |
| ContainersReady | True |  | 2026-12-23 23:11:15 |  |
| PodScheduled | True |  | 2026-12-23 23:11:14 |  |

## Nó do pod: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-23 23:12:10 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-23 23:12:10 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-23 23:12:10 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-23 23:12:10 | Kubelet stopped posting node status. |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 225m | 5.6% | 0 | 0.0% |
| memory | 5.8 Gi | 178 Mi | 3.0% | 304 Mi | 5.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-g7jxt | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-qkzpm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7g7hf | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-8lfvf | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-mzthv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-zkd8k | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/nodelost-7c748d696c-6bwfj | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-l4q6f | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 23:07:53 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 23:08:03 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 23:11:14 | Pod/nodelost-7c748d696c-6bwfj | pod criado |
| 2026-12-23 23:11:14 | container/app | execução atual iniciou |
| 2026-12-23 23:11:14 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-6bwfj to triagem-worker2 |
| 2026-12-23 23:11:14 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-23 23:11:14 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Created: Container created |
| 2026-12-23 23:11:14 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-6bwfj |
| 2026-12-23 23:11:14 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-l4q6f |
| 2026-12-23 23:11:15 | container/agent | execução atual iniciou |
| 2026-12-23 23:11:15 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Started: Container started |
| 2026-12-23 23:11:15 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-23 23:11:15 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Created: Container created |
| 2026-12-23 23:11:15 | Pod/nodelost-7c748d696c-6bwfj | [Normal] Started: Container started |
| 2026-12-23 23:12:10 | Pod/nodelost-7c748d696c-6bwfj | [Warning] NodeNotReady: Node is not ready |
| 2026-12-23 23:12:10 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |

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
