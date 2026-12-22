# Evidências: pod triagem-lab/sandbox-865b6874bf-6b7pn

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 20:21:22
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.10.1
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-6b7pn`, resolvido como Pod triagem-lab/sandbox-865b6874bf-6b7pn
  - Pod triagem-lab/sandbox-865b6874bf-6b7pn existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-6b7pn

O pod não inicia: há 4 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c66349d0ce1c37d5e4145da285b5b859e8c1fdc2bbd94b690908f26034d141e3": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-22T23:16:55Z`
- `evidence.json` `/collectedAt`: `2026-12-22T23:21:22Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos só leem):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-6b7pn -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-6b7pn`

## Fatos principais

- 2026-12-22 20:16:55: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 20:16:55: condição Ready=False (ContainersNotReady)
- 2026-12-22 20:16:55: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:21:19: Pod/sandbox-865b6874bf-6b7pn: FailedCreatePodSandBox 21x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 908f26034d141e3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 20:16:55
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-22 20:16:55, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 20:16:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 20:16:55 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 20:16:55 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:52 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-f8wb9 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-t2xxn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-dg4rf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-dfhfb | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-kst2j | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-6b7pn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-4mbzw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 20:16:42 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 20:16:52 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | pod criado |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-6b7pn to triagem-worker2 |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f98860e6ded7ee19f25f585a94fd6cbe435758abaa923fdd0fba6cb654936700": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:16:55 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-6b7pn |
| 2026-12-22 20:17:07 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ab765c37a23d326fc66c73f6058f6450ee83de788f4c1e8ba4942e5a0cb7acd7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:20 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "078df529e54cf337b4cfb8c8bde698df08e654dffbc94db39e106b8d6846aaad": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:32 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "eb2a4ba8b80280b88ab97aa9d2661dee9f7ebee5351d1b79895377d0f78051c8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:45 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ee4e87ff1de36262724a0ea1452b562422e305429283652f17907944261f3a5d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:56 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f2852617881e3dee49d14c2591fca9edc03528137c63f6d70cf1f4c821224512": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:10 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ffcb8db5101b7cf07b47f89b6d89231e05ff49c2eacdcb62af87448df1f4e83a": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:24 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "35671faab5d8e6b0b03ee2b913dc23ca831eeea65ecb6e3383b21e01591224fc": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:38 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "842c36bd768f23ef9ada1886cad7fd0f3609199a1f948d872ce0853f5ca756d5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:21:19 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c66349d0ce1c37d5e4145da285b5b859e8c1fdc2bbd94b690908f26034d141e3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (12x, primeiro em 2026-12-22 20:18:50) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
