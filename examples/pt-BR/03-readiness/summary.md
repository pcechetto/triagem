# Evidências: pod triagem-lab/readiness-855686655b-2zcqq

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 11:20:55
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.0-dirty
- Alvo recebido: `triagem-lab/readiness-855686655b-2zcqq`, resolvido como Pod triagem-lab/readiness-855686655b-2zcqq
  - Pod triagem-lab/readiness-855686655b-2zcqq existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-2zcqq, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então o pod não recebe tráfego dos Services: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/12/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/12/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-2zcqq`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-2zcqq -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Fatos principais

- 2026-12-18 11:16:32: condição Ready=False (ContainersNotReady)
- 2026-12-18 11:16:32: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:18:35: Pod/readiness-855686655b-2zcqq: Unhealthy 25x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory 

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-18 11:16:32
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-18 11:16:32, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-18 11:16:37 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-18 11:16:46 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:16:32 |  |
| Initialized | True |  | 2026-12-18 11:16:32 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:16:32 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:16:32 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-18 11:16:32 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:16:17 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:16:17 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:16:17 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:16:30 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-br4p5 | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-pwcnl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-s6x9k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-zxxr6 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-2zcqq | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 11:16:20 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-18 11:16:30 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-18 11:16:32 | Pod/readiness-855686655b-2zcqq | pod criado |
| 2026-12-18 11:16:32 | Pod/readiness-855686655b-2zcqq | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-2zcqq to triagem-worker |
| 2026-12-18 11:16:32 | Pod/readiness-855686655b-2zcqq | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 11:16:32 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-2zcqq |
| 2026-12-18 11:16:37 | container/web | execução atual iniciou |
| 2026-12-18 11:16:37 | Pod/readiness-855686655b-2zcqq | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.888s (4.888s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 11:16:37 | Pod/readiness-855686655b-2zcqq | [Normal] Created: Container created |
| 2026-12-18 11:16:37 | Pod/readiness-855686655b-2zcqq | [Normal] Started: Container started |
| 2026-12-18 11:16:37 | Pod/readiness-855686655b-2zcqq | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-18 11:16:46 | container/sidecar | execução atual iniciou |
| 2026-12-18 11:16:46 | Pod/readiness-855686655b-2zcqq | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.476s (8.781s including waiting). Image size: 1906887 bytes. |
| 2026-12-18 11:16:46 | Pod/readiness-855686655b-2zcqq | [Normal] Created: Container created |
| 2026-12-18 11:16:46 | Pod/readiness-855686655b-2zcqq | [Normal] Started: Container started |
| 2026-12-18 11:18:35 | Pod/readiness-855686655b-2zcqq | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, primeiro em 2026-12-18 11:16:46) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-18T14:16:37.522607060Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-18T14:16:37.522619519Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-18T14:16:37.522909814Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-18T14:16:37.526469396Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-18T14:16:37.530997864Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-18T14:16:37.531170907Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-18T14:16:37.531251408Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-18T14:16:37.532142460Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-18T14:16:37.532566382Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-18T14:16:37.537547938Z 2026/12/18 14:16:37 [notice] 1#1: using the "epoll" event method
2026-12-18T14:16:37.537557230Z 2026/12/18 14:16:37 [notice] 1#1: nginx/1.27.5
2026-12-18T14:16:37.537558563Z 2026/12/18 14:16:37 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-18T14:16:37.537559105Z 2026/12/18 14:16:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-18T14:16:37.537559897Z 2026/12/18 14:16:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-18T14:16:37.537560313Z 2026/12/18 14:16:37 [notice] 1#1: start worker processes
2026-12-18T14:16:37.537560772Z 2026/12/18 14:16:37 [notice] 1#1: start worker process 37
2026-12-18T14:16:37.537561230Z 2026/12/18 14:16:37 [notice] 1#1: start worker process 38
2026-12-18T14:16:37.537561647Z 2026/12/18 14:16:37 [notice] 1#1: start worker process 39
2026-12-18T14:16:37.537562105Z 2026/12/18 14:16:37 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-18T14:16:46.343594891Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
