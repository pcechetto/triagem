# Evidências: deploy triagem-lab/rollout

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/rollout`, resolvido como Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout não existe
  - Deployment triagem-lab/rollout existe

## O que foi observado

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Condições do Deployment: Available=True, Progressing=True
- Pods do Deployment: 35; coletados: 5
- Pods com container em espera (CrashLoopBackOff): 14; por nó: triagem-worker (7), triagem-worker2 (7); revisão 2
- Pods prontos: 21, revisão 1
- Pod `rollout-657959664b-4k4ts`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2027-01-01 22:41:54
- Pod `rollout-657959664b-7bn9d`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2027-01-01 22:42:02
- Pod `rollout-657959664b-7crb8`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2027-01-01 22:42:03
- Pod `rollout-657959664b-7wnw6`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2027-01-01 22:41:48
- Pod `rollout-657959664b-7xsn7`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2027-01-01 22:42:02
- Eventos Warning: Unhealthy 5x em Pod/rollout-657959664b-4k4ts, último em 2027-01-01 22:41:54; BackOff 13x em Pod/rollout-657959664b-4k4ts, último em 2027-01-01 22:43:01; Unhealthy 6x em Pod/rollout-657959664b-7bn9d, último em 2027-01-01 22:42:02; BackOff 10x em Pod/rollout-657959664b-7bn9d, último em 2027-01-01 22:42:04; Unhealthy 6x em Pod/rollout-657959664b-7crb8, último em 2027-01-01 22:42:03; BackOff 10x em Pod/rollout-657959664b-7crb8, último em 2027-01-01 22:42:05; Unhealthy 6x em Pod/rollout-657959664b-7wnw6, último em 2027-01-01 22:41:48; BackOff 12x em Pod/rollout-657959664b-7wnw6, último em 2027-01-01 22:43:05; Unhealthy 6x em Pod/rollout-657959664b-7xsn7, último em 2027-01-01 22:42:02; BackOff 10x em Pod/rollout-657959664b-7xsn7, último em 2027-01-01 22:42:04
- Log de `app` (Pod/rollout-657959664b-4k4ts): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-4k4ts): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-7bn9d): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-7bn9d): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-7crb8): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-7crb8): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-7wnw6): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-7wnw6): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-7xsn7): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-7xsn7): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- deployment com 21 de 28 réplicas prontas
- 2027-01-01 22:39:02: revisão atual 2 criada (app=busybox:1.36)
- 2027-01-01 22:41:48 a 2027-01-01 22:42:03: pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: container app: último término Error, exit 1; 5 restart(s)
- pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: container app em waiting: CrashLoopBackOff
- 2027-01-01 22:41:48 a 2027-01-01 22:42:03: pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: Unhealthy 5 a 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

As evidências e os próximos passos abaixo são os do pod rollout-657959664b-4k4ts; os outros pods têm os seus em `pods/<pod>/summary.md`.

Evidências:

- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-4k4ts/raw/logs/app.previous.log` `L2`: `2027-01-02T01:41:54.860864765Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-4k4ts -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-4k4ts`

## Deployment

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Revisão atual: 2
- Estratégia: RollingUpdate
- Criado em: 2027-01-01 22:38:39

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2027-01-01 22:39:02 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2027-01-01 22:38:40 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2027-01-01 22:39:02 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2027-01-01 22:38:40 |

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
| rollout-657959664b-4k4ts | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-4k4ts/summary.md](pods/rollout-657959664b-4k4ts/summary.md) |
| rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7bn9d/summary.md](pods/rollout-657959664b-7bn9d/summary.md) |
| rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7crb8/summary.md](pods/rollout-657959664b-7crb8/summary.md) |
| rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7wnw6/summary.md](pods/rollout-657959664b-7wnw6/summary.md) |
| rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7xsn7/summary.md](pods/rollout-657959664b-7xsn7/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2027-01-01 22:38:40 | Deployment/rollout | condição Progressing=True (ReplicaSetUpdated) |
| 2027-01-01 22:38:40 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-4b8rk |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-kn5mc |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9v48h |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6dbnq |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-h4k75 |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-cflcq |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-lwlns |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-qjrwq |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-rpqc4 |
| 2027-01-01 22:38:43 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-gsbmb (16x, primeiro em 2027-01-01 22:38:43) |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | ReplicaSet criado (revisão 2: app=busybox:1.36) |
| 2027-01-01 22:39:02 | Deployment/rollout | condição Available=True (MinimumReplicasAvailable) |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-4k4ts |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-zttfq |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-w7pgf |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7xsn7 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7bn9d |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-x7np4 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-j66jn |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-gvbxp |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-twmr8 |
| 2027-01-01 22:39:03 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-7wnw6 (5x, primeiro em 2027-01-01 22:39:02) |

## Lacunas da coleta

- pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
