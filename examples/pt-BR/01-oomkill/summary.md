# Evidências: pod triagem-lab/oomkill-7df4bd888d-mr9rh

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 22:58:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0-dirty
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-mr9rh`, resolvido como Pod triagem-lab/oomkill-7df4bd888d-mr9rh
  - Pod triagem-lab/oomkill-7df4bd888d-mr9rh existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-mr9rh, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-mr9rh --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-mr9rh -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-16 22:57:43: container app: último término OOMKilled, exit 137; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 22:57:43: condição Ready=False (ContainersNotReady)
- 2026-12-16 22:57:43: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:55: Pod/oomkill-7df4bd888d-mr9rh: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 22:54:39
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-16 22:54:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, fim 2026-12-16 22:57:43 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:39 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:57:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:57:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 22:54:39 |  |

## Nó do pod: triagem-worker2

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
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-mr9rh | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-vh9nt | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-k9pvf | Running | 1/1 | 0 | - | 0 |
| triagem-lab/readiness-855686655b-zzctc | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 22:54:13 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-16 22:54:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 22:54:39 | Pod/oomkill-7df4bd888d-mr9rh | pod criado |
| 2026-12-16 22:54:39 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-mr9rh to triagem-worker2 |
| 2026-12-16 22:54:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-mr9rh |
| 2026-12-16 22:54:40 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 22:54:49 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.411s (8.91s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 22:57:43 | container/app | execução anterior iniciou |
| 2026-12-16 22:57:43 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 22:57:43 |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Created: Container created (6x, primeiro em 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Started: Container started (6x, primeiro em 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 22:54:50) |
| 2026-12-16 22:58:55 | Pod/oomkill-7df4bd888d-mr9rh | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4) (6x, primeiro em 2026-12-16 22:54:51) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
