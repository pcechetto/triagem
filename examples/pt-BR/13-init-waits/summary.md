# Evidências: pod triagem-lab/initwait-8699d6c4b4-fjxpq

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:41:46
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/initwait-8699d6c4b4-fjxpq`, resolvido como Pod triagem-lab/initwait-8699d6c4b4-fjxpq
  - Pod triagem-lab/initwait-8699d6c4b4-fjxpq existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`wait-db` running desde 2027-01-01 22:38:53; `app` waiting (PodInitializing))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: nenhum na API no momento da coleta
- Log de `wait-db`: 35 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log de `app`: nunca iniciou (PodInitializing); sem logs

### Fatos principais

- 2027-01-01 22:38:39: condição Initialized=False (ContainersNotInitialized)
- 2027-01-01 22:38:39: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:38:39: condição ContainersReady=False (ContainersNotReady)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-fjxpq, container wait-db

O init container wait-db está rodando há 2 min sem terminar, e os containers do pod só iniciam depois que ele termina; a última linha do log dele é: waiting for db:5432.

Evidências:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2027-01-02T01:38:53Z`
- `evidence.json` `/collectedAt`: `2027-01-02T01:41:46Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L35`: `2027-01-02T01:41:43.641345356Z waiting for db:5432`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- acompanhe o log dele para ver se ele está esperando ou avançando: `kubectl -n triagem-lab logs initwait-8699d6c4b4-fjxpq -c wait-db -f --tail=20`
- veja o comando e os argumentos dele, que dizem pelo que ele espera: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-fjxpq`
- se ele espera uma dependência, como um banco de dados ou outro Service, confira se o Service dela existe e tem endpoints prontos: `kubectl -n triagem-lab get service,endpointslices`
- veja se o init container veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2027-01-01 22:38:39
- Owner: Deployment/initwait (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/initwait-8699d6c4b4 (revisão 1, criado em 2027-01-01 22:38:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running desde 2027-01-01 22:38:53 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | False | ContainersNotInitialized | 2027-01-01 22:38:39 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-926br | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:39 | Pod/initwait-8699d6c4b4-fjxpq | pod criado |
| 2027-01-01 22:38:39 | Pod/initwait-8699d6c4b4-fjxpq | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-fjxpq to triagem-worker2 |
| 2027-01-01 22:38:39 | Pod/initwait-8699d6c4b4-fjxpq | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2027-01-01 22:38:39 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-fjxpq |
| 2027-01-01 22:38:53 | container/wait-db | execução atual iniciou |
| 2027-01-01 22:38:53 | Pod/initwait-8699d6c4b4-fjxpq | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 956ms (13.646s including waiting). Image size: 1906887 bytes. |
| 2027-01-01 22:38:53 | Pod/initwait-8699d6c4b4-fjxpq | [Normal] Created: Container created |
| 2027-01-01 22:38:53 | Pod/initwait-8699d6c4b4-fjxpq | [Normal] Started: Container started |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### wait-db, execução atual

35 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/wait-db.log` (1785 bytes).

````
2027-01-02T01:41:43.641345356Z waiting for db:5432  [repeated 35 times]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
