# Evidências: pod triagem-lab/sandbox-865b6874bf-f9ctg

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:20:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-f9ctg`, resolvido como Pod triagem-lab/sandbox-865b6874bf-f9ctg
  - Pod triagem-lab/sandbox-865b6874bf-f9ctg existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 21x em Pod/sandbox-865b6874bf-f9ctg, último em 2026-12-24 18:20:34
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-24 18:16:10: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 18:16:10: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:16:10: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:34: Pod/sandbox-865b6874bf-f9ctg: FailedCreatePodSandBox 21x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 683486d4b97c941": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-f9ctg

O pod não inicia: há 4 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1f807b157fd7123cbd93eeb0cd0373b3b3fbcaad324cf5d79683486d4b97c941": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T21:16:10Z`
- `evidence.json` `/collectedAt`: `2026-12-24T21:20:36Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-f9ctg -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-f9ctg`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 18:16:10
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-24 18:16:10, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 18:16:10 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 18:16:10 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:10 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:10 | Pod/sandbox-865b6874bf-f9ctg | pod criado |
| 2026-12-24 18:16:10 | Pod/sandbox-865b6874bf-f9ctg | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-f9ctg to triagem-worker |
| 2026-12-24 18:16:10 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-f9ctg |
| 2026-12-24 18:16:11 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "727090f645678fab7d6ccf59e7aa09ff6861de0a512c60e0134497f76a317194": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:16:25 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1593b90bfe23360cd41fcd08089a86b6fb2d3287b522da2dcc6d7d2878d9493b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:16:36 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7b35540bc554e3fb0ce55eb30cdd9348beb789b2dc6902f0ff981f1453f1c5f0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:16:50 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "27adbc9b6083f0c5c338daa0029574d5134a61e3fff3ad700035e08bababa207": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:17:02 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "18ac0d645c429bd147b01c70e7a268d4d256c67224fa53064814a0904fae0c52": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:17:16 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "21e61e9962d0e42d6614d336d27bd638a0a573e8668db3dccf7e7446a59baa2e": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:17:31 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "56d4388d0dc5825d0618299388043b63ca1936ed23f9b73ce3d82d5470f221af": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:17:44 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "65c38a09ccdace74a90dfb46e36274271a4291b4422946580da20b5c094edcee": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:17:56 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "4917d8fabfb16fabf97c46b854fc0ad37cf5bcb8c5e973b3604500dd2dd17085": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 18:20:34 | Pod/sandbox-865b6874bf-f9ctg | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1f807b157fd7123cbd93eeb0cd0373b3b3fbcaad324cf5d79683486d4b97c941": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (12x, primeiro em 2026-12-24 18:18:08) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
