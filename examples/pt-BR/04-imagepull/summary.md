# Evidências: pod triagem-lab/imagepull-949f7965b-6sdhz

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:47:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/imagepull-949f7965b-6sdhz`, resolvido como Pod triagem-lab/imagepull-949f7965b-6sdhz
  - Pod triagem-lab/imagepull-949f7965b-6sdhz existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (ImagePullBackOff))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 16x em Pod/imagepull-949f7965b-6sdhz, último em 2026-12-26 17:47:52
- Log de `web`: nunca iniciou (ImagePullBackOff); sem logs

### Fatos principais

- container web em waiting: ImagePullBackOff: Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = … led to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found
- 2026-12-26 17:45:21: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:45:21: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:47:52: Pod/imagepull-949f7965b-6sdhz: Failed 16x; última mensagem: Error: ImagePullBackOff

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ImagePullFailing: Pod/imagepull-949f7965b-6sdhz, container web

O registry não tem a imagem nginx:no-such-tag-0000 do container web: provavelmente a tag ou o nome está errado.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/5/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- confira se a tag existe no registry, por exemplo: `docker manifest inspect nginx:no-such-tag-0000`
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 17:45:21
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-949f7965b (revisão 1, criado em 2026-12-26 17:45:21, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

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
| triagem-lab/noprogram-595fddb85c-bvdr9 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-jptrd | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| triagem-lab/rollout-657959664b-bjgs2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bnsw4 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gtnp2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-ll45p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s8x5n | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-t24xx | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xglch | Running | 0/1 | 4 | Error | 8 Mi |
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
| 2026-12-26 17:45:21 | Pod/imagepull-949f7965b-6sdhz | pod criado |
| 2026-12-26 17:45:21 | Pod/imagepull-949f7965b-6sdhz | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-6sdhz to triagem-worker |
| 2026-12-26 17:45:21 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-6sdhz |
| 2026-12-26 17:47:13 | Pod/imagepull-949f7965b-6sdhz | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, primeiro em 2026-12-26 17:45:21) |
| 2026-12-26 17:47:14 | Pod/imagepull-949f7965b-6sdhz | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, primeiro em 2026-12-26 17:45:26) |
| 2026-12-26 17:47:14 | Pod/imagepull-949f7965b-6sdhz | [Warning] Failed: Error: ErrImagePull (4x, primeiro em 2026-12-26 17:45:26) |
| 2026-12-26 17:47:52 | Pod/imagepull-949f7965b-6sdhz | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (8x, primeiro em 2026-12-26 17:45:26) |
| 2026-12-26 17:47:52 | Pod/imagepull-949f7965b-6sdhz | [Warning] Failed: Error: ImagePullBackOff (8x, primeiro em 2026-12-26 17:45:26) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
