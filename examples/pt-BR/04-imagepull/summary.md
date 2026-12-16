# Evidências: pod triagem-lab/imagepull-754b865557-qzflp

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-6-g0feff32-dirty
- Alvo recebido: `triagem-lab/imagepull-754b865557-qzflp`, resolvido como Pod triagem-lab/imagepull-754b865557-qzflp
  - Pod triagem-lab/imagepull-754b865557-qzflp existe

## Fatos principais

- container web em waiting: ErrImagePull
- 2026-12-16 12:41:38: condição Ready=False (ContainersNotReady)
- 2026-12-16 12:41:38: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:50: Pod/imagepull-754b865557-qzflp: Failed 3x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 12:41:38
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-754b865557 (revisão 1, criado em 2026-12-16 12:41:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ErrImagePull) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:tag-inexistente-0000`
  - sem probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: nunca iniciou (ErrImagePull); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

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
| triagem-lab/oomkill-6bfff64ccd-cpztk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/imagepull-754b865557-qzflp | pod criado |
| 2026-12-16 12:41:38 | Pod/imagepull-754b865557-qzflp | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-754b865557-qzflp to triagem-worker2 |
| 2026-12-16 12:41:38 | ReplicaSet/imagepull-754b865557 | [Normal] SuccessfulCreate: Created pod: imagepull-754b865557-qzflp |
| 2026-12-16 12:41:39 | Pod/imagepull-754b865557-qzflp | [Normal] Pulling: Pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Failed to pull image "nginx:tag-inexistente-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:tag-inexistente-0000": failed to resolve reference "docker.io/library/nginx:tag-inexistente-0000": docker.io/library/nginx:tag-inexistente-0000: not found |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Error: ErrImagePull |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Error: ImagePullBackOff |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
