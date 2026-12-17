# Evidências: pod triagem-lab/imagepull-949f7965b-k4skp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 18:35:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.3.0-1-g09a384e-dirty
- Alvo recebido: `triagem-lab/imagepull-949f7965b-k4skp`, resolvido como Pod triagem-lab/imagepull-949f7965b-k4skp
  - Pod triagem-lab/imagepull-949f7965b-k4skp existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ImagePullFailing: Pod/imagepull-949f7965b-k4skp, container web

O registry não tem a imagem nginx:no-such-tag-0000 do container web: provavelmente a tag ou o nome está errado.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/7/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Próximos passos (os comandos só leem):

- confira se a tag existe no registry, por exemplo: `docker manifest inspect nginx:no-such-tag-0000`
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Fatos principais

- container web em waiting: ImagePullBackOff
- 2026-12-16 18:28:12: condição Ready=False (ContainersNotReady)
- 2026-12-16 18:28:12: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:33:38: Pod/imagepull-949f7965b-k4skp: Failed 30x; última mensagem: Error: ImagePullBackOff
- 2026-12-16 18:28:04: Pod/imagepull-949f7965b-k4skp: FailedScheduling 1x; última mensagem: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 18:28:04
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-949f7965b (revisão 1, criado em 2026-12-16 18:28:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ImagePullBackOff) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:no-such-tag-0000`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (ImagePullBackOff); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:28:13 |  |
| Initialized | True |  | 2026-12-16 18:28:12 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:28:12 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:28:12 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 18:28:12 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 18:28:01 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 18:28:01 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 18:28:01 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 18:28:12 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-v6xd9 | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-7dgvw | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-swfqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-k4skp | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-xh6j5 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 18:28:00 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 18:28:02 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 18:28:04 | Pod/imagepull-949f7965b-k4skp | pod criado |
| 2026-12-16 18:28:04 | Pod/imagepull-949f7965b-k4skp | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:28:04 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-k4skp |
| 2026-12-16 18:28:12 | Pod/imagepull-949f7965b-k4skp | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-k4skp to triagem-worker |
| 2026-12-16 18:28:12 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 18:31:32 | Pod/imagepull-949f7965b-k4skp | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, primeiro em 2026-12-16 18:28:13) |
| 2026-12-16 18:31:34 | Pod/imagepull-949f7965b-k4skp | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, primeiro em 2026-12-16 18:28:27) |
| 2026-12-16 18:31:34 | Pod/imagepull-949f7965b-k4skp | [Warning] Failed: Error: ErrImagePull (5x, primeiro em 2026-12-16 18:28:27) |
| 2026-12-16 18:33:38 | Pod/imagepull-949f7965b-k4skp | [Warning] Failed: Error: ImagePullBackOff (20x, primeiro em 2026-12-16 18:28:27) |
| 2026-12-16 18:33:50 | Pod/imagepull-949f7965b-k4skp | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (21x, primeiro em 2026-12-16 18:28:27) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
