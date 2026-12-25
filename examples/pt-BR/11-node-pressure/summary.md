# Evidências: node triagem-worker3

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 09:38:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.1

## O que foi observado

- Condições do nó: MemoryPressure=True, DiskPressure=False, PIDPressure=False, Ready=True
- Unschedulable (cordon): false
- Taints: triagem-lab/pressure=true:NoSchedule, node.kubernetes.io/memory-pressure:NoSchedule
- Pods no nó: 3 (Failed 1, Running 2); com restarts: 0
- Eventos Warning: EvictionThresholdMet 25x em Node/triagem-worker3, último em 2026-12-25 09:37:44

### Fatos principais

- 2026-12-25 09:33:44: nó triagem-worker3: condição MemoryPressure=True (KubeletHasInsufficientMemory)
- 2026-12-25 09:37:44: Node/triagem-worker3: EvictionThresholdMet 25x; última mensagem: Attempting to reclaim memory

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### NodeUnderPressure: Node/triagem-worker3

O nó triagem-worker3 informa MemoryPressure: a memória disponível está abaixo do limiar de eviction do kubelet, então o kubelet despeja pods (primeiro os que usam mais memória do que pedem, a partir da menor Priority) e rejeita pods BestEffort novos, e um taint afasta pods novos; provavelmente pods muito acima dos requests de memória, ou processos fora do Kubernetes.

Evidências:

- `evidence.json` `/node/conditions/0/type`: `MemoryPressure`
- `evidence.json` `/node/conditions/0/status`: `True`
- `evidence.json` `/node/conditions/0/message`: `kubelet has insufficient memory available`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/memory-pressure:NoSchedule`
- `evidence.json` `/node/allocatable/memory`: `64Mi`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as condições do nó, os eventos de eviction e os recursos alocados: `kubectl describe node triagem-worker3`
- veja quais pods usam mais memória e compare com os requests deles: `kubectl top pods -A --sort-by=memory`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker3`
- compare com os limiares de eviction do kubelet (evictionHard na configuração dele): um limiar alto demais também causa isso

## Nó triagem-worker3

- Taints: triagem-lab/pressure=true:NoSchedule, node.kubernetes.io/memory-pressure:NoSchedule

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | True | KubeletHasInsufficientMemory | 2026-12-25 09:33:44 | kubelet has insufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:45 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 100m | 2.5% | 0 | 0.0% |
| memory | 64 Mi | 50 Mi | 78.1% | 0 | 0.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 2 | 1.8% | - | - |

### Pods do nó (por restarts)

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| kube-system/kindnet-hnthl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-8fpw5 | Running | 1/1 | 0 | - | 0 |
| triagem-lab/pressure | Failed | 0/1 | 0 | Evicted | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 09:33:33 | Node/triagem-worker3 | [Normal] Starting: Starting kubelet. |
| 2026-12-25 09:33:33 | Node/triagem-worker3 | [Normal] NodeAllocatableEnforced: Updated Node Allocatable limit across pods |
| 2026-12-25 09:33:34 | Node/triagem-worker3 | [Normal] NodeHasSufficientMemory: Node triagem-worker3 status is now: NodeHasSufficientMemory (3x, primeiro em 2026-12-25 09:33:33) |
| 2026-12-25 09:33:34 | Node/triagem-worker3 | [Normal] NodeHasNoDiskPressure: Node triagem-worker3 status is now: NodeHasNoDiskPressure (3x, primeiro em 2026-12-25 09:33:33) |
| 2026-12-25 09:33:34 | Node/triagem-worker3 | [Normal] NodeHasSufficientPID: Node triagem-worker3 status is now: NodeHasSufficientPID (3x, primeiro em 2026-12-25 09:33:33) |
| 2026-12-25 09:33:34 | Node/triagem-worker3 | [Normal] RegisteredNode: Node triagem-worker3 event: Registered Node triagem-worker3 in Controller |
| 2026-12-25 09:33:35 | Node/triagem-worker3 | [Normal] Starting:  |
| 2026-12-25 09:33:44 | Node/triagem-worker3 | [Normal] NodeHasInsufficientMemory: Node triagem-worker3 status is now: NodeHasInsufficientMemory (5x, primeiro em 2026-12-25 09:33:44) |
| 2026-12-25 09:33:45 | Node/triagem-worker3 | [Normal] NodeReady: Node triagem-worker3 status is now: NodeReady |
| 2026-12-25 09:37:44 | Node/triagem-worker3 | [Warning] EvictionThresholdMet: Attempting to reclaim memory (25x, primeiro em 2026-12-25 09:33:43) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
