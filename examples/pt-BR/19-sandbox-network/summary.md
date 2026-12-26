# Evidências: pod triagem-lab/sandbox-865b6874bf-ld7m2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/sandbox-865b6874bf-ld7m2`, resolvido como Pod triagem-lab/sandbox-865b6874bf-ld7m2
  - Pod triagem-lab/sandbox-865b6874bf-ld7m2 existe

## O que foi observado

- Fase: Pending, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: FailedCreatePodSandBox 22x em Pod/sandbox-865b6874bf-ld7m2, último em 2026-12-26 16:07:58
- Log de `app`: nunca iniciou (ContainerCreating); sem logs

### Fatos principais

- 2026-12-26 16:03:32: condição PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 16:03:32: condição Ready=False (ContainersNotReady)
- 2026-12-26 16:03:32: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:07:58: Pod/sandbox-865b6874bf-ld7m2: FailedCreatePodSandBox 22x; última mensagem: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 85bd04d5d481a6d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodSandboxFailing: Pod/sandbox-865b6874bf-ld7m2

O pod não inicia: há 4 min o nó triagem-worker2 não consegue criar o sandbox dele, que guarda a rede do pod e vem antes de qualquer container: a anotação de banda do pod não é válida (resource is unreasonably small (< 1kbit)).

Evidências:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc98f4992284795cdb718852ab45e9aa34a8c04c5d0f738dd85bd04d5d481a6d": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-26T19:03:32Z`
- `evidence.json` `/collectedAt`: `2026-12-26T19:08:09Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as anotações do pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-ld7m2 -o jsonpath='{.metadata.annotations}'`
- corrija kubernetes.io/ingress-bandwidth ou kubernetes.io/egress-bandwidth no template do pod: uma quantidade de bits por segundo, como 10M
- veja os eventos do pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-ld7m2`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 16:03:32
- Owner: Deployment/sandbox (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/sandbox-865b6874bf (revisão 1, criado em 2026-12-26 16:03:32, réplicas prontas 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 16:03:32 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 16:03:32 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:32 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:32 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 16:03:32 |  |

## Nó do pod: triagem-worker2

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
| cpu | 4 | 310m | 7.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/rollout-657959664b-8mddt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-95kns | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bjr4f | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-f7xrb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gsnqj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-hl76r | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tqzmb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-22blk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-pvddz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-9zt7k | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-h95fc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-d8qh7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-ghdrn | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xhjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8p5hw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9qww9 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cdqtg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dbmg4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-g7mfh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-r7v8p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vkzvq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vzncs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-ld7m2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fbrpq | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | pod criado |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-ld7m2 to triagem-worker2 |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "85c67a00849724f626d5cceefd16457044d95a39e460b6ceb3d23cbcb2fc53c9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:03:32 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-ld7m2 |
| 2026-12-26 16:03:46 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "35c73e791eac3c244fc95d1bf5ea1264d4709e9a6124b55fe88a3071b7d3df70": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:03:57 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "976af4a41bc7ae5ce7e52f9e977b0fcf3accd731eb6988cb09690c3632476be0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:09 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "61154be2d7cee41c4bd0fef3eba26641a1931aac2c2d56b996cd8ad0339af868": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:20 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "089272748a5cf8990ffd0bd3ef3d231c18734354796bb017a8f6f91924b8ddd0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:32 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc3c3aeaba8007311359926ec1466f580f4188714bcae8cb53ac3e2922faee96": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:46 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9b4b0055959b18617c87b966d99cc2a3569649a1bc54165681f9d3a850b7dedb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:05:01 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c417b7ba606c85ab7499cedc55b9bcaa68983338099dfdc13527ef85ffa10aa6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:05:13 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "75c19d9fa9f2cff8de3963e3f168e2053ed8c270befdc794af1bf4a1cad7cfbb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:07:58 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc98f4992284795cdb718852ab45e9aa34a8c04c5d0f738dd85bd04d5d481a6d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (13x, primeiro em 2026-12-26 16:05:28) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
