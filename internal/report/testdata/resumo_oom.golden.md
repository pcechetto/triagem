# Evidências: pod lab/oomkill-abc

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 12:10:00
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `kind-triagem`
- Versão do cluster: v1.35.0
- Versão do triagem: teste

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: worker-1
- QoS: Burstable
- Criado em: 2026-12-14 12:00:00
- Owner: Deployment/oomkill (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-rs (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 3 | OOMKilled, exit 137, fim 2026-12-14 12:02:03 | cpu=50m, memory=32Mi | memory=64Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| ContainersReady | False | ContainersNotReady | 2026-12-14 12:02:00 | containers with unready status: [app] |

## Nó do pod: worker-1

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Ready | True | KubeletReady | - |  |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| memory | 4Gi | 2Gi | 50.0% | 3Gi | 75.0% |

### Pods do nó (por restarts)

| Pod | Fase | Prontos | Restarts | Reason recente |
|---|---|---|---|---|
| lab/oomkill-abc | Running | 0/1 | 3 | OOMKilled |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 12:00:00 | Pod/oomkill-abc | pod criado |
| 2026-12-14 12:02:00 | container/app | execução anterior iniciou |
| 2026-12-14 12:02:03 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-14 12:02:03 |
| 2026-12-14 12:09:00 | Pod/oomkill-abc | [Warning] BackOff: Back-off restarting failed container app \| pipe (5x, primeiro em 2026-12-14 12:03:00) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução anterior (previous)

Últimas 1 linhas. Completo em `bruto/logs/app.previous.log` (40 bytes).

````
2026-12-14T15:02:01Z alocando memória
````

## Lacunas da coleta

- log atual do container app indisponível: waiting
- métricas de Pod/oomkill-abc: metrics-server indisponível ou sem dados
