# Evidências: pod triagem-lab/readiness-5c86f76c84-5jhh6

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-6-g0feff32-dirty
- Alvo recebido: `triagem-lab/readiness-5c86f76c84-5jhh6`, resolvido como Pod triagem-lab/readiness-5c86f76c84-5jhh6
  - Pod triagem-lab/readiness-5c86f76c84-5jhh6 existe

## Fatos principais

- 2026-12-16 12:41:38: condição Ready=False (ContainersNotReady)
- 2026-12-16 12:41:38: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:54: Pod/readiness-5c86f76c84-5jhh6: Unhealthy 3x; última mensagem: Readiness probe failed: cat: can't open '/tmp/pronto': No such file or directory 

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 12:41:38
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-5c86f76c84 (revisão 1, criado em 2026-12-16 12:41:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-16 12:41:48 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-16 12:41:53 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/pronto (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `SENHA_FAKE` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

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
| triagem-lab/oomkill-6bfff64ccd-cpztk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/readiness-5c86f76c84-5jhh6 | pod criado |
| 2026-12-16 12:41:38 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-5c86f76c84-5jhh6 to triagem-worker2 |
| 2026-12-16 12:41:38 | ReplicaSet/readiness-5c86f76c84 | [Normal] SuccessfulCreate: Created pod: readiness-5c86f76c84-5jhh6 |
| 2026-12-16 12:41:39 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 12:41:48 | container/web | execução atual iniciou |
| 2026-12-16 12:41:48 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.252s (9.62s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 12:41:48 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Created: Container created |
| 2026-12-16 12:41:48 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Started: Container started |
| 2026-12-16 12:41:48 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 12:41:53 | container/sidecar | execução atual iniciou |
| 2026-12-16 12:41:53 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.518s (4.791s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 12:41:53 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Created: Container created |
| 2026-12-16 12:41:53 | Pod/readiness-5c86f76c84-5jhh6 | [Normal] Started: Container started |
| 2026-12-16 12:41:54 | Pod/readiness-5c86f76c84-5jhh6 | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/pronto': No such file or directory  (3x, primeiro em 2026-12-16 12:41:53) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-16T15:41:48.754780326Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-16T15:41:48.754794660Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-16T15:41:48.755192669Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-16T15:41:48.757251091Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-16T15:41:48.760597209Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-16T15:41:48.760707254Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-16T15:41:48.760708670Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-16T15:41:48.761430395Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-16T15:41:48.761777403Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-16T15:41:48.764790264Z 2026/12/16 15:41:48 [notice] 1#1: using the "epoll" event method
2026-12-16T15:41:48.764794556Z 2026/12/16 15:41:48 [notice] 1#1: nginx/1.27.5
2026-12-16T15:41:48.764795972Z 2026/12/16 15:41:48 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-16T15:41:48.764796514Z 2026/12/16 15:41:48 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-16T15:41:48.764797097Z 2026/12/16 15:41:48 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-16T15:41:48.764872141Z 2026/12/16 15:41:48 [notice] 1#1: start worker processes
2026-12-16T15:41:48.764874557Z 2026/12/16 15:41:48 [notice] 1#1: start worker process 37
2026-12-16T15:41:48.764895058Z 2026/12/16 15:41:48 [notice] 1#1: start worker process 38
2026-12-16T15:41:48.764909350Z 2026/12/16 15:41:48 [notice] 1#1: start worker process 39
2026-12-16T15:41:48.765021519Z 2026/12/16 15:41:48 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (48 bytes).

````
2026-12-16T15:41:53.579907084Z sidecar iniciado
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
