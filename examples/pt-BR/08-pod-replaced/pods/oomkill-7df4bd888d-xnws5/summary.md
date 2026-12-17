# Evidências: pod triagem-lab/oomkill-7df4bd888d-xnws5

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 18:35:42
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-xnws5, container app

O container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-xnws5 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-xnws5 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-16 18:35:40: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 18:35:41: container app terminado: OOMKilled, exit 137
- 2026-12-16 18:35:42: condição Ready=False (ContainersNotReady)
- 2026-12-16 18:35:42: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:35:42: Pod/oomkill-7df4bd888d-xnws5: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-xnws5_triagem-lab(5589c1f8-f948-4df1-8b49-3545d5eb5cb1)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 18:35:39
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-16 18:28:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-16 18:35:41 | false | 1 | OOMKilled, exit 137, fim 2026-12-16 18:35:40 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:35:40 |  |
| Initialized | True |  | 2026-12-16 18:35:39 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:35:42 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:35:42 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 18:35:39 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 18:28:01 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 18:28:01 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 18:28:01 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 18:28:12 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 82 Mi | 1.4% | 64 Mi | 1.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 3 | 2.7% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-xnws5 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-4dsrl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-qlgqz | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 18:28:02 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 18:28:04 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hscd4 |
| 2026-12-16 18:28:12 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 18:32:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-r94lq |
| 2026-12-16 18:35:39 | Pod/oomkill-7df4bd888d-xnws5 | pod criado |
| 2026-12-16 18:35:39 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-xnws5 to triagem-worker2 |
| 2026-12-16 18:35:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-xnws5 |
| 2026-12-16 18:35:40 | container/app | execução anterior iniciou |
| 2026-12-16 18:35:40 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 18:35:40 |
| 2026-12-16 18:35:41 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-16 18:35:41 |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-16 18:35:40) |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Created: Container created (2x, primeiro em 2026-12-16 18:35:40) |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Started: Container started (2x, primeiro em 2026-12-16 18:35:40) |
| 2026-12-16 18:35:42 | Pod/oomkill-7df4bd888d-xnws5 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-xnws5_triagem-lab(5589c1f8-f948-4df1-8b49-3545d5eb5cb1) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://5098d21bc18ed010c40ed34a45650b316bc0ca0ede53cd30367c655806eb87dc
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
