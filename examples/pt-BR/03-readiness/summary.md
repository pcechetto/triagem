# Evidências: pod triagem-lab/readiness-855686655b-5qbv5

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-19 00:37:21
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.6.1
- Alvo recebido: `triagem-lab/readiness-855686655b-5qbv5`, resolvido como Pod triagem-lab/readiness-855686655b-5qbv5
  - Pod triagem-lab/readiness-855686655b-5qbv5 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-5qbv5, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então o pod não recebe tráfego dos Services: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/13/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/13/count`: `250`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-5qbv5`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-5qbv5 -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Fatos principais

- 2026-12-19 00:14:43: condição Ready=False (ContainersNotReady)
- 2026-12-19 00:14:43: condição ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:35:00: Pod/readiness-855686655b-5qbv5: Unhealthy 250x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory 

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-19 00:14:43
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-19 00:14:43, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-19 00:14:53 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-19 00:14:57 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:14:44 |  |
| Initialized | True |  | 2026-12-19 00:14:43 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:14:43 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:14:43 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-19 00:14:43 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:33 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 736 Mi | 12.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-5tqxp | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| kube-system/kindnet-xpzdp | Running | 1/1 | 0 | - | 50 Mi |
| triagem/triagem-54d4c77997-xcgwz | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/imagepull-949f7965b-vdpk8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-5qbv5 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-19 00:14:21 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-19 00:14:23 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-19 00:14:33 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-19 00:14:43 | Pod/readiness-855686655b-5qbv5 | pod criado |
| 2026-12-19 00:14:43 | Pod/readiness-855686655b-5qbv5 | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-5qbv5 to triagem-worker |
| 2026-12-19 00:14:43 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-5qbv5 |
| 2026-12-19 00:14:44 | Pod/readiness-855686655b-5qbv5 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-19 00:14:53 | container/web | execução atual iniciou |
| 2026-12-19 00:14:53 | Pod/readiness-855686655b-5qbv5 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.464s (9.891s including waiting). Image size: 21832241 bytes. |
| 2026-12-19 00:14:53 | Pod/readiness-855686655b-5qbv5 | [Normal] Created: Container created |
| 2026-12-19 00:14:53 | Pod/readiness-855686655b-5qbv5 | [Normal] Started: Container started |
| 2026-12-19 00:14:53 | Pod/readiness-855686655b-5qbv5 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-19 00:14:57 | container/sidecar | execução atual iniciou |
| 2026-12-19 00:14:57 | Pod/readiness-855686655b-5qbv5 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.13s (3.13s including waiting). Image size: 1906887 bytes. |
| 2026-12-19 00:14:57 | Pod/readiness-855686655b-5qbv5 | [Normal] Created: Container created |
| 2026-12-19 00:14:57 | Pod/readiness-855686655b-5qbv5 | [Normal] Started: Container started |
| 2026-12-19 00:35:00 | Pod/readiness-855686655b-5qbv5 | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (250x, primeiro em 2026-12-19 00:14:57) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-19T03:14:53.958950736Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-19T03:14:53.958959943Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-19T03:14:53.959263456Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-19T03:14:53.961392464Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-19T03:14:53.965304720Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-19T03:14:53.965391420Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-19T03:14:53.965441832Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-19T03:14:53.966186886Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-19T03:14:53.966539311Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-19T03:14:53.969526946Z 2026/12/19 03:14:53 [notice] 1#1: using the "epoll" event method
2026-12-19T03:14:53.969718803Z 2026/12/19 03:14:53 [notice] 1#1: nginx/1.27.5
2026-12-19T03:14:53.969720761Z 2026/12/19 03:14:53 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-19T03:14:53.969721553Z 2026/12/19 03:14:53 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-19T03:14:53.969722344Z 2026/12/19 03:14:53 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-19T03:14:53.969722803Z 2026/12/19 03:14:53 [notice] 1#1: start worker processes
2026-12-19T03:14:53.969724552Z 2026/12/19 03:14:53 [notice] 1#1: start worker process 36
2026-12-19T03:14:53.969724969Z 2026/12/19 03:14:53 [notice] 1#1: start worker process 37
2026-12-19T03:14:53.969725427Z 2026/12/19 03:14:53 [notice] 1#1: start worker process 38
2026-12-19T03:14:53.969725844Z 2026/12/19 03:14:53 [notice] 1#1: start worker process 39
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-19T03:14:57.120177107Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
