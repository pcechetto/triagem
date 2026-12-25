# Evidências: pod triagem-lab/pressure

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 09:38:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.1
- Alvo recebido: `triagem-lab/pressure`, resolvido como Pod triagem-lab/pressure
  - Pod triagem-lab/pressure existe

## O que foi observado

- Fase: Failed (Evicted), no nó triagem-worker3
- Containers prontos: 0/1 (`app` unknown)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod: o Kubernetes não informou nenhuma
- Eventos Warning: Evicted 1x em Pod/pressure, último em 2026-12-25 09:33:50; EvictionThresholdMet 25x em Node/triagem-worker3, último em 2026-12-25 09:37:44
- Log de `app`: nunca iniciou (sem status); sem logs

### Fatos principais

- pod na fase Failed com motivo Evicted: Pod was rejected: The node had condition: [MemoryPressure].
- 2026-12-25 09:33:44: nó triagem-worker3: condição MemoryPressure=True (KubeletHasInsufficientMemory)
- 2026-12-25 09:37:44: Node/triagem-worker3: EvictionThresholdMet 25x; última mensagem: Attempting to reclaim memory
- 2026-12-25 09:33:50: Pod/pressure: Evicted 1x; última mensagem: The node had condition: [MemoryPressure].

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodEvicted: Pod/pressure

O kubelet do nó triagem-worker3 rejeitou o pod na chegada porque o nó estava com a condição MemoryPressure, então o pod nunca iniciou.

Evidências:

- `evidence.json` `/pod/reason`: `Evicted`
- `evidence.json` `/pod/message`: `Pod was rejected: The node had condition: [MemoryPressure].`
- `evidence.json` `/pod/nodeName`: `triagem-worker3`
- `evidence.json` `/node/conditions/0/type`: `MemoryPressure`
- `evidence.json` `/node/conditions/0/status`: `True`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as condições do nó, os eventos de eviction e os recursos alocados: `kubectl describe node triagem-worker3`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker3`
- compare com os limiares de eviction do kubelet (evictionHard na configuração dele): um limiar alto demais também causa isso
- um pod sem controlador não é recriado depois de uma eviction: é preciso criá-lo de novo

## Pod

- Fase: Failed (Evicted)
- Containers prontos: 0/1
- Nó: triagem-worker3
- QoS: BestEffort
- Criado em: 2026-12-25 09:33:50
- Mensagem: Pod was rejected: The node had condition: [MemoryPressure]. 

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | - | - |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (sem status); sem logs

## Nó do pod: triagem-worker3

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

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| kube-system/kindnet-hnthl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-8fpw5 | Running | 1/1 | 0 | - | 0 |
| triagem-lab/pressure | Failed | 0/1 | 0 | Evicted | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 09:33:33 | Node/triagem-worker3 | [Normal] Starting: Starting kubelet. |
| 2026-12-25 09:33:35 | Node/triagem-worker3 | [Normal] Starting:  |
| 2026-12-25 09:33:44 | Node/triagem-worker3 | [Normal] NodeHasInsufficientMemory: Node triagem-worker3 status is now: NodeHasInsufficientMemory (5x, primeiro em 2026-12-25 09:33:44) |
| 2026-12-25 09:33:45 | Node/triagem-worker3 | [Normal] NodeReady: Node triagem-worker3 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/pressure | pod criado |
| 2026-12-25 09:33:50 | Pod/pressure | [Warning] Evicted: The node had condition: [MemoryPressure].  |
| 2026-12-25 09:37:44 | Node/triagem-worker3 | [Warning] EvictionThresholdMet: Attempting to reclaim memory (25x, primeiro em 2026-12-25 09:33:43) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
