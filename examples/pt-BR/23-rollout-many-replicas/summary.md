# Evidências: deploy triagem-lab/rollout

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:49:55
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/rollout`, resolvido como Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout não existe
  - Deployment triagem-lab/rollout existe

## O que foi observado

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Condições do Deployment: Available=True, Progressing=True
- Pods do Deployment: 35; coletados: 5
- Pods com container em espera (CrashLoopBackOff): 14; por nó: triagem-worker (7), triagem-worker2 (7); revisão 2
- Pods prontos: 21, revisão 1
- Pod `rollout-657959664b-52rhm`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 17:48:42
- Pod `rollout-657959664b-6d25p`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 17:48:38
- Pod `rollout-657959664b-6rqnl`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 17:48:49
- Pod `rollout-657959664b-77mvc`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 17:48:43
- Pod `rollout-657959664b-bjgs2`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 17:48:45
- Eventos Warning: Unhealthy 5x em Pod/rollout-657959664b-52rhm, último em 2026-12-26 17:48:42; BackOff 12x em Pod/rollout-657959664b-52rhm, último em 2026-12-26 17:49:49; Unhealthy 6x em Pod/rollout-657959664b-6d25p, último em 2026-12-26 17:48:38; BackOff 12x em Pod/rollout-657959664b-6d25p, último em 2026-12-26 17:49:47; Unhealthy 5x em Pod/rollout-657959664b-6rqnl, último em 2026-12-26 17:48:49; BackOff 10x em Pod/rollout-657959664b-6rqnl, último em 2026-12-26 17:48:51; Unhealthy 6x em Pod/rollout-657959664b-77mvc, último em 2026-12-26 17:48:43; BackOff 10x em Pod/rollout-657959664b-77mvc, último em 2026-12-26 17:48:45; Unhealthy 6x em Pod/rollout-657959664b-bjgs2, último em 2026-12-26 17:48:45; BackOff 11x em Pod/rollout-657959664b-bjgs2, último em 2026-12-26 17:48:47
- Log de `app` (Pod/rollout-657959664b-52rhm): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-52rhm): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-6d25p): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-6d25p): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-6rqnl): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-6rqnl): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-77mvc): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-77mvc): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-bjgs2): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-bjgs2): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- deployment com 21 de 28 réplicas prontas
- 2026-12-26 17:45:45: revisão atual 2 criada (app=busybox:1.36)
- 2026-12-26 17:48:42: pod rollout-657959664b-52rhm: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-52rhm: container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:42: Pod/rollout-657959664b-52rhm: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:38: pod rollout-657959664b-6d25p: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-6d25p: container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:38: Pod/rollout-657959664b-6d25p: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:49: pod rollout-657959664b-6rqnl: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-6rqnl: container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:49: Pod/rollout-657959664b-6rqnl: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:43: pod rollout-657959664b-77mvc: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-77mvc: container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:43: Pod/rollout-657959664b-77mvc: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:45: pod rollout-657959664b-bjgs2: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-bjgs2: container app em waiting: CrashLoopBackOff
- 2026-12-26 17:48:45: Pod/rollout-657959664b-bjgs2: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-52rhm, rollout-657959664b-6d25p, rollout-657959664b-6rqnl, rollout-657959664b-77mvc, rollout-657959664b-bjgs2: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

As evidências e os próximos passos abaixo são os do pod rollout-657959664b-52rhm; os outros pods têm os seus em `pods/<pod>/summary.md`.

Evidências:

- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-52rhm/raw/logs/app.previous.log` `L2`: `2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-52rhm -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-52rhm`

## Deployment

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Revisão atual: 2
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 17:45:21

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 17:45:45 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 17:45:22 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 17:45:45 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 17:45:22 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Com container em espera (CrashLoopBackOff) | 2 | triagem-worker | 7 |
| Com container em espera (CrashLoopBackOff) | 2 | triagem-worker2 | 7 |
| Prontos | 1 | 2 nós | 21 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 14 de 35; coletados 5, primeiro o mais grave de cada estado, depois de cada revisão e nó (--max-pods).

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-52rhm/summary.md](pods/rollout-657959664b-52rhm/summary.md) |
| rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-6d25p/summary.md](pods/rollout-657959664b-6d25p/summary.md) |
| rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-6rqnl/summary.md](pods/rollout-657959664b-6rqnl/summary.md) |
| rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-77mvc/summary.md](pods/rollout-657959664b-77mvc/summary.md) |
| rollout-657959664b-bjgs2 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-bjgs2/summary.md](pods/rollout-657959664b-bjgs2/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 17:45:22 | Deployment/rollout | condição Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 17:45:22 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-ftl6n |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-n6dj4 |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-d6tlp |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-2xbbv |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-fmlwv |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-qmphg |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5qxbd |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-pgr2t |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-hgq4g |
| 2026-12-26 17:45:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-7mq4p (16x, primeiro em 2026-12-26 17:45:25) |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | ReplicaSet criado (revisão 2: app=busybox:1.36) |
| 2026-12-26 17:45:45 | Deployment/rollout | condição Available=True (MinimumReplicasAvailable) |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jf4vb |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-ll45p |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-dmpcg |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-52rhm |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-xglch |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bnsw4 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-77mvc |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjgs2 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-t24xx |
| 2026-12-26 17:45:46 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-s8x5n (5x, primeiro em 2026-12-26 17:45:45) |

## Lacunas da coleta

- pods rollout-657959664b-52rhm, rollout-657959664b-6d25p, rollout-657959664b-6rqnl, rollout-657959664b-77mvc, rollout-657959664b-bjgs2: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
