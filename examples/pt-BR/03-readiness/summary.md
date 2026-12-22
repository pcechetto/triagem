# Evidências: pod triagem-lab/readiness-855686655b-cgwpg

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:50
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `triagem-lab/readiness-855686655b-cgwpg`, resolvido como Pod triagem-lab/readiness-855686655b-cgwpg
  - Pod triagem-lab/readiness-855686655b-cgwpg existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-cgwpg, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então o pod não recebe tráfego dos Services: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/15/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/15/count`: `276`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-cgwpg`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-cgwpg -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Fatos principais

- 2026-12-22 13:29:39: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:29:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:56: Pod/readiness-855686655b-cgwpg: Unhealthy 276x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 13:29:39
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-22 13:29:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-22 13:29:46 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-22 13:29:52 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:39 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:39 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:39 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-22 13:29:39 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-dfj5s | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Pod/readiness-855686655b-cgwpg | pod criado |
| 2026-12-22 13:29:39 | Pod/readiness-855686655b-cgwpg | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-cgwpg to triagem-worker2 |
| 2026-12-22 13:29:39 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-cgwpg |
| 2026-12-22 13:29:40 | Pod/readiness-855686655b-cgwpg | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 13:29:46 | container/web | execução atual iniciou |
| 2026-12-22 13:29:46 | Pod/readiness-855686655b-cgwpg | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.077s (6.114s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 13:29:46 | Pod/readiness-855686655b-cgwpg | [Normal] Created: Container created |
| 2026-12-22 13:29:46 | Pod/readiness-855686655b-cgwpg | [Normal] Started: Container started |
| 2026-12-22 13:29:46 | Pod/readiness-855686655b-cgwpg | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:51 | Pod/readiness-855686655b-cgwpg | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.42s (5.584s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:29:52 | container/sidecar | execução atual iniciou |
| 2026-12-22 13:29:52 | Pod/readiness-855686655b-cgwpg | [Normal] Created: Container created |
| 2026-12-22 13:29:52 | Pod/readiness-855686655b-cgwpg | [Normal] Started: Container started |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, primeiro em 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, primeiro em 2026-12-22 13:29:37) |
| 2026-12-22 13:54:56 | Pod/readiness-855686655b-cgwpg | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (276x, primeiro em 2026-12-22 13:29:52) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-22T16:29:46.410405435Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-22T16:29:46.410429143Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-22T16:29:46.410872102Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-22T16:29:46.413566227Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-22T16:29:46.416781768Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-22T16:29:46.416840768Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-22T16:29:46.416889268Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-22T16:29:46.417655102Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-22T16:29:46.418014935Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-22T16:29:46.420927768Z 2026/12/22 16:29:46 [notice] 1#1: using the "epoll" event method
2026-12-22T16:29:46.421120643Z 2026/12/22 16:29:46 [notice] 1#1: nginx/1.27.5
2026-12-22T16:29:46.421123268Z 2026/12/22 16:29:46 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T16:29:46.421124268Z 2026/12/22 16:29:46 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T16:29:46.421124852Z 2026/12/22 16:29:46 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T16:29:46.421125393Z 2026/12/22 16:29:46 [notice] 1#1: start worker processes
2026-12-22T16:29:46.421125977Z 2026/12/22 16:29:46 [notice] 1#1: start worker process 37
2026-12-22T16:29:46.421126435Z 2026/12/22 16:29:46 [notice] 1#1: start worker process 38
2026-12-22T16:29:46.421126852Z 2026/12/22 16:29:46 [notice] 1#1: start worker process 39
2026-12-22T16:29:46.421127310Z 2026/12/22 16:29:46 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-22T16:29:52.037975758Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
