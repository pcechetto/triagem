# Evidências: pod triagem-lab/readiness-855686655b-nfltc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/readiness-855686655b-nfltc`, resolvido como Pod triagem-lab/readiness-855686655b-nfltc
  - Pod triagem-lab/readiness-855686655b-nfltc existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 1/2 (`sidecar` running desde 2026-12-26 23:23:52)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 55x em Pod/readiness-855686655b-nfltc, último em 2026-12-26 23:29:06
- Log de `web`: 19 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log de `sidecar`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-26 23:23:22: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:23:22: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:29:06: Pod/readiness-855686655b-nfltc: Unhealthy 55x; última mensagem: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ReadinessProbeFailing: Pod/readiness-855686655b-nfltc, container sidecar

O container sidecar não fica pronto porque a readiness probe falha (cat: can't open '/tmp/ready': No such file or directory), então os Services que selecionam o pod não mandam tráfego para ele, a menos que usem publishNotReadyAddresses: provavelmente a probe (exec cat /tmp/ready) verifica um estado que a aplicação não alcançou, ou a porta ou o caminho errado.

Evidências:

- `evidence.json` `/events/13/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/13/count`: `55`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod readiness-855686655b-nfltc`
- veja o que o container está registrando no log: `kubectl -n triagem-lab logs readiness-855686655b-nfltc -c sidecar`
- confira se o pod está fora dos endpoints dos Services: `kubectl -n triagem-lab get endpointslices -o wide`

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 23:23:22
- Owner: Deployment/readiness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-855686655b (revisão 1, criado em 2026-12-26 23:23:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-26 23:23:32 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-26 23:23:52 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - sem probes
- **sidecar**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (início 0s, período 5s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:29:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:29:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:29:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:29:16 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 250 Mi | 4.2% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 23 | 20.9% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-2v26k | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-b2b9x | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bdvxx | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-cqpwr | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-mh65h | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tzdkv | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-rstbb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-ght5p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-vdc7r | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-nfltc | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-5kqvt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-5vvv8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6fq77 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6g6pc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-blgq7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dtmdc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftld6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n8twb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-v65qp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zbrlw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-4kdf5 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 23:23:22 | Pod/readiness-855686655b-nfltc | pod criado |
| 2026-12-26 23:23:22 | Pod/readiness-855686655b-nfltc | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-nfltc to triagem-worker2 |
| 2026-12-26 23:23:22 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-nfltc |
| 2026-12-26 23:23:23 | Pod/readiness-855686655b-nfltc | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 23:23:32 | container/web | execução atual iniciou |
| 2026-12-26 23:23:32 | Pod/readiness-855686655b-nfltc | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.438s (9.882s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 23:23:32 | Pod/readiness-855686655b-nfltc | [Normal] Created: Container created |
| 2026-12-26 23:23:32 | Pod/readiness-855686655b-nfltc | [Normal] Started: Container started |
| 2026-12-26 23:23:32 | Pod/readiness-855686655b-nfltc | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:52 | container/sidecar | execução atual iniciou |
| 2026-12-26 23:23:52 | Pod/readiness-855686655b-nfltc | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 952ms (19.483s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:23:52 | Pod/readiness-855686655b-nfltc | [Normal] Created: Container created |
| 2026-12-26 23:23:52 | Pod/readiness-855686655b-nfltc | [Normal] Started: Container started |
| 2026-12-26 23:28:55 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:29:06 | Pod/readiness-855686655b-nfltc | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (55x, primeiro em 2026-12-26 23:23:52) |
| 2026-12-26 23:29:16 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (2x, primeiro em 2026-12-26 23:23:18) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (1960 bytes).

````
2026-12-27T02:23:32.979016242Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-27T02:23:32.979024408Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-27T02:23:32.979296044Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-27T02:23:32.981950912Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-27T02:23:32.986278341Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-27T02:23:32.986334168Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-27T02:23:32.986384871Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-27T02:23:32.987157451Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-27T02:23:32.987554698Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-27T02:23:32.991078384Z 2026/12/27 02:23:32 [notice] 1#1: using the "epoll" event method
2026-12-27T02:23:32.991087383Z 2026/12/27 02:23:32 [notice] 1#1: nginx/1.27.5
2026-12-27T02:23:32.991088925Z 2026/12/27 02:23:32 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-27T02:23:32.991089591Z 2026/12/27 02:23:32 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-27T02:23:32.991090300Z 2026/12/27 02:23:32 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-27T02:23:32.991090800Z 2026/12/27 02:23:32 [notice] 1#1: start worker processes
2026-12-27T02:23:32.991091300Z 2026/12/27 02:23:32 [notice] 1#1: start worker process 37
2026-12-27T02:23:32.991493713Z 2026/12/27 02:23:32 [notice] 1#1: start worker process 38
2026-12-27T02:23:32.991498004Z 2026/12/27 02:23:32 [notice] 1#1: start worker process 39
2026-12-27T02:23:32.991498587Z 2026/12/27 02:23:32 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/sidecar.log` (47 bytes).

````
2026-12-27T02:23:52.511684836Z sidecar started
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
