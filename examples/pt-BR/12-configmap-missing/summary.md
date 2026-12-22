# Evidências: pod triagem-lab/configmap-7d9f8c569f-xxq4j

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:54
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `triagem-lab/configmap-7d9f8c569f-xxq4j`, resolvido como Pod triagem-lab/configmap-7d9f8c569f-xxq4j
  - Pod triagem-lab/configmap-7d9f8c569f-xxq4j existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-xxq4j, container app

O container app não inicia: ele referencia ConfigMap app-settings, que não foi encontrado no namespace triagem-lab.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/7/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Próximos passos (os comandos só leem):

- confira se o ConfigMap app-settings existe no namespace: `kubectl -n triagem-lab get configmap app-settings`
- se uma etapa do deploy o cria (Helm, Kustomize, External Secrets ou outro operador), confira essa etapa para este namespace; a triagem não lê ConfigMaps nem Secrets
- veja se a referência veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/configmap`

## Fatos principais

- container app em waiting: CreateContainerConfigError
- 2026-12-22 13:29:40: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:29:40: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:56: Pod/configmap-7d9f8c569f-xxq4j: Failed 117x; última mensagem: Error: configmap "app-settings" not found

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 13:29:40
- Owner: Deployment/configmap (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/configmap-7d9f8c569f (revisão 1, criado em 2026-12-22 13:29:40, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CreateContainerConfigError) | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted), `DB_HOST` (configMap app-settings/db-host)
  - logs: nunca iniciou (CreateContainerConfigError); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/configmap-7d9f8c569f-xxq4j | pod criado |
| 2026-12-22 13:29:40 | Pod/configmap-7d9f8c569f-xxq4j | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-xxq4j to triagem-worker |
| 2026-12-22 13:29:40 | Pod/configmap-7d9f8c569f-xxq4j | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:40 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-xxq4j |
| 2026-12-22 13:29:51 | Pod/configmap-7d9f8c569f-xxq4j | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.657s (11.164s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:54:42 | Pod/configmap-7d9f8c569f-xxq4j | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (115x, primeiro em 2026-12-22 13:29:52) |
| 2026-12-22 13:54:56 | Pod/configmap-7d9f8c569f-xxq4j | [Warning] Failed: Error: configmap "app-settings" not found (117x, primeiro em 2026-12-22 13:29:51) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
