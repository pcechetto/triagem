# Evidências: pod triagem-lab/configmap-7d9f8c569f-c74fk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:26
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/configmap-7d9f8c569f-c74fk`, resolvido como Pod triagem-lab/configmap-7d9f8c569f-c74fk
  - Pod triagem-lab/configmap-7d9f8c569f-c74fk existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CreateContainerConfigError))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 24x em Pod/configmap-7d9f8c569f-c74fk, último em 2026-12-24 19:58:25
- Log de `app`: nunca iniciou (CreateContainerConfigError); sem logs

### Fatos principais

- container app em waiting: CreateContainerConfigError
- 2026-12-24 19:53:08: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:53:08: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:25: Pod/configmap-7d9f8c569f-c74fk: Failed 24x; última mensagem: Error: configmap "app-settings" not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-c74fk, container app

O container app não inicia: ele referencia ConfigMap app-settings, que não foi encontrado no namespace triagem-lab.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/6/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Próximos passos (os comandos só leem):

- confira se o ConfigMap app-settings existe no namespace: `kubectl -n triagem-lab get configmap app-settings`
- se uma etapa do deploy o cria (Helm, Kustomize, External Secrets ou outro operador), confira essa etapa para este namespace; a triagem não lê ConfigMaps nem Secrets
- veja se a referência veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/configmap`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/configmap (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/configmap-7d9f8c569f (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/configmap-7d9f8c569f-c74fk | pod criado |
| 2026-12-24 19:53:08 | Pod/configmap-7d9f8c569f-c74fk | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-c74fk to triagem-worker2 |
| 2026-12-24 19:53:08 | Pod/configmap-7d9f8c569f-c74fk | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:08 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-c74fk |
| 2026-12-24 19:53:44 | Pod/configmap-7d9f8c569f-c74fk | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 29.207s (35.643s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:58:25 | Pod/configmap-7d9f8c569f-c74fk | [Warning] Failed: Error: configmap "app-settings" not found (24x, primeiro em 2026-12-24 19:53:44) |
| 2026-12-24 19:58:25 | Pod/configmap-7d9f8c569f-c74fk | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (23x, primeiro em 2026-12-24 19:53:45) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
