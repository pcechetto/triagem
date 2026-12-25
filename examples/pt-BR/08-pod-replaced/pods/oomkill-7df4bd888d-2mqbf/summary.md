# Evidências: pod triagem-lab/oomkill-7df4bd888d-2mqbf

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 09:38:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` terminated: OOMKilled, exit 137, fim 2026-12-25 09:38:34)
- Restarts: 1
- Último término: `app` OOMKilled, exit 137, fim 2026-12-25 09:38:34
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 1x em Pod/oomkill-7df4bd888d-2mqbf, último em 2026-12-25 09:38:35
- Log de `app`: vazio
- Log da execução anterior de `app`: não foi possível ler

### Fatos principais

- 2026-12-25 09:38:34: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-25 09:38:34: container app terminado: OOMKilled, exit 137
- 2026-12-25 09:38:35: condição Ready=False (ContainersNotReady)
- 2026-12-25 09:38:35: condição ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:38:35: Pod/oomkill-7df4bd888d-2mqbf: BackOff 1x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-2mqbf_triagem-lab(1b400dd2-9583-4da4-8eb4-ff3212243f2c)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-2mqbf, container app

O container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-25T12:38:34Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-2mqbf --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-2mqbf -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-25 09:38:28
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-7df4bd888d (revisão 1, criado em 2026-12-25 09:33:50, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, fim 2026-12-25 09:38:34 | false | 1 | OOMKilled, exit 137, fim 2026-12-25 09:38:34 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 09:38:29 |  |
| Initialized | True |  | 2026-12-25 09:38:28 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:38:35 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:38:35 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 09:38:28 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:46 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5s8m5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xnldk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5mvgs | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-vpgw6 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-2mqbf | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-klwkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-nf28b | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 09:33:36 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 09:33:46 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 09:33:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-z6c5b |
| 2026-12-25 09:38:28 | Pod/oomkill-7df4bd888d-2mqbf | pod criado |
| 2026-12-25 09:38:28 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-2mqbf to triagem-worker2 |
| 2026-12-25 09:38:28 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-2mqbf |
| 2026-12-25 09:38:29 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-25 09:38:33 | container/app | execução anterior iniciou |
| 2026-12-25 09:38:33 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.77s (4.77s including waiting). Image size: 18585591 bytes. |
| 2026-12-25 09:38:34 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-25 09:38:34 |
| 2026-12-25 09:38:34 | container/app | terminou: OOMKilled, exit 137, fim 2026-12-25 09:38:34 |
| 2026-12-25 09:38:34 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Created: Container created (2x, primeiro em 2026-12-25 09:38:33) |
| 2026-12-25 09:38:34 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Started: Container started (2x, primeiro em 2026-12-25 09:38:33) |
| 2026-12-25 09:38:34 | Pod/oomkill-7df4bd888d-2mqbf | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-25 09:38:35 | Pod/oomkill-7df4bd888d-2mqbf | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-2mqbf_triagem-lab(1b400dd2-9583-4da4-8eb4-ff3212243f2c) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- log anterior do container app indisponível: unable to retrieve container logs for containerd://17a405a68ec6d6d5f55c440f1af98a3aaa0fc0bc56427fe668676ca697e276d2

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
