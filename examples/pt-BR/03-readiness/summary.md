# Evidências: pod triagem-lab/readiness-855686655b-wtvnw

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:07:59
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `triagem-lab/readiness-855686655b-wtvnw`, resolvido como Pod triagem-lab/readiness-855686655b-wtvnw
  - Pod triagem-lab/readiness-855686655b-wtvnw existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 1/2 (`sidecar` running desde 2026-12-26 13:05:26)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 25x em Pod/readiness-855686655b-wtvnw, último em 2026-12-26 13:07:18
- Log de `web`: 19 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log de `sidecar`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 13:05:08: condição Ready=False (ContainersNotReady)
- 2026-12-26 13:05:08: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:07:18: Pod/readiness-855686655b-wtvnw: Unhealthy 25x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-wtvnw, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então os Services que selecionam o pod não mandam tráfego para ele, a menos que usem publishNotReadyAddresses: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/12/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/12/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-wtvnw`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-wtvnw -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 13:05:08
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-26 13:05:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-26 13:05:18 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-26 13:05:26 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | True |  | 2026-12-26 13:05:08 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:05:08 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:05:08 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-26 13:05:08 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:08 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bkgtz | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-cspr4 | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-pc5q9 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-hxbm9 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-hsvvv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-j7kqx | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-wtvnw | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-8vhxs | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-hlps2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:04:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 13:05:08 | Pod/readiness-855686655b-wtvnw | pod criado |
| 2026-12-26 13:05:08 | Pod/readiness-855686655b-wtvnw | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-wtvnw to triagem-worker |
| 2026-12-26 13:05:08 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-wtvnw |
| 2026-12-26 13:05:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 13:05:09 | Pod/readiness-855686655b-wtvnw | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 13:05:18 | container/web | execução atual iniciou |
| 2026-12-26 13:05:18 | Pod/readiness-855686655b-wtvnw | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.018s (9.659s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 13:05:18 | Pod/readiness-855686655b-wtvnw | [Normal] Created: Container created |
| 2026-12-26 13:05:18 | Pod/readiness-855686655b-wtvnw | [Normal] Started: Container started |
| 2026-12-26 13:05:18 | Pod/readiness-855686655b-wtvnw | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 13:05:26 | container/sidecar | execução atual iniciou |
| 2026-12-26 13:05:26 | Pod/readiness-855686655b-wtvnw | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.043s (7.623s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 13:05:26 | Pod/readiness-855686655b-wtvnw | [Normal] Created: Container created |
| 2026-12-26 13:05:26 | Pod/readiness-855686655b-wtvnw | [Normal] Started: Container started |
| 2026-12-26 13:07:18 | Pod/readiness-855686655b-wtvnw | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, primeiro em 2026-12-26 13:05:26) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-26T16:05:18.995419242Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-26T16:05:18.995434199Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-26T16:05:18.995869073Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-26T16:05:18.999506389Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-26T16:05:19.003755534Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-26T16:05:19.003841110Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-26T16:05:19.003887147Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-26T16:05:19.004780733Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-26T16:05:19.005188613Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-26T16:05:19.009367818Z 2026/12/26 16:05:19 [notice] 1#1: using the "epoll" event method
2026-12-26T16:05:19.009376359Z 2026/12/26 16:05:19 [notice] 1#1: nginx/1.27.5
2026-12-26T16:05:19.009378026Z 2026/12/26 16:05:19 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-26T16:05:19.009378692Z 2026/12/26 16:05:19 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T16:05:19.009379734Z 2026/12/26 16:05:19 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T16:05:19.009725744Z 2026/12/26 16:05:19 [notice] 1#1: start worker processes
2026-12-26T16:05:19.009728452Z 2026/12/26 16:05:19 [notice] 1#1: start worker process 37
2026-12-26T16:05:19.009728911Z 2026/12/26 16:05:19 [notice] 1#1: start worker process 38
2026-12-26T16:05:19.009729369Z 2026/12/26 16:05:19 [notice] 1#1: start worker process 39
2026-12-26T16:05:19.009729786Z 2026/12/26 16:05:19 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-26T16:05:26.652673810Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
