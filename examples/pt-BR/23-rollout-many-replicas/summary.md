# Evidências: deploy triagem-lab/rollout

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:15
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/rollout`, resolvido como Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout não existe
  - Deployment triagem-lab/rollout existe

## O que foi observado

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Condições do Deployment: Available=True, Progressing=True
- Pods do Deployment: 35; coletados: 5
- Pods com container em espera (CrashLoopBackOff): 14; por nó: triagem-worker (7), triagem-worker2 (7); revisão 2
- Pods prontos: 21, revisão 1
- Pod `rollout-657959664b-2k9m8`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 23:29:28
- Pod `rollout-657959664b-2x6xg`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 23:29:37
- Pod `rollout-657959664b-67hh9`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 23:29:54
- Pod `rollout-657959664b-6d85t`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 23:29:17
- Pod `rollout-657959664b-7h82b`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 23:29:24
- Eventos Warning: Unhealthy 6x em Pod/rollout-657959664b-2k9m8, último em 2026-12-26 23:29:28; BackOff 16x em Pod/rollout-657959664b-2k9m8, último em 2026-12-26 23:31:44; Unhealthy 6x em Pod/rollout-657959664b-2x6xg, último em 2026-12-26 23:29:37; BackOff 15x em Pod/rollout-657959664b-2x6xg, último em 2026-12-26 23:30:56; Failed 1x em Pod/rollout-657959664b-67hh9, último em 2026-12-26 23:24:18; Unhealthy 6x em Pod/rollout-657959664b-67hh9, último em 2026-12-26 23:29:54; BackOff 14x em Pod/rollout-657959664b-67hh9, último em 2026-12-26 23:31:04; Unhealthy 7x em Pod/rollout-657959664b-6d85t, último em 2026-12-26 23:29:17; BackOff 17x em Pod/rollout-657959664b-6d85t, último em 2026-12-26 23:32:07; Unhealthy 7x em Pod/rollout-657959664b-7h82b, último em 2026-12-26 23:29:24; BackOff 15x em Pod/rollout-657959664b-7h82b, último em 2026-12-26 23:32:11
- Log de `app` (Pod/rollout-657959664b-2k9m8): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-2k9m8): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-2x6xg): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-2x6xg): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-67hh9): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-67hh9): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-6d85t): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-6d85t): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-7h82b): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-7h82b): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- deployment com 21 de 28 réplicas prontas
- 2026-12-26 23:23:47: revisão atual 2 criada (app=busybox:1.36)
- 2026-12-26 23:29:17 a 2026-12-26 23:29:54: pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: container app: último término Error, exit 1; 6 restart(s)
- pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: container app em waiting: CrashLoopBackOff
- 2026-12-26 23:29:28 a 2026-12-26 23:29:54: pods rollout-657959664b-2k9m8, rollout-657959664b-67hh9: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 23:29:37: Pod/rollout-657959664b-2x6xg: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task 1a7eb075ef7066b09ae33d62323a70bd5c92e4971baf4aecc8f863ae838b5878 not found
- 2026-12-26 23:29:17: Pod/rollout-657959664b-6d85t: Unhealthy 7x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task e48f690ab966ff238ae66da4a3266913e4741c05d277dafeaba819fb995f2170 not found
- 2026-12-26 23:29:24: Pod/rollout-657959664b-7h82b: Unhealthy 7x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

As evidências e os próximos passos abaixo são os do pod rollout-657959664b-2k9m8; os outros pods têm os seus em `pods/<pod>/summary.md`.

Evidências:

- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/restartCount`: `6`
- `pods/rollout-657959664b-2k9m8/raw/logs/app.previous.log` `L2`: `2026-12-27T02:29:28.219869960Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-2k9m8 -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-2k9m8`

## Deployment

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Revisão atual: 2
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 23:23:22

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 23:29:16 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 23:23:24 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 23:23:47 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 23:23:24 |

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
| rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-2k9m8/summary.md](pods/rollout-657959664b-2k9m8/summary.md) |
| rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-2x6xg/summary.md](pods/rollout-657959664b-2x6xg/summary.md) |
| rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-67hh9/summary.md](pods/rollout-657959664b-67hh9/summary.md) |
| rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-6d85t/summary.md](pods/rollout-657959664b-6d85t/summary.md) |
| rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-7h82b/summary.md](pods/rollout-657959664b-7h82b/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 23:23:24 | Deployment/rollout | condição Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 23:23:24 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-vmw72 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6fq77 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5w9p2 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5vvv8 |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9s4rh |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-ftld6 |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-n8twb |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9swpp |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-v65qp |
| 2026-12-26 23:23:27 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-gqp7f (16x, primeiro em 2026-12-26 23:23:26) |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | ReplicaSet criado (revisão 2: app=busybox:1.36) |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 22 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 22 to 21 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7h82b |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-sg9zv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7k2gg |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-mh65h |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-cqpwr |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-fbh2k |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-tzdkv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-h7k56 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-2k9m8 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-67hh9 (5x, primeiro em 2026-12-26 23:23:47) |
| 2026-12-26 23:29:16 | Deployment/rollout | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
