# Evidências: pod triagem-lab/sandbox-865b6874bf-gfcfn

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:07
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-gfcfn`, resolvido como Pod triagem-lab/sandbox-865b6874bf-gfcfn
  - Pod triagem-lab/sandbox-865b6874bf-gfcfn existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 20x em Pod/sandbox-865b6874bf-gfcfn, último em 2027-01-01 22:42:53
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2027-01-01 22:38:40: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2027-01-01 22:38:40: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:38:40: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:42:53: Pod/sandbox-865b6874bf-gfcfn: FailedCreatePodSandBox 20x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 7ec8fa65d8d8ce9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-gfcfn

O pod não inicia: há 4 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "33999ae98e1d8b57bd1a75ed5658d9e0eb40bef1d980a3fbb7ec8fa65d8d8ce9": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2027-01-02T01:38:40Z`
- `evidence.json` `/collectedAt`: `2027-01-02T01:43:07Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-gfcfn -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-gfcfn`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2027-01-01 22:38:40
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2027-01-01 22:38:40, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2027-01-01 22:38:40 | no pod sandbox exists |
| Initialized | True |  | 2027-01-01 22:38:40 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:40 |  |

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
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-926br | Running | 0/1 | 3 | OOMKilled | 32 Mi |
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
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | pod criado |
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-gfcfn to triagem-worker2 |
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5ede6aa4b7e729ea73776fef19cde0563a349740fca1032cf81fc2bd4e7ccea1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:38:40 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-gfcfn |
| 2027-01-01 22:38:52 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2772f303c138d3161352023aa25bbcfc387047a2822a4575bcfaa81b5fc84869": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:05 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d6e4fe7a6e5704010350bc754152db4afed273048ddeb65edc5955962351571c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:16 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6014e22a31c746469994c462ba2b8725bf47d906d4cf567042805a63ab815665": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:29 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "50d00844a47f503e876fc03194d12083355c5cb8f641d9b624f8f7a46a844047": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:40 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c851025715599945c1a33e1b0b2ff8ea3690bd732cd2ba5eef5efed63dfaf3b5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:53 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "866adffc2f63c05954c36c4a1479bce2d1da89a95ebc62b8e17b1d5b42b5a8f0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:40:04 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "af17d7f44710f96e67073ebb301b5dbd72a074a1e0aff0a20552c7e6435be522": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:40:18 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1dc2e1a273f55719cab02d302678b8fb2254e485d6231b6f2e0df627a8320845": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:42:53 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "33999ae98e1d8b57bd1a75ed5658d9e0eb40bef1d980a3fbb7ec8fa65d8d8ce9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (11x, primeiro em 2027-01-01 22:40:30) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
