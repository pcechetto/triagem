# Evidências: pod triagem-lab/exitszero-6765dbb7cb-9p7rh

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:49:55
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/exitszero-6765dbb7cb-9p7rh`, resolvido como Pod triagem-lab/exitszero-6765dbb7cb-9p7rh
  - Pod triagem-lab/exitszero-6765dbb7cb-9p7rh existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` Completed, exit 0, fim 2026-12-26 17:48:27
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 7x em Pod/exitszero-6765dbb7cb-9p7rh, último em 2026-12-26 17:49:53
- Log de `app`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `app`: 1 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:28: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:48:28: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:49:53: Pod/exitszero-6765dbb7cb-9p7rh: BackOff 7x; última mensagem: Back-off restarting failed container app in pod exitszero-6765dbb7cb-9p7rh_triagem-lab(3be2a115-0b45-4602-8857-dd82baa4a6aa)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-9p7rh, container app

O container app termina com código 0 (Completed) e é reiniciado em loop (5 reinicializações): o processo dele acaba como se o trabalho estivesse feito, mas o restartPolicy Always o inicia de novo; a última linha da execução anterior é: batch finished: 120 records.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/9/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-9p7rh_triagem-lab(3be2a115-0b45-4602-8857-dd82baa4a6aa)`
- `evidence.json` `/events/9/count`: `7`
- `raw/logs/app.previous.log` `L1`: `2026-12-26T20:48:27.445995985Z batch finished: 120 records`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-9p7rh -c app --previous`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-9p7rh`
- se é uma tarefa que termina (batch, migração, script), rode-a como Job ou CronJob: os pods de um Deployment reiniciam os containers mesmo quando eles terminam com código 0
- se é um servidor, confira se o comando o mantém em primeiro plano: um processo que vai para o segundo plano (modo daemon) ou um script de entrada que retorna termina o container com código 0

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 17:45:21
- Owner: Deployment/exitszero (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/exitszero-6765dbb7cb (revisão 1, criado em 2026-12-26 17:45:21, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 17:48:27 | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:48:28 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:48:28 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:21 | Pod/exitszero-6765dbb7cb-9p7rh | pod criado |
| 2026-12-26 17:45:21 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-9p7rh to triagem-worker2 |
| 2026-12-26 17:45:21 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 17:45:21 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-9p7rh |
| 2026-12-26 17:45:33 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.052s (11.332s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 17:48:27 | container/app | execução anterior iniciou |
| 2026-12-26 17:48:27 | container/app | execução anterior terminou: Completed, exit 0, fim 2026-12-26 17:48:27 |
| 2026-12-26 17:48:27 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Created: Container created (6x, primeiro em 2026-12-26 17:45:33) |
| 2026-12-26 17:48:27 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Started: Container started (6x, primeiro em 2026-12-26 17:45:33) |
| 2026-12-26 17:48:27 | Pod/exitszero-6765dbb7cb-9p7rh | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 17:45:33) |
| 2026-12-26 17:49:53 | Pod/exitszero-6765dbb7cb-9p7rh | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-9p7rh_triagem-lab(3be2a115-0b45-4602-8857-dd82baa4a6aa) (7x, primeiro em 2026-12-26 17:45:34) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/app.log` (59 bytes).

### app, execução anterior (previous)

1 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (59 bytes).

````
2026-12-26T20:48:27.445995985Z batch finished: 120 records
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
