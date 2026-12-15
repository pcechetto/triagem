# Evidências: pod triagem-lab/liveness-7f5857cbdf-6qttw

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:05:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 274c9e7-dirty
- Alvo recebido: `triagem-lab/liveness-7f5857cbdf-6qttw`, resolvido como Pod triagem-lab/liveness-7f5857cbdf-6qttw
  - Pod triagem-lab/liveness-7f5857cbdf-6qttw existe

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-14 21:02:10: condição Ready=False (ContainersNotReady)
- 2026-12-14 21:02:10: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 20:55:53: Pod/liveness-7f5857cbdf-6qttw: BackOff 60x; última mensagem: Back-off restarting failed container web in pod liveness-7f5857cbdf-6qttw_triagem-lab(5331fbe6-ef51-427d-9166-c7e2be71c3b3)
- 2026-12-14 21:01:54: Pod/liveness-7f5857cbdf-6qttw: Unhealthy 53x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7f5857cbdf (revisão 1, criado em 2026-12-14 20:00:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 27 | Completed, exit 0, fim 2026-12-14 21:02:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/nao-existe (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 21:02:10 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 21:02:10 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:36 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 120m | 3.0% | 0 | 0.0% |
| memory | 5.8 Gi | 66 Mi | 1.1% | 64 Mi | 1.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 3 | 2.7% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7f5857cbdf-6qttw | Running | 0/1 | 27 | Completed | 16 Mi |
| kube-system/kindnet-l98ff | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-dw49p | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | Pod/liveness-7f5857cbdf-6qttw | pod criado |
| 2026-12-14 20:50:42 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Created: Container created (23x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:55:53 | Pod/liveness-7f5857cbdf-6qttw | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7f5857cbdf-6qttw_triagem-lab(5331fbe6-ef51-427d-9166-c7e2be71c3b3) (60x, primeiro em 2026-12-14 20:01:24) |
| 2026-12-14 21:01:51 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (26x, primeiro em 2026-12-14 20:00:54) |
| 2026-12-14 21:01:54 | Pod/liveness-7f5857cbdf-6qttw | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (53x, primeiro em 2026-12-14 20:00:49) |
| 2026-12-14 21:01:59 | container/web | execução anterior iniciou |
| 2026-12-14 21:02:09 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-14 21:02:09 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `bruto/logs/web.log` (4954 bytes).

### web, execução anterior (previous)

48 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `bruto/logs/web.previous.log` (4954 bytes).

````
2026-12-15T00:01:59.962119996Z 2026/12/15 00:01:59 [notice] 1#1: start worker process 37
2026-12-15T00:01:59.962152079Z 2026/12/15 00:01:59 [notice] 1#1: start worker process 38
2026-12-15T00:01:59.962200078Z 2026/12/15 00:01:59 [notice] 1#1: start worker process 39
2026-12-15T00:01:59.962519278Z 2026/12/15 00:01:59 [notice] 1#1: start worker process 40
2026-12-15T00:02:04.848733315Z 2026/12/15 00:02:04 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-15T00:02:09.849073478Z 2026/12/15 00:02:09 [error] 38#38: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-15T00:02:09.849123477Z 10.244.1.1 - - [15/Dec/2026:00:02:09 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repetida 2 vezes]
2026-12-15T00:02:09.861741099Z 2026/12/15 00:02:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-15T00:02:09.861788264Z 2026/12/15 00:02:09 [notice] 38#38: gracefully shutting down
2026-12-15T00:02:09.861791681Z 2026/12/15 00:02:09 [notice] 37#37: gracefully shutting down
2026-12-15T00:02:09.861796597Z 2026/12/15 00:02:09 [notice] 38#38: exiting
2026-12-15T00:02:09.861799597Z 2026/12/15 00:02:09 [notice] 37#37: exiting
2026-12-15T00:02:09.863322562Z 2026/12/15 00:02:09 [notice] 39#39: gracefully shutting down
2026-12-15T00:02:09.863356894Z 2026/12/15 00:02:09 [notice] 39#39: exiting
2026-12-15T00:02:09.863360144Z 2026/12/15 00:02:09 [notice] 37#37: exit
2026-12-15T00:02:09.863362436Z 2026/12/15 00:02:09 [notice] 38#38: exit
2026-12-15T00:02:09.863364769Z 2026/12/15 00:02:09 [notice] 39#39: exit
2026-12-15T00:02:09.863367102Z 2026/12/15 00:02:09 [notice] 40#40: gracefully shutting down
2026-12-15T00:02:09.863369894Z 2026/12/15 00:02:09 [notice] 40#40: exiting
2026-12-15T00:02:09.863372102Z 2026/12/15 00:02:09 [notice] 40#40: exit
2026-12-15T00:02:09.875287740Z 2026/12/15 00:02:09 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-15T00:02:09.875328739Z 2026/12/15 00:02:09 [notice] 1#1: worker process 37 exited with code 0
2026-12-15T00:02:09.879408144Z 2026/12/15 00:02:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-15T00:02:09.879448934Z 2026/12/15 00:02:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-15T00:02:09.883337843Z 2026/12/15 00:02:09 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-15T00:02:09.883355885Z 2026/12/15 00:02:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-15T00:02:09.883373593Z 2026/12/15 00:02:09 [notice] 1#1: signal 29 (SIGIO) received  [repetida 3 vezes]
2026-12-15T00:02:09.884257239Z 2026/12/15 00:02:09 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-15T00:02:09.884380486Z 2026/12/15 00:02:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-15T00:02:09.884446068Z 2026/12/15 00:02:09 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
