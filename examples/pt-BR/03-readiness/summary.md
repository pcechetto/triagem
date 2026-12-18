# Evidências: pod triagem-lab/readiness-855686655b-p292m

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 15:12:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.2
- Alvo recebido: `triagem-lab/readiness-855686655b-p292m`, resolvido como Pod triagem-lab/readiness-855686655b-p292m
  - Pod triagem-lab/readiness-855686655b-p292m existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-p292m, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então o pod não recebe tráfego dos Services: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/13/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/13/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-p292m`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-p292m -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Fatos principais

- 2026-12-18 15:08:42: condição Ready=False (ContainersNotReady)
- 2026-12-18 15:08:42: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 15:10:49: Pod/readiness-855686655b-p292m: Unhealthy 25x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory 

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-18 15:08:42
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-18 15:08:42, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-18 15:08:54 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-18 15:08:58 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 15:08:42 |  |
| Initialized | True |  | 2026-12-18 15:08:42 |  |
| Ready | False | ContainersNotReady | 2026-12-18 15:08:42 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 15:08:42 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-18 15:08:42 |  |

## Nó do pod: triagem-worker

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
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-r7pbd | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-w8b5d | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-df8t2 | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-75qmx | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-p292m | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 15:07:55 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-18 15:07:57 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-18 15:08:07 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-18 15:08:42 | Pod/readiness-855686655b-p292m | pod criado |
| 2026-12-18 15:08:42 | Pod/readiness-855686655b-p292m | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-p292m to triagem-worker |
| 2026-12-18 15:08:42 | Pod/readiness-855686655b-p292m | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 15:08:42 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-p292m |
| 2026-12-18 15:08:54 | container/web | execução atual iniciou |
| 2026-12-18 15:08:54 | Pod/readiness-855686655b-p292m | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 6.636s (11.262s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 15:08:54 | Pod/readiness-855686655b-p292m | [Normal] Created: Container created |
| 2026-12-18 15:08:54 | Pod/readiness-855686655b-p292m | [Normal] Started: Container started |
| 2026-12-18 15:08:54 | Pod/readiness-855686655b-p292m | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-18 15:08:58 | container/sidecar | execução atual iniciou |
| 2026-12-18 15:08:58 | Pod/readiness-855686655b-p292m | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.456s (4.367s including waiting). Image size: 1906887 bytes. |
| 2026-12-18 15:08:58 | Pod/readiness-855686655b-p292m | [Normal] Created: Container created |
| 2026-12-18 15:08:58 | Pod/readiness-855686655b-p292m | [Normal] Started: Container started |
| 2026-12-18 15:10:49 | Pod/readiness-855686655b-p292m | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, primeiro em 2026-12-18 15:08:58) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-18T18:08:54.196029265Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-18T18:08:54.196039182Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-18T18:08:54.196368089Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-18T18:08:54.198830439Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-18T18:08:54.202305262Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-18T18:08:54.202366802Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-18T18:08:54.202417551Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-18T18:08:54.203184280Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-18T18:08:54.203519229Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-18T18:08:54.206502607Z 2026/12/18 18:08:54 [notice] 1#1: using the "epoll" event method
2026-12-18T18:08:54.206520357Z 2026/12/18 18:08:54 [notice] 1#1: nginx/1.27.5
2026-12-18T18:08:54.206522773Z 2026/12/18 18:08:54 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-18T18:08:54.206523731Z 2026/12/18 18:08:54 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-18T18:08:54.206524356Z 2026/12/18 18:08:54 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-18T18:08:54.206540648Z 2026/12/18 18:08:54 [notice] 1#1: start worker processes
2026-12-18T18:08:54.206586855Z 2026/12/18 18:08:54 [notice] 1#1: start worker process 37
2026-12-18T18:08:54.206613312Z 2026/12/18 18:08:54 [notice] 1#1: start worker process 38
2026-12-18T18:08:54.206707143Z 2026/12/18 18:08:54 [notice] 1#1: start worker process 39
2026-12-18T18:08:54.206708726Z 2026/12/18 18:08:54 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-18T18:08:58.594164539Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
