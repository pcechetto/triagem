# Evidências: pod triagem-lab/migration-2hxzd

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 12:28:23
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.12.0-12-g94a8f86
- Alvo recebido: `triagem-lab/migration-2hxzd`, resolvido como Pod triagem-lab/migration-2hxzd
  - Pod triagem-lab/migration-2hxzd existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerExitedWithError: Pod/migration-2hxzd, container migrate

O container migrate de um pod do Job migration terminou com código 3 e não foi reiniciado, então o pod terminou como Failed; a última linha de erro do log dele é: ERROR: relation orders does not exist.

Evidências:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-24T15:24:17.044795940Z ERROR: relation orders does not exist`

Próximos passos (os comandos só leem):

- leia o log inteiro da última execução: `kubectl -n triagem-lab logs migration-2hxzd -c migrate`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod migration-2hxzd`
- o Job cria outro pod depois de uma falha, até o backoffLimit; veja se ele ainda tenta: `kubectl -n triagem-lab describe job migration`

## Fatos principais

- 2026-12-24 12:24:17: container migrate terminado: Error, exit 3
- 2026-12-24 12:24:18: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 12:24:17: condição Ready=False (PodFailed)
- 2026-12-24 12:24:17: condição ContainersReady=False (PodFailed)

## Pod

- Fase: Failed
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 12:24:16
- Owner: Job/migration → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, fim 2026-12-24 12:24:17 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **migrate**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 12:24:18 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-24 12:24:16 |  |
| Ready | False | PodFailed | 2026-12-24 12:24:17 |  |
| ContainersReady | False | PodFailed | 2026-12-24 12:24:17 |  |
| PodScheduled | True |  | 2026-12-24 12:24:16 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 12:11:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 12:11:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 12:11:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 12:11:49 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-skjjd | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6krcc | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-66wch | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kc8t9 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-2hxzd | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-mmzz2 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 12:11:39 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 12:11:49 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | pod criado |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Scheduled: Successfully assigned triagem-lab/migration-2hxzd to triagem-worker |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Created: Container created |
| 2026-12-24 12:24:17 | container/migrate | terminou: Error, exit 3, fim 2026-12-24 12:24:17 |
| 2026-12-24 12:24:17 | Pod/migration-2hxzd | [Normal] Started: Container started |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### migrate, execução atual

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/migrate.log` (124 bytes).

````
2026-12-24T15:24:17.044765065Z applying 0042_add_price
2026-12-24T15:24:17.044795940Z ERROR: relation orders does not exist
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
