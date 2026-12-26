# Evidências: pod triagem-lab/sandbox-865b6874bf-8vhxs

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:09:11
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-8vhxs`, resolvido como Pod triagem-lab/sandbox-865b6874bf-8vhxs
  - Pod triagem-lab/sandbox-865b6874bf-8vhxs existe

## O que foi observado

- Fase: Pending, no nó triagem-worker
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 19x em Pod/sandbox-865b6874bf-8vhxs, último em 2026-12-26 13:09:02
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-26 13:05:10: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 13:05:10: condição Ready=False (ContainersNotReady)
- 2026-12-26 13:05:10: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:09:02: Pod/sandbox-865b6874bf-8vhxs: FailedCreatePodSandBox 19x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 145d6aafc85c11b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-8vhxs

O pod não inicia: há 4 min o nó triagem-worker não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "64031e08ac78c09c9a1ba903f93467375ff40b2a1f150057b145d6aafc85c11b": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-26T16:05:10Z`
- `evidence.json` `/collectedAt`: `2026-12-26T16:09:11Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-8vhxs -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-8vhxs`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 13:05:10
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-26 13:05:10, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 13:05:10 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 13:05:10 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:05:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:05:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 13:05:10 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:08 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bkgtz | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-pc5q9 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-hxbm9 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-hsvvv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-j7kqx | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-wtvnw | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-8vhxs | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-hlps2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:04:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 13:05:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 13:05:10 | Pod/sandbox-865b6874bf-8vhxs | pod criado |
| 2026-12-26 13:05:10 | Pod/sandbox-865b6874bf-8vhxs | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-8vhxs to triagem-worker |
| 2026-12-26 13:05:10 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "712a05a21102df77ad671c189b5d896e1aed8a86df691b4b57267c3f39c670b6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:05:10 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-8vhxs |
| 2026-12-26 13:05:24 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "20fb24cb6630c74fb5a2fdccf343e7ffbd18e044fc8c63c11151e4420da890ea": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:05:36 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "af2b4c682dc17d7530e17464adb4ab5436f25d57bac1b579009a02add3f123ab": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:05:49 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7e26f0319342858b794a2d095699adff63edab14b6d7c8f4f821f919e42aa914": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:06:02 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "201c25d785efe57dd69519f2ceb30006c86fb47719bfe9f2f83a529dd0155d34": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:06:15 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e00bedc08a755d58d0becdc6ea93a4f0b98fc9a93d2f83e5d0ce7178652e5fec": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:06:27 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d326878c326baca3c495b31532a1f519e1e2faae16945299b291d5f51a87950a": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:06:40 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7aca4e2760f223943fdd370d92b286050339235b2209e94c7b9815ec63d333ed": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:06:55 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f2d7909a8d1d05bcabc3291c6ca58f3f27b184dab03bcf249f4bc22d73b3cf21": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 13:09:02 | Pod/sandbox-865b6874bf-8vhxs | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "64031e08ac78c09c9a1ba903f93467375ff40b2a1f150057b145d6aafc85c11b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (10x, primeiro em 2026-12-26 13:07:10) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
