# Evidências: pod lab/oomkill-abc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-14 12:10:00
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `kind-triagem`
- Versão do cluster: v1.35.0
- Versão do triagem: teste

## O que foi observado

- Fase: Running, no nó worker-1
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 3
- Último término: `app` OOMKilled, exit 137, fim 2026-12-14 12:02:03
- Condições do pod em False: ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 5x em Pod/oomkill-abc, último em 2026-12-14 12:09:00
- Log de `app`: vazio
- Log da execução anterior de `app`: 52 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- 2026-12-14 12:02:03: container app: último término OOMKilled, exit 137; 3 restart(s)
- container app em waiting: CrashLoopBackOff

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-abc, container app

O container app foi morto por usar mais memória que o limite (64Mi), há 7 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-14T15:02:03Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `3`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n lab top pod oomkill-abc --containers`
- veja o que o container fez antes de ser morto: `kubectl -n lab logs oomkill-abc -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: worker-1
- QoS: Burstable
- Criado em: 2026-12-14 12:00:00
- Owner: Deployment/oomkill (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-rs (revisão 3, criado em 2026-12-14 12:00:00, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 3 | OOMKilled, exit 137, fim 2026-12-14 12:02:03 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:0123456789ab`)
  - liveness: httpGet http :8080/actuator/health (início 30s, período 10s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `DB_URL` (secret db/url)
  - logs: log atual vazio

### PersistentVolumeClaims

| Volume | Claim | Fase | StorageClass | Modos de acesso | Pedido | PersistentVolume |
|---|---|---|---|---|---|---|
| cache | oomkill-cache | Bound | standard | ReadWriteOnce | 1Gi | pvc-0a1b2c |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| ContainersReady | False | ContainersNotReady | 2026-12-14 12:02:00 | containers with unready status: [app] |

## Nó do pod: worker-1

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0, Debian GNU/Linux 13 (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Ready | True | KubeletReady | - |  |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| memory | 5.8 Gi | 2.0 Gi | 34.6% | 3.0 Gi | 52.0% |

### Pods do nó (por restarts)

Listados: pods do namespace lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 41.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| lab/oomkill-abc | Running | 0/1 | 3 | OOMKilled | 32 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 12:00:00 | Pod/oomkill-abc | pod criado |
| 2026-12-14 12:02:00 | container/app | execução anterior iniciou |
| 2026-12-14 12:02:03 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-14 12:02:03 |
| 2026-12-14 12:09:00 | Pod/oomkill-abc | [Warning] BackOff: Back-off restarting failed container app \| pipe (5x, primeiro em 2026-12-14 12:03:00) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

52 linhas no total; abaixo as últimas 2 distintas (repetidas condensadas). Completo em `raw/logs/app.previous.log` (40 bytes).

Linhas de erro antes desse trecho:

````
L3: 2026-12-14T15:01:00Z ERROR falha ao conectar com password=[MASKED]
````

````
2026-12-14T15:01:30Z GET /healthz 200  [repeated 48 times]
2026-12-14T15:02:01Z alocando memória
````

## Lacunas da coleta

- log atual do container app indisponível: waiting
- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
