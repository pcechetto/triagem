# Evidências: pod triagem-lab/crashloop-7c6cd645cc-rxrr7

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `crashloop-7c6cd645cc-rxrr7`, resolvido como Pod triagem-lab/crashloop-7c6cd645cc-rxrr7
  - namespace triagem-lab encontrado buscando "crashloop-7c6cd645cc-rxrr7" em todos os namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-rxrr7 existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `app` Error, exit 1, fim 2026-12-26 23:29:05
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 11x em Pod/crashloop-7c6cd645cc-rxrr7, último em 2026-12-26 23:31:30
- Log de `app`: 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 23:29:05: container app: último término Error, exit 1; 6 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 23:29:05: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:29:05: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:31:30: Pod/crashloop-7c6cd645cc-rxrr7: BackOff 11x; última mensagem: Back-off restarting failed container app in pod crashloop-7c6cd645cc-rxrr7_triagem-lab(a2f287ee-1923-45e7-b5a2-8caf4c102e52)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-rxrr7, container app

O container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L4`: `2026-12-27T02:29:05.241157406Z error: DB_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-rxrr7 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-rxrr7`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 23:23:22
- Owner: Deployment/crashloop (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-7c6cd645cc (revisão 1, criado em 2026-12-26 23:23:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, fim 2026-12-26 23:29:05 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:29:05 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:29:05 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 314 Mi | 5.3% | 896 Mi | 15.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-ntdtc | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:22 | Pod/crashloop-7c6cd645cc-rxrr7 | pod criado |
| 2026-12-26 23:23:22 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-rxrr7 to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-rxrr7 |
| 2026-12-26 23:23:23 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:30 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.261s (7.824s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:29:05 | container/app | execução anterior iniciou |
| 2026-12-26 23:29:05 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-26 23:29:05 |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Created: Container created (7x, primeiro em 2026-12-26 23:23:30) |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Started: Container started (7x, primeiro em 2026-12-26 23:23:30) |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-26 23:23:31) |
| 2026-12-26 23:31:30 | Pod/crashloop-7c6cd645cc-rxrr7 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-rxrr7_triagem-lab(a2f287ee-1923-45e7-b5a2-8caf4c102e52) (11x, primeiro em 2026-12-26 23:23:32) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (260 bytes).

### app, execução anterior (previous)

4 linhas no total; abaixo as últimas 4 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (260 bytes).

````
2026-12-27T02:29:05.241103826Z starting application
2026-12-27T02:29:05.241116742Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-27T02:29:05.241118950Z Authorization: Bearer [MASKED]
2026-12-27T02:29:05.241157406Z error: DB_URL variable is missing
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
