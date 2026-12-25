# Evidências: pod triagem-lab/initwait-8699d6c4b4-2q5dt

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 07:49:22
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.0
- Alvo recebido: `triagem-lab/initwait-8699d6c4b4-2q5dt`, resolvido como Pod triagem-lab/initwait-8699d6c4b4-2q5dt
  - Pod triagem-lab/initwait-8699d6c4b4-2q5dt existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`wait-db` running desde 2026-12-25 07:45:00; `app` waiting (PodInitializing))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: nenhum na API no momento da coleta
- Log de `wait-db`: 53 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log de `app`: nunca iniciou (PodInitializing); sem logs

### Fatos principais

- 2026-12-25 07:44:48: condição Initialized=False (ContainersNotInitialized)
- 2026-12-25 07:44:48: condição Ready=False (ContainersNotReady)
- 2026-12-25 07:44:48: condição ContainersReady=False (ContainersNotReady)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-2q5dt, container wait-db

O init container wait-db está rodando há 4 min sem terminar, e os containers do pod só iniciam depois que ele termina; a última linha do log dele é: waiting for db:5432.

Evidências:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-25T10:45:00Z`
- `evidence.json` `/collectedAt`: `2026-12-25T10:49:22Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L53`: `2026-12-25T10:49:21.292592516Z waiting for db:5432`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- acompanhe o log dele para ver se ele está esperando ou avançando: `kubectl -n triagem-lab logs initwait-8699d6c4b4-2q5dt -c wait-db -f --tail=20`
- veja o comando e os argumentos dele, que dizem pelo que ele espera: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-2q5dt`
- se ele espera uma dependência, como um banco de dados ou outro Service, confira se o Service dela existe e tem endpoints prontos: `kubectl -n triagem-lab get service,endpointslices`
- veja se o init container veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-25 07:44:48
- Owner: Deployment/initwait (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/initwait-8699d6c4b4 (revisão 1, criado em 2026-12-25 07:44:48, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running desde 2026-12-25 07:45:00 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-25 07:44:48 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 07:44:48 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:42 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-5trsj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-sw5b2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-szjp8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-pz6gl | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-f8bsf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-2q5dt | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-t8jvl | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-q8656 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 07:44:32 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 07:44:42 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | pod criado |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-2q5dt to triagem-worker2 |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 07:44:48 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-2q5dt |
| 2026-12-25 07:45:00 | container/wait-db | execução atual iniciou |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.018s (12.136s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Created: Container created |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Started: Container started |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### wait-db, execução atual

53 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/wait-db.log` (2703 bytes).

````
2026-12-25T10:49:21.292592516Z waiting for db:5432  [repeated 53 times]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
