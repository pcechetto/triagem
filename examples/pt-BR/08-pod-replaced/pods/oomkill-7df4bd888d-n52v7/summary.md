# Evidências: pod triagem-lab/oomkill-7df4bd888d-n52v7

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 15:12:56
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-n52v7, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-n52v7 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-n52v7 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-18 15:12:54: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-18 15:12:55: container app terminado: OOMKilled, exit 137
- 2026-12-18 15:12:56: condição Ready=False (ContainersNotReady)
- 2026-12-18 15:12:56: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 15:12:56: Pod/oomkill-7df4bd888d-n52v7: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-n52v7_triagem-lab(53164aa6-c438-4db4-8c57-61b8c0e07880)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-18 15:12:49
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-18 15:08:42, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-18 15:12:55 | false | 1 | OOMKilled, exit 137, fim 2026-12-18 15:12:54 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 15:12:49 |  |
| Initialized | True |  | 2026-12-18 15:12:49 |  |
| Ready | False | ContainersNotReady | 2026-12-18 15:12:56 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 15:12:56 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 15:12:49 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 15:07:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 15:07:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 15:07:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 15:08:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-n6qj4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hzr5p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-n52v7 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-k2b2k | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-dvs4j | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 15:07:55 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-18 15:07:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 15:08:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 15:08:42 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-r7pbd |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | pod criado |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-n52v7 to triagem-worker2 |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 15:12:49 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-n52v7 |
| 2026-12-18 15:12:54 | container/app | execução anterior iniciou |
| 2026-12-18 15:12:54 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-18 15:12:54 |
| 2026-12-18 15:12:54 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.486s (4.486s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 15:12:55 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-18 15:12:55 |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Created: Container created (2x, primeiro em 2026-12-18 15:12:54) |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Started: Container started (2x, primeiro em 2026-12-18 15:12:54) |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-18 15:12:56 | Pod/oomkill-7df4bd888d-n52v7 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-n52v7_triagem-lab(53164aa6-c438-4db4-8c57-61b8c0e07880) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://32f66fab7e0f9da78555428fc948c1c99042d813c5101481df61ef223197e5b4
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
