# Evidências: pod triagem-lab/readiness-5c86f76c84-qg7kv

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:30:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 025092c-dirty
- Alvo recebido: `triagem-lab/readiness-5c86f76c84-qg7kv`, resolvido como Pod triagem-lab/readiness-5c86f76c84-qg7kv
  - Pod triagem-lab/readiness-5c86f76c84-qg7kv existe

## Fatos principais

- 2026-12-14 20:00:39: condição Ready=False (ContainersNotReady)
- 2026-12-14 20:00:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 21:25:56: Pod/readiness-5c86f76c84-qg7kv: Unhealthy 1050x; última mensagem: Readiness probe failed: cat: can't open '/tmp/pronto': No such file or directory 

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-5c86f76c84 (revisão 1, criado em 2026-12-14 20:00:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-14 20:00:49 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-14 21:00:55 | false | 1 | Completed, exit 0, fim 2026-12-14 21:00:54 | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/pronto (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:35 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-ppvgk | Running | 0/1 | 10 | Error | 8 Mi |
| triagem-lab/oomkill-6bfff64ccd-64j7m | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 1 | Completed | 24 Mi |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | Pod/readiness-5c86f76c84-qg7kv | pod criado |
| 2026-12-14 20:00:49 | container/web | execução atual iniciou |
| 2026-12-14 20:00:54 | container/sidecar | execução anterior iniciou |
| 2026-12-14 21:00:54 | container/sidecar | execução anterior terminou: Completed, exit 0, fim 2026-12-14 21:00:54 |
| 2026-12-14 21:00:55 | container/sidecar | execução atual iniciou |
| 2026-12-14 21:00:55 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Created: Container created (2x, primeiro em 2026-12-14 20:00:54) |
| 2026-12-14 21:00:55 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Started: Container started (2x, primeiro em 2026-12-14 20:00:54) |
| 2026-12-14 21:00:55 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-14 21:25:56 | Pod/readiness-5c86f76c84-qg7kv | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/pronto': No such file or directory  (1050x, primeiro em 2026-12-14 20:00:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `bruto/logs/web.log` (1960 bytes).

````
2026-12-14T23:00:49.281150746Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-14T23:00:49.281161079Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-14T23:00:49.281509570Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-14T23:00:49.283823215Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-14T23:00:49.287822022Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-14T23:00:49.287873270Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-14T23:00:49.287934769Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-14T23:00:49.288688123Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-14T23:00:49.289049280Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-14T23:00:49.292423687Z 2026/12/14 23:00:49 [notice] 1#1: using the "epoll" event method
2026-12-14T23:00:49.292430937Z 2026/12/14 23:00:49 [notice] 1#1: nginx/1.27.5
2026-12-14T23:00:49.292432145Z 2026/12/14 23:00:49 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-14T23:00:49.292432728Z 2026/12/14 23:00:49 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-14T23:00:49.292433478Z 2026/12/14 23:00:49 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-14T23:00:49.292436103Z 2026/12/14 23:00:49 [notice] 1#1: start worker processes
2026-12-14T23:00:49.292480477Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 37
2026-12-14T23:00:49.292523726Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 38
2026-12-14T23:00:49.292566350Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 39
2026-12-14T23:00:49.292604932Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `bruto/logs/sidecar.log` (48 bytes).

### sidecar, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `bruto/logs/sidecar.previous.log` (48 bytes).

````
2026-12-14T23:00:54.244812622Z sidecar iniciado
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
