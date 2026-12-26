# Evidências: pod triagem-lab/migration-g8hq9

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:38:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/migration-g8hq9`, resolvido como Pod triagem-lab/migration-g8hq9
  - Pod triagem-lab/migration-g8hq9 existe

## O que foi observado

- Fase: Failed, no nó triagem-worker
- Containers prontos: 0/1 (`migrate` terminated: Error, exit 3, fim 2026-12-26 15:34:39)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (PodFailed), ContainersReady (PodFailed)
- Eventos Warning: BackoffLimitExceeded 1x em Job/migration, último em 2026-12-26 15:34:41
- Log de `migrate`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 15:34:39: container migrate terminado: Error, exit 3
- 2026-12-26 15:34:40: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 15:34:39: condição Ready=False (PodFailed)
- 2026-12-26 15:34:39: condição ContainersReady=False (PodFailed)
- 2026-12-26 15:34:41: Job/migration: BackoffLimitExceeded 1x; última mensagem: Job has reached the specified backoff limit

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerExitedWithError: Pod/migration-g8hq9, container migrate

O container migrate de um pod do Job migration terminou com código 3 e não foi reiniciado, então o pod terminou como Failed; a última linha de erro do log dele é: ERROR: relation orders does not exist.

Evidências:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-26T18:34:39.455661577Z ERROR: relation orders does not exist`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da última execução: `kubectl -n triagem-lab logs migration-g8hq9 -c migrate`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod migration-g8hq9`
- o Job cria outro pod depois de uma falha, até o backoffLimit; veja se ele ainda tenta: `kubectl -n triagem-lab describe job migration`

## Pod

- Fase: Failed
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 15:34:24
- Owner: Job/migration → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, fim 2026-12-26 15:34:39 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **migrate**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 15:34:40 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-26 15:34:24 |  |
| Ready | False | PodFailed | 2026-12-26 15:34:39 |  |
| ContainersReady | False | PodFailed | 2026-12-26 15:34:39 |  |
| PodScheduled | True |  | 2026-12-26 15:34:24 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-qr62z | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-dbj6v | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c8lhr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-g8hq9 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-w8sh8 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-9w8gp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-99n2w | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 15:34:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 15:34:24 | Pod/migration-g8hq9 | pod criado |
| 2026-12-26 15:34:24 | Pod/migration-g8hq9 | [Normal] Scheduled: Successfully assigned triagem-lab/migration-g8hq9 to triagem-worker |
| 2026-12-26 15:34:24 | Job/migration | [Normal] SuccessfulCreate: Created pod: migration-g8hq9 |
| 2026-12-26 15:34:25 | Pod/migration-g8hq9 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 15:34:39 | container/migrate | terminou: Error, exit 3, fim 2026-12-26 15:34:39 |
| 2026-12-26 15:34:39 | Pod/migration-g8hq9 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.261s (14.117s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 15:34:39 | Pod/migration-g8hq9 | [Normal] Created: Container created |
| 2026-12-26 15:34:39 | Pod/migration-g8hq9 | [Normal] Started: Container started |
| 2026-12-26 15:34:41 | Job/migration | [Warning] BackoffLimitExceeded: Job has reached the specified backoff limit |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### migrate, execução atual

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/migrate.log` (124 bytes).

````
2026-12-26T18:34:39.455640536Z applying 0042_add_price
2026-12-26T18:34:39.455661577Z ERROR: relation orders does not exist
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
