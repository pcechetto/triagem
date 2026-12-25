# Evidências: pod triagem-lab/configmap-7d9f8c569f-pz6gl

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 07:49:22
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.0
- Alvo recebido: `triagem-lab/configmap-7d9f8c569f-pz6gl`, resolvido como Pod triagem-lab/configmap-7d9f8c569f-pz6gl
  - Pod triagem-lab/configmap-7d9f8c569f-pz6gl existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CreateContainerConfigError))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 21x em Pod/configmap-7d9f8c569f-pz6gl, último em 2026-12-25 07:49:15
- Log de `app`: nunca iniciou (CreateContainerConfigError); sem logs

### Fatos principais

- container app em waiting: CreateContainerConfigError: configmap "app-settings" not found
- 2026-12-25 07:44:48: condição Ready=False (ContainersNotReady)
- 2026-12-25 07:44:48: condição ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:49:15: Pod/configmap-7d9f8c569f-pz6gl: Failed 21x; última mensagem: Error: configmap "app-settings" not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-pz6gl, container app

O container app não inicia: ele referencia ConfigMap app-settings, que não foi encontrado no namespace triagem-lab.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/6/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- confira se o ConfigMap app-settings existe no namespace: `kubectl -n triagem-lab get configmap app-settings`
- se uma etapa do deploy o cria (Helm, Kustomize, External Secrets ou outro operador), confira essa etapa para este namespace; a triagem não lê ConfigMaps nem Secrets
- veja se a referência veio com uma revisão nova: `kubectl -n triagem-lab rollout history deployment/configmap`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-25 07:44:48
- Owner: Deployment/configmap (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/configmap-7d9f8c569f (revisão 1, criado em 2026-12-25 07:44:48, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:48 |  |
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
| 2026-12-25 07:44:48 | Pod/configmap-7d9f8c569f-pz6gl | pod criado |
| 2026-12-25 07:44:48 | Pod/configmap-7d9f8c569f-pz6gl | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-pz6gl to triagem-worker2 |
| 2026-12-25 07:44:48 | Pod/configmap-7d9f8c569f-pz6gl | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 07:44:48 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-pz6gl |
| 2026-12-25 07:44:59 | Pod/configmap-7d9f8c569f-pz6gl | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.073s (11.194s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 07:49:15 | Pod/configmap-7d9f8c569f-pz6gl | [Warning] Failed: Error: configmap "app-settings" not found (21x, primeiro em 2026-12-25 07:44:59) |
| 2026-12-25 07:49:15 | Pod/configmap-7d9f8c569f-pz6gl | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (20x, primeiro em 2026-12-25 07:45:00) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
