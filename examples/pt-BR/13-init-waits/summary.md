# Evidências: pod triagem-lab/initwait-8699d6c4b4-mv7th

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/initwait-8699d6c4b4-mv7th`, resolvido como Pod triagem-lab/initwait-8699d6c4b4-mv7th
  - Pod triagem-lab/initwait-8699d6c4b4-mv7th existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`wait-db` running desde 2026-12-26 23:23:32; `app` waiting (PodInitializing))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: nenhum na API no momento da coleta
- Log de `wait-db`: 105 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log de `app`: nunca iniciou (PodInitializing); sem logs

### Fatos principais

- 2026-12-26 23:23:22: condição Initialized=False (ContainersNotInitialized)
- 2026-12-26 23:23:22: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:23:22: condição ContainersReady=False (ContainersNotReady)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-mv7th, container wait-db

O init container wait-db está rodando há 8 min sem terminar, e os containers do pod só iniciam depois que ele termina; a última linha do log dele é: waiting for db:5432.

Evidências:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-27T02:23:32Z`
- `evidence.json` `/collectedAt`: `2026-12-27T02:32:14Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L105`: `2026-12-27T02:32:13.597040189Z waiting for db:5432`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- acompanhe o log dele para ver se ele está esperando ou avançando: `kubectl -n triagem-lab logs initwait-8699d6c4b4-mv7th -c wait-db -f --tail=20`
- veja o comando e os argumentos dele, que dizem pelo que ele espera: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-mv7th`
- se ele espera uma dependência, como um banco de dados ou outro Service, confira se o Service dela existe e tem endpoints prontos: `kubectl -n triagem-lab get service,endpointslices`
- veja se o init container veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 23:23:22
- Owner: Deployment/initwait (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/initwait-8699d6c4b4 (revisão 1, criado em 2026-12-26 23:23:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running desde 2026-12-26 23:23:32 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
| app | waiting (PodInitializing) | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **wait-db**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - env: `FAKE_PASSWORD` (literal, redacted)
- **app**: imagem `busybox:1.36`
  - sem probes
  - logs: nunca iniciou (PodInitializing); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-26 23:23:22 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 270m | 6.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:22 | Pod/initwait-8699d6c4b4-mv7th | pod criado |
| 2026-12-26 23:23:22 | Pod/initwait-8699d6c4b4-mv7th | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-mv7th to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-mv7th |
| 2026-12-26 23:23:23 | Pod/initwait-8699d6c4b4-mv7th | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:32 | container/wait-db | execução atual iniciou |
| 2026-12-26 23:23:32 | Pod/initwait-8699d6c4b4-mv7th | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.03s (9.605s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:23:32 | Pod/initwait-8699d6c4b4-mv7th | [Normal] Created: Container created |
| 2026-12-26 23:23:32 | Pod/initwait-8699d6c4b4-mv7th | [Normal] Started: Container started |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### wait-db, execução atual

105 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/wait-db.log` (5355 bytes).

````
2026-12-27T02:32:13.597040189Z waiting for db:5432  [repeated 105 times]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
