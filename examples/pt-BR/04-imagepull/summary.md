# Evidências: pod triagem-lab/imagepull-949f7965b-4rzb8

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 22:58:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0-dirty
- Alvo recebido: `triagem-lab/imagepull-949f7965b-4rzb8`, resolvido como Pod triagem-lab/imagepull-949f7965b-4rzb8
  - Pod triagem-lab/imagepull-949f7965b-4rzb8 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ImagePullFailing: Pod/imagepull-949f7965b-4rzb8, container web

O registry não tem a imagem nginx:no-such-tag-0000 do container web: provavelmente a tag ou o nome está errado.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/5/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Próximos passos (os comandos só leem):

- confira se a tag existe no registry, por exemplo: `docker manifest inspect nginx:no-such-tag-0000`
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Fatos principais

- container web em waiting: ImagePullBackOff
- 2026-12-16 22:54:40: condição Ready=False (ContainersNotReady)
- 2026-12-16 22:54:40: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:56: Pod/imagepull-949f7965b-4rzb8: Failed 25x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 22:54:40
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-949f7965b (revisão 1, criado em 2026-12-16 22:54:40, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:40 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:54:40 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:54:40 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 22:54:40 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-pdzjn | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5fnlm | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-htltz | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-mmffj | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-4rzb8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 22:54:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 22:54:40 | Pod/imagepull-949f7965b-4rzb8 | pod criado |
| 2026-12-16 22:54:40 | Pod/imagepull-949f7965b-4rzb8 | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-4rzb8 to triagem-worker |
| 2026-12-16 22:54:40 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-4rzb8 |
| 2026-12-16 22:57:45 | Pod/imagepull-949f7965b-4rzb8 | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, primeiro em 2026-12-16 22:54:40) |
| 2026-12-16 22:57:46 | Pod/imagepull-949f7965b-4rzb8 | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, primeiro em 2026-12-16 22:54:46) |
| 2026-12-16 22:57:46 | Pod/imagepull-949f7965b-4rzb8 | [Warning] Failed: Error: ErrImagePull (5x, primeiro em 2026-12-16 22:54:46) |
| 2026-12-16 22:58:56 | Pod/imagepull-949f7965b-4rzb8 | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (15x, primeiro em 2026-12-16 22:54:47) |
| 2026-12-16 22:58:56 | Pod/imagepull-949f7965b-4rzb8 | [Warning] Failed: Error: ImagePullBackOff (15x, primeiro em 2026-12-16 22:54:47) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
