# Evidências: pod triagem-lab/imagepull-754b865557-lrs5v

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3
- Alvo recebido: `triagem-lab/imagepull-754b865557-lrs5v`, resolvido como Pod triagem-lab/imagepull-754b865557-lrs5v
  - Pod triagem-lab/imagepull-754b865557-lrs5v existe

## Fatos principais

- container web em waiting: ImagePullBackOff
- 2026-12-15 10:11:22: condição Ready=False (ContainersNotReady)
- 2026-12-15 10:11:22: condição ContainersReady=False (ContainersNotReady)
- 2026-12-15 10:11:45: Pod/imagepull-754b865557-lrs5v: Failed 5x; última mensagem: Error: ErrImagePull

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-15 10:11:22
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-754b865557 (revisão 1, criado em 2026-12-15 10:11:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ImagePullBackOff) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:tag-inexistente-0000`
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: nunca iniciou (ImagePullBackOff); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-15 10:11:22 |  |
| Initialized | True |  | 2026-12-15 10:11:22 |  |
| Ready | False | ContainersNotReady | 2026-12-15 10:11:22 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-15 10:11:22 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-15 10:11:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-15 10:11:05 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-15 10:11:05 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-15 10:11:05 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-15 10:11:18 | kubelet is posting ready status |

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
| triagem-lab/crashloop-77bb5f6585-sbchn | Running | 0/1 | 2 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-5jvfr | Running | 1/1 | 2 | Completed | 16 Mi |
| kube-system/kindnet-v9pzx | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-hn56h | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-lrs5v | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-15 10:11:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-15 10:11:22 | Pod/imagepull-754b865557-lrs5v | pod criado |
| 2026-12-15 10:11:22 | Pod/imagepull-754b865557-lrs5v | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-754b865557-lrs5v to triagem-worker |
| 2026-12-15 10:11:22 | ReplicaSet/imagepull-754b865557 | [Normal] SuccessfulCreate: Created pod: imagepull-754b865557-lrs5v |
| 2026-12-15 10:11:29 | Pod/imagepull-754b865557-lrs5v | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" |
| 2026-12-15 10:11:29 | Pod/imagepull-754b865557-lrs5v | [Warning] Failed: Error: ImagePullBackOff |
| 2026-12-15 10:11:44 | Pod/imagepull-754b865557-lrs5v | [Normal] Pulling: Pulling image "nginx:tag-inexistente-0000" (2x, primeiro em 2026-12-15 10:11:22) |
| 2026-12-15 10:11:45 | Pod/imagepull-754b865557-lrs5v | [Warning] Failed: Failed to pull image "nginx:tag-inexistente-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:tag-inexistente-0000": failed to resolve reference "docker.io/library/nginx:tag-inexistente-0000": docker.io/library/nginx:tag-inexistente-0000: not found (2x, primeiro em 2026-12-15 10:11:28) |
| 2026-12-15 10:11:45 | Pod/imagepull-754b865557-lrs5v | [Warning] Failed: Error: ErrImagePull (2x, primeiro em 2026-12-15 10:11:28) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
