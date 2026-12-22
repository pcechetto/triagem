# Evidências: pod triagem-lab/initwait-8699d6c4b4-976g2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:22:44
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/initwait-8699d6c4b4-976g2`, resolvido como Pod triagem-lab/initwait-8699d6c4b4-976g2
  - Pod triagem-lab/initwait-8699d6c4b4-976g2 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-976g2, container wait-db

O init container wait-db está rodando há 4 min sem terminar, e os containers do pod só iniciam depois que ele termina; a última linha do log dele é: waiting for db:5432.

Evidências:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-22T01:18:42Z`
- `evidence.json` `/collectedAt`: `2026-12-22T01:22:44Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L49`: `2026-12-22T01:22:43.190429731Z waiting for db:5432`

Próximos passos (os comandos só leem):

- acompanhe o log dele para ver se ele está esperando ou avançando: `kubectl -n triagem-lab logs initwait-8699d6c4b4-976g2 -c wait-db -f --tail=20`
- veja o comando e os argumentos dele, que dizem pelo que ele espera: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-976g2`
- se ele espera uma dependência, como um banco de dados ou outro Service, confira se o Service dela existe e tem endpoints prontos: `kubectl -n triagem-lab get service,endpointslices`
- veja se o init container veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/initwait`

## Fatos principais

- 2026-12-21 22:18:28: condição Initialized=False (ContainersNotInitialized)
- 2026-12-21 22:18:28: condição Ready=False (ContainersNotReady)
- 2026-12-21 22:18:28: condição ContainersReady=False (ContainersNotReady)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-21 22:18:28
- Owner: Deployment/initwait (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/initwait-8699d6c4b4 (revisão 1, criado em 2026-12-21 22:18:28, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running desde 2026-12-21 22:18:42 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-21 22:18:28 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-25bcg | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-4kldw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-gjdtf | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-976g2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-s8q74 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/initwait-8699d6c4b4-976g2 | pod criado |
| 2026-12-21 22:18:28 | Pod/initwait-8699d6c4b4-976g2 | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-976g2 to triagem-worker2 |
| 2026-12-21 22:18:28 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-976g2 |
| 2026-12-21 22:18:29 | Pod/initwait-8699d6c4b4-976g2 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:42 | container/wait-db | execução atual iniciou |
| 2026-12-21 22:18:42 | Pod/initwait-8699d6c4b4-976g2 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.08s (13.687s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:18:42 | Pod/initwait-8699d6c4b4-976g2 | [Normal] Created: Container created |
| 2026-12-21 22:18:42 | Pod/initwait-8699d6c4b4-976g2 | [Normal] Started: Container started |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### wait-db, execução atual

49 linhas no total; abaixo as últimas 1 distintas (repetidas condensadas). Completo em `raw/logs/wait-db.log` (2499 bytes).

````
2026-12-22T01:22:43.190429731Z waiting for db:5432  [repeated 49 times]
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
