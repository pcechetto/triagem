# Evidências: pod triagem-lab/imagepull-754b865557-rkwvw

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:30:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 025092c-dirty
- Alvo recebido: `triagem-lab/imagepull-754b865557-rkwvw`, resolvido como Pod triagem-lab/imagepull-754b865557-rkwvw
  - Pod triagem-lab/imagepull-754b865557-rkwvw existe

## Fatos principais

- container web em waiting: ImagePullBackOff
- 2026-12-14 20:00:39: condição Ready=False (ContainersNotReady)
- 2026-12-14 20:00:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 21:25:59: Pod/imagepull-754b865557-rkwvw: Failed 375x; última mensagem: Error: ImagePullBackOff

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/imagepull (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-754b865557 (revisão 1, criado em 2026-12-14 20:00:39, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:40 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:35 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-ppvgk | Running | 0/1 | 10 | Error | 8 Mi |
| triagem-lab/oomkill-6bfff64ccd-64j7m | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 1 | Completed | 24 Mi |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | Pod/imagepull-754b865557-rkwvw | pod criado |
| 2026-12-14 21:25:59 | Pod/imagepull-754b865557-rkwvw | [Warning] Failed: Error: ImagePullBackOff (375x, primeiro em 2026-12-14 20:00:50) |
| 2026-12-14 21:30:45 | Pod/imagepull-754b865557-rkwvw | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" (396x, primeiro em 2026-12-14 20:00:50) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
