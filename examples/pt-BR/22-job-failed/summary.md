# Evidências: pod triagem-lab/migration-jlmk4

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/migration-jlmk4`, resolvido como Pod triagem-lab/migration-jlmk4
  - Pod triagem-lab/migration-jlmk4 existe

## O que foi observado

- Fase: Failed, no nó triagem-worker2
- Containers prontos: 0/1 (`migrate` terminated: Error, exit 3, fim 2027-01-01 22:38:52)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (PodFailed), ContainersReady (PodFailed)
- Eventos Warning: BackoffLimitExceeded 1x em Job/migration, último em 2027-01-01 22:38:54
- Log de `migrate`: 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2027-01-01 22:38:52: container migrate terminado: Error, exit 3
- 2027-01-01 22:38:53: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2027-01-01 22:38:52: condição Ready=False (PodFailed)
- 2027-01-01 22:38:52: condição ContainersReady=False (PodFailed)
- 2027-01-01 22:38:54: Job/migration: BackoffLimitExceeded 1x; última mensagem: Job has reached the specified backoff limit

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerExitedWithError: Pod/migration-jlmk4, container migrate

O container migrate de um pod do Job migration terminou com código 3 e não foi reiniciado, então o pod terminou como Failed; a última linha de erro do log dele é: ERROR: relation orders does not exist.

Evidências:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2027-01-02T01:38:52.403748436Z ERROR: relation orders does not exist`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da última execução: `kubectl -n triagem-lab logs migration-jlmk4 -c migrate`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod migration-jlmk4`
- o Job cria outro pod depois de uma falha, até o backoffLimit; veja se ele ainda tenta: `kubectl -n triagem-lab describe job migration`

## Pod

- Fase: Failed
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2027-01-01 22:38:39
- Owner: Job/migration → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, fim 2027-01-01 22:38:52 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **migrate**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2027-01-01 22:38:53 | pod sandbox is not ready |
| Initialized | True |  | 2027-01-01 22:38:39 |  |
| Ready | False | PodFailed | 2027-01-01 22:38:52 |  |
| ContainersReady | False | PodFailed | 2027-01-01 22:38:52 |  |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-926br | Running | 1/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:39 | Pod/migration-jlmk4 | pod criado |
| 2027-01-01 22:38:39 | Pod/migration-jlmk4 | [Normal] Scheduled: Successfully assigned triagem-lab/migration-jlmk4 to triagem-worker2 |
| 2027-01-01 22:38:39 | Pod/migration-jlmk4 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2027-01-01 22:38:39 | Job/migration | [Normal] SuccessfulCreate: Created pod: migration-jlmk4 |
| 2027-01-01 22:38:52 | container/migrate | terminou: Error, exit 3, fim 2027-01-01 22:38:52 |
| 2027-01-01 22:38:52 | Pod/migration-jlmk4 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.396s (12.94s including waiting). Image size: 1906887 bytes. |
| 2027-01-01 22:38:52 | Pod/migration-jlmk4 | [Normal] Created: Container created |
| 2027-01-01 22:38:52 | Pod/migration-jlmk4 | [Normal] Started: Container started |
| 2027-01-01 22:38:54 | Job/migration | [Warning] BackoffLimitExceeded: Job has reached the specified backoff limit |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### migrate, execução atual

2 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/migrate.log` (124 bytes).

````
2027-01-02T01:38:52.403736646Z applying 0042_add_price
2027-01-02T01:38:52.403748436Z ERROR: relation orders does not exist
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
