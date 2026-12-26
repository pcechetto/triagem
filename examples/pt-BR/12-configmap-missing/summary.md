# Evidências: pod triagem-lab/configmap-7d9f8c569f-r5s7c

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/configmap-7d9f8c569f-r5s7c`, resolvido como Pod triagem-lab/configmap-7d9f8c569f-r5s7c
  - Pod triagem-lab/configmap-7d9f8c569f-r5s7c existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (CreateContainerConfigError))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 22x em Pod/configmap-7d9f8c569f-r5s7c, último em 2026-12-26 16:08:07
- Log de `app`: nunca iniciou (CreateContainerConfigError); sem logs

### Fatos principais

- container app em waiting: CreateContainerConfigError: configmap "app-settings" not found
- 2026-12-26 16:03:31: condição Ready=False (ContainersNotReady)
- 2026-12-26 16:03:31: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:08:07: Pod/configmap-7d9f8c569f-r5s7c: Failed 22x; última mensagem: Error: configmap "app-settings" not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-r5s7c, container app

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
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 16:03:31
- Owner: Deployment/configmap (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/configmap-7d9f8c569f (revisão 1, criado em 2026-12-26 16:03:31, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:31 |  |
| Initialized | True |  | 2026-12-26 16:03:31 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 16:03:31 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:31 | Pod/configmap-7d9f8c569f-r5s7c | pod criado |
| 2026-12-26 16:03:31 | Pod/configmap-7d9f8c569f-r5s7c | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-r5s7c to triagem-worker |
| 2026-12-26 16:03:31 | Pod/configmap-7d9f8c569f-r5s7c | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 16:03:31 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-r5s7c |
| 2026-12-26 16:03:40 | Pod/configmap-7d9f8c569f-r5s7c | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 966ms (8.555s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 16:08:07 | Pod/configmap-7d9f8c569f-r5s7c | [Warning] Failed: Error: configmap "app-settings" not found (22x, primeiro em 2026-12-26 16:03:40) |
| 2026-12-26 16:08:07 | Pod/configmap-7d9f8c569f-r5s7c | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (21x, primeiro em 2026-12-26 16:03:40) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
