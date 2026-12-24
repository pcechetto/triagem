# Evidências: pod triagem-lab/sandbox-865b6874bf-nv55z

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 23:11:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.12.0
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-nv55z`, resolvido como Pod triagem-lab/sandbox-865b6874bf-nv55z
  - Pod triagem-lab/sandbox-865b6874bf-nv55z existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-nv55z

O pod não inicia: há 3 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c7d2100e6ede21e248aefd5248cb46ab9d1a6a03bafbf40108a785fdb8758d6c": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T02:08:09Z`
- `evidence.json` `/collectedAt`: `2026-12-24T02:11:14Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-nv55z -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-nv55z`

## Fatos principais

- 2026-12-23 23:08:09: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-23 23:08:09: condição Ready=False (ContainersNotReady)
- 2026-12-23 23:08:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 23:11:02: Pod/sandbox-865b6874bf-nv55z: FailedCreatePodSandBox 15x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 8a785fdb8758d6c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-23 23:08:09
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-23 23:08:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (ContainerCreating); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-23 23:08:09 | no pod sandbox exists |
| Initialized | True |  | 2026-12-23 23:08:09 |  |
| Ready | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 23:08:09 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 23:07:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 23:07:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 23:07:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 23:08:04 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-57cl4 | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-cvrbv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-bbtmq | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-v5q5r | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-ll7df | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-nv55z | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-2cvrj | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 23:07:54 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 23:08:04 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 23:08:09 | Pod/sandbox-865b6874bf-nv55z | pod criado |
| 2026-12-23 23:08:09 | Pod/sandbox-865b6874bf-nv55z | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-nv55z to triagem-worker |
| 2026-12-23 23:08:09 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-nv55z |
| 2026-12-23 23:08:10 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "805de93885db3f97a1244db6aead213fb5dae28bb0e673f4f44b255585974742": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:20 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5a2aeef44eb60dc7daaf08f779db4506c3f796f89440cf1bf8781df7ea82d298": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:33 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9f10e72d1111562773638ae064dee7066be3eb0447b7805c32d2d289b89fa1b3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:47 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9c9ef07057a9cfc8a3fc0a39ae8086453380a3a81d952e137e41c264f3a2072f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:58 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "813e62b3f18b65db168c43f0f711ee7ba1fc0e1ea4fa06a9a87b41646a7d99a2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:11 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2cd7935261772a6958b994fd04fe2873f619e403dd8256f2fe0903e19759fb9c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:23 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c851b8252bb725b775f2374fe0c20960ea303eff46f72ffa76733324add2a46d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:36 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "184751ec48023db67f5ab578a45631cdbfdd9a66d454846829b292810fa03832": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:49 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "cca7f33ec5f8b3616f54d300b7752d1ea39be129d2b5130b26d46716f099e7b4": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:11:02 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c7d2100e6ede21e248aefd5248cb46ab9d1a6a03bafbf40108a785fdb8758d6c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (6x, primeiro em 2026-12-23 23:10:00) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
