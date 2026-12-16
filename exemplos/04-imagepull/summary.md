# Evidências: pod triagem-lab/imagepull-754b865557-hnzt7

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:03
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `triagem-lab/imagepull-754b865557-hnzt7`, resolvido como Pod triagem-lab/imagepull-754b865557-hnzt7
  - Pod triagem-lab/imagepull-754b865557-hnzt7 existe

## Fatos principais

- container web em waiting: ErrImagePull
- 2026-12-16 11:55:46: condição Ready=False (ContainersNotReady)
- 2026-12-16 11:55:46: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 11:55:48: Pod/imagepull-754b865557-hnzt7: Failed 3x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 11:55:46
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-754b865557 (revisão 1, criado em 2026-12-16 11:55:46, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ErrImagePull) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:tag-inexistente-0000`
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: nunca iniciou (ErrImagePull); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 11:55:46 |  |
| Initialized | True |  | 2026-12-16 11:55:46 |  |
| Ready | False | ContainersNotReady | 2026-12-16 11:55:46 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 11:55:46 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 11:55:46 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 11:52:29 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 11:52:29 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 11:52:29 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 11:52:40 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7f5857cbdf-2lcgx | Running | 1/1 | 1 | Completed | 16 Mi |
| kube-system/kindnet-wlzff | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-x9htq | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-hnzt7 | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-b7fnj | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 11:52:30 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 11:52:40 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 11:55:46 | Pod/imagepull-754b865557-hnzt7 | pod criado |
| 2026-12-16 11:55:46 | Pod/imagepull-754b865557-hnzt7 | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-754b865557-hnzt7 to triagem-worker |
| 2026-12-16 11:55:46 | Pod/imagepull-754b865557-hnzt7 | [Normal] Pulling: Pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 11:55:46 | ReplicaSet/imagepull-754b865557 | [Normal] SuccessfulCreate: Created pod: imagepull-754b865557-hnzt7 |
| 2026-12-16 11:55:47 | Pod/imagepull-754b865557-hnzt7 | [Warning] Failed: Failed to pull image "nginx:tag-inexistente-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:tag-inexistente-0000": failed to resolve reference "docker.io/library/nginx:tag-inexistente-0000": docker.io/library/nginx:tag-inexistente-0000: not found |
| 2026-12-16 11:55:47 | Pod/imagepull-754b865557-hnzt7 | [Warning] Failed: Error: ErrImagePull |
| 2026-12-16 11:55:48 | Pod/imagepull-754b865557-hnzt7 | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 11:55:48 | Pod/imagepull-754b865557-hnzt7 | [Warning] Failed: Error: ImagePullBackOff |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
