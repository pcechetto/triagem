# Evidências: pod triagem-lab/imagepull-949f7965b-cdpt8

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-16-gcd2e5a5-dirty
- Alvo recebido: `triagem-lab/imagepull-949f7965b-cdpt8`, resolvido como Pod triagem-lab/imagepull-949f7965b-cdpt8
  - Pod triagem-lab/imagepull-949f7965b-cdpt8 existe

## Fatos principais

- container web em waiting: ImagePullBackOff
- 2026-12-16 13:39:44: condição Ready=False (ContainersNotReady)
- 2026-12-16 13:39:44: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:45:07: Pod/imagepull-949f7965b-cdpt8: Failed 31x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 13:39:44
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-949f7965b (revisão 1, criado em 2026-12-16 13:39:44, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-16 13:39:44 |  |
| Initialized | True |  | 2026-12-16 13:39:44 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:39:44 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:39:44 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 13:39:44 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:40 | kubelet is posting ready status |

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
| triagem-lab/oomkill-7df4bd888d-wcng8 | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-7tcbp | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-4rnnq | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-cdpt8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-42rk7 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:30 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 13:39:40 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 13:39:44 | Pod/imagepull-949f7965b-cdpt8 | pod criado |
| 2026-12-16 13:39:44 | Pod/imagepull-949f7965b-cdpt8 | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-cdpt8 to triagem-worker2 |
| 2026-12-16 13:39:44 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-cdpt8 |
| 2026-12-16 13:42:58 | Pod/imagepull-949f7965b-cdpt8 | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, primeiro em 2026-12-16 13:39:44) |
| 2026-12-16 13:42:59 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, primeiro em 2026-12-16 13:39:54) |
| 2026-12-16 13:42:59 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Error: ErrImagePull (5x, primeiro em 2026-12-16 13:39:54) |
| 2026-12-16 13:45:07 | Pod/imagepull-949f7965b-cdpt8 | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (21x, primeiro em 2026-12-16 13:39:54) |
| 2026-12-16 13:45:07 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Error: ImagePullBackOff (21x, primeiro em 2026-12-16 13:39:54) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
