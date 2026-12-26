# Evidências: pod triagem-lab/liveness-7b94f5649c-dp7tb

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:07:59
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-dp7tb`, resolvido como Pod triagem-lab/liveness-7b94f5649c-dp7tb
  - Pod triagem-lab/liveness-7b94f5649c-dp7tb existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-26 13:06:44
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 12x em Pod/liveness-7b94f5649c-dp7tb, último em 2026-12-26 13:06:44; BackOff 5x em Pod/liveness-7b94f5649c-dp7tb, último em 2026-12-26 13:07:50
- Log de `web`: 46 linha(s) coletada(s), 2 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 46 linha(s) coletada(s), 2 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 13:06:44: condição Ready=False (ContainersNotReady)
- 2026-12-26 13:06:44: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:06:44: Pod/liveness-7b94f5649c-dp7tb: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 13:07:50: Pod/liveness-7b94f5649c-dp7tb: BackOff 5x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-dp7tb_triagem-lab(ca7c6bf0-1875-4508-854c-593d2d78ab18)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-dp7tb, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-dp7tb`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-dp7tb -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 13:05:08
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-26 13:05:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 13:06:44 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | True |  | 2026-12-26 13:05:08 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:06:44 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:06:44 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 13:05:08 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dp7tb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xlvd2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-jmpqr | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-96vzs | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-79sjx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-mdzkp | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:04:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 13:05:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 13:05:08 | Pod/liveness-7b94f5649c-dp7tb | pod criado |
| 2026-12-26 13:05:08 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-dp7tb to triagem-worker2 |
| 2026-12-26 13:05:08 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-dp7tb |
| 2026-12-26 13:05:09 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 13:05:13 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.706s (4.706s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 13:06:34 | container/web | execução anterior iniciou |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Created: Container created (6x, primeiro em 2026-12-26 13:05:13) |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Started: Container started (6x, primeiro em 2026-12-26 13:05:14) |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 13:05:24) |
| 2026-12-26 13:06:44 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 13:06:44 |
| 2026-12-26 13:06:44 | Pod/liveness-7b94f5649c-dp7tb | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-26 13:05:19) |
| 2026-12-26 13:06:44 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-26 13:05:24) |
| 2026-12-26 13:07:50 | Pod/liveness-7b94f5649c-dp7tb | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-dp7tb_triagem-lab(ca7c6bf0-1875-4508-854c-593d2d78ab18) (5x, primeiro em 2026-12-26 13:05:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-26T16:06:34.306427241Z 2026/12/26 16:06:34 [notice] 1#1: start worker processes
2026-12-26T16:06:34.306429533Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 37
2026-12-26T16:06:34.306430200Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 38
2026-12-26T16:06:34.306430742Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 39
2026-12-26T16:06:34.306431200Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 40
2026-12-26T16:06:39.157122088Z 2026/12/26 16:06:39 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T16:06:44.155836935Z 2026/12/26 16:06:44 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T16:06:44.155847562Z 10.244.3.1 - - [26/Dec/2026:16:06:44 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T16:06:44.159334959Z 2026/12/26 16:06:44 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T16:06:44.159343961Z 2026/12/26 16:06:44 [notice] 37#37: gracefully shutting down
2026-12-26T16:06:44.159345044Z 2026/12/26 16:06:44 [notice] 39#39: gracefully shutting down
2026-12-26T16:06:44.159346086Z 2026/12/26 16:06:44 [notice] 37#37: exiting
2026-12-26T16:06:44.159346711Z 2026/12/26 16:06:44 [notice] 39#39: exiting
2026-12-26T16:06:44.159347378Z 2026/12/26 16:06:44 [notice] 38#38: gracefully shutting down
2026-12-26T16:06:44.159347961Z 2026/12/26 16:06:44 [notice] 38#38: exiting
2026-12-26T16:06:44.159348587Z 2026/12/26 16:06:44 [notice] 38#38: exit
2026-12-26T16:06:44.159349170Z 2026/12/26 16:06:44 [notice] 37#37: exit
2026-12-26T16:06:44.159349795Z 2026/12/26 16:06:44 [notice] 39#39: exit
2026-12-26T16:06:44.159352962Z 2026/12/26 16:06:44 [notice] 40#40: gracefully shutting down
2026-12-26T16:06:44.159390428Z 2026/12/26 16:06:44 [notice] 40#40: exiting
2026-12-26T16:06:44.159436020Z 2026/12/26 16:06:44 [notice] 40#40: exit
2026-12-26T16:06:44.172721901Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T16:06:44.172728278Z 2026/12/26 16:06:44 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T16:06:44.173756802Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T16:06:44.173759594Z 2026/12/26 16:06:44 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T16:06:44.173760636Z 2026/12/26 16:06:44 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T16:06:44.177782090Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T16:06:44.177784841Z 2026/12/26 16:06:44 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T16:06:44.178185498Z 2026/12/26 16:06:44 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T16:06:44.178188999Z 2026/12/26 16:06:44 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
