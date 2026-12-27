# Evidências: pod triagem-lab/volume-waiting

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:34:56
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/volume-waiting`, resolvido como Pod triagem-lab/volume-waiting
  - Pod triagem-lab/volume-waiting existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedAttachVolume 1x em Pod/volume-waiting, último em 2026-12-26 23:33:55
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-26 23:33:55: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 23:33:55: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:33:55: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:33:55: Pod/volume-waiting: FailedAttachVolume 1x; última mensagem: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### VolumeNotMounting: Pod/volume-waiting

O pod não inicia e aguarda o volume triagem-held (PersistentVolumeClaim held) há 1 min: ele ainda está ligado ao nó triagem-worker2 pelo pod volume-holder, e esse nó perdeu contato com o control plane: o Kubernetes mantém o volume ali enquanto esse pod existir, porque não sabe se o nó ainda grava nele.

Evidências:

- `evidence.json` `/events/4/message`: `Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder`
- `evidence.json` `/events/4/count`: `1`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2026-12-27T02:33:55Z`
- `evidence.json` `/collectedAt`: `2026-12-27T02:34:56Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `evidence.json` `/pod/claims/0/volumeName`: `triagem-held`
- `evidence.json` `/pod/claims/0/heldBy/0/pod`: `volume-holder`
- `evidence.json` `/pod/claims/0/accessModes/0`: `ReadWriteOnce`
- `evidence.json` `/pod/claims/0/heldBy/0/node`: `triagem-worker2`
- `evidence.json` `/pod/claims/0/heldBy/0/nodeReady`: `Unknown`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as condições, os taints e os eventos do nó: `kubectl describe node triagem-worker2`
- antes de alguém forçar a remoção do pod volume-holder ou marcar o nó como fora de serviço, confirme que a máquina está desligada, ou dois nós podem gravar no mesmo volume
- depois que o pod que usava o volume é removido, o Kubernetes leva cerca de 6 minutos para soltá-lo de um nó sem contato
- veja a qual nó ele está ligado: `kubectl get volumeattachment`
- veja os volumes e os eventos do pod: `kubectl -n triagem-lab describe pod volume-waiting`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 23:33:55

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - logs: nunca iniciou (ContainerCreating); sem logs

### PersistentVolumeClaims

| Volume | Claim | Fase | StorageClass | Modos de acesso | Pedido | PersistentVolume |
|---|---|---|---|---|---|---|
| data | held | Bound | - | ReadWriteOnce | 1Gi | triagem-held |

- O volume triagem-held ainda está ligado ao nó triagem-worker2 (Ready=Unknown), pelo pod volume-holder (Pending)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 23:33:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 23:33:55 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:33:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:33:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:33:55 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 275m | 6.9% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 848 Mi | 14.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 7 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-waiting | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:33:55 | Pod/volume-waiting | pod criado |
| 2026-12-26 23:33:55 | Pod/volume-waiting | [Normal] Scheduled: Successfully assigned triagem-lab/volume-waiting to triagem-worker |
| 2026-12-26 23:33:55 | Pod/volume-waiting | [Warning] FailedAttachVolume: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
