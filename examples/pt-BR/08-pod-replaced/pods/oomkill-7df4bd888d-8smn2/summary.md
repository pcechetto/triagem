# Evidências: pod triagem-lab/oomkill-7df4bd888d-8smn2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 11:27:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-8smn2, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-8smn2 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-8smn2 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-18 11:27:51: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-18 11:27:51: container app terminado: OOMKilled, exit 137
- 2026-12-18 11:27:52: condição Ready=False (ContainersNotReady)
- 2026-12-18 11:27:52: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:27:52: Pod/oomkill-7df4bd888d-8smn2: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-8smn2_triagem-lab(797cdc17-306f-4ab0-9875-8967836333d5)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-18 11:27:46
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-18 11:24:49, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-18 11:27:51 | false | 1 | OOMKilled, exit 137, fim 2026-12-18 11:27:51 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:27:46 |  |
| Initialized | True |  | 2026-12-18 11:27:46 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:27:52 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:27:52 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 11:27:46 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:24:33 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:24:33 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:24:33 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:24:45 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-wnhlk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-fpjbj | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-8smn2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-bmngm | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-6cd9z | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 11:24:35 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 11:24:45 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 11:24:49 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-tqkwm |
| 2026-12-18 11:27:46 | Pod/oomkill-7df4bd888d-8smn2 | pod criado |
| 2026-12-18 11:27:46 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-8smn2 to triagem-worker2 |
| 2026-12-18 11:27:46 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 11:27:46 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-8smn2 |
| 2026-12-18 11:27:50 | container/app | execução anterior iniciou |
| 2026-12-18 11:27:50 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.331s (4.331s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 11:27:51 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-18 11:27:51 |
| 2026-12-18 11:27:51 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-18 11:27:51 |
| 2026-12-18 11:27:51 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Created: Container created (2x, primeiro em 2026-12-18 11:27:50) |
| 2026-12-18 11:27:51 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Started: Container started (2x, primeiro em 2026-12-18 11:27:50) |
| 2026-12-18 11:27:51 | Pod/oomkill-7df4bd888d-8smn2 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-18 11:27:52 | Pod/oomkill-7df4bd888d-8smn2 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-8smn2_triagem-lab(797cdc17-306f-4ab0-9875-8967836333d5) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://62d3bbd9fa515d487ed1408670c90a13f08c7d88f379b053e1f0698f75935ce7
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
