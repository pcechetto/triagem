# Evidências: deploy triagem-lab/rollout

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/rollout`, resolvido como Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout não existe
  - Deployment triagem-lab/rollout existe

## O que foi observado

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Condições do Deployment: Available=True, Progressing=True
- Pods do Deployment: 35; coletados: 5
- Pods com container em espera (CrashLoopBackOff): 14; por nó: triagem-worker (7), triagem-worker2 (7); revisão 2
- Pods prontos: 21, revisão 1
- Pod `rollout-657959664b-2b2kc`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 16:06:41
- Pod `rollout-657959664b-8mddt`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 16:06:58
- Pod `rollout-657959664b-95kns`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 16:06:44
- Pod `rollout-657959664b-bjr4f`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 16:06:42
- Pod `rollout-657959664b-c2994`: Running, 0/1 prontos, 5 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 16:06:43
- Eventos Warning: Unhealthy 6x em Pod/rollout-657959664b-2b2kc, último em 2026-12-26 16:06:41; BackOff 12x em Pod/rollout-657959664b-2b2kc, último em 2026-12-26 16:07:50; Unhealthy 4x em Pod/rollout-657959664b-8mddt, último em 2026-12-26 16:06:58; BackOff 11x em Pod/rollout-657959664b-8mddt, último em 2026-12-26 16:07:00; Unhealthy 6x em Pod/rollout-657959664b-95kns, último em 2026-12-26 16:06:44; BackOff 11x em Pod/rollout-657959664b-95kns, último em 2026-12-26 16:08:09; Unhealthy 7x em Pod/rollout-657959664b-bjr4f, último em 2026-12-26 16:06:42; BackOff 11x em Pod/rollout-657959664b-bjr4f, último em 2026-12-26 16:08:06; Unhealthy 5x em Pod/rollout-657959664b-c2994, último em 2026-12-26 16:06:43; BackOff 11x em Pod/rollout-657959664b-c2994, último em 2026-12-26 16:06:45
- Log de `app` (Pod/rollout-657959664b-2b2kc): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-2b2kc): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-8mddt): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-8mddt): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-95kns): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-95kns): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-bjr4f): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-bjr4f): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log de `app` (Pod/rollout-657959664b-c2994): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/rollout-657959664b-c2994): 2 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- deployment com 21 de 28 réplicas prontas
- 2026-12-26 16:03:55: revisão atual 2 criada (app=busybox:1.36)
- 2026-12-26 16:06:41: pod rollout-657959664b-2b2kc: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-2b2kc: container app em waiting: CrashLoopBackOff
- 2026-12-26 16:06:41: Pod/rollout-657959664b-2b2kc: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task b04a68eab060935ea9fc0645fc65323d3dc182221f2099ce08776606f0e15fde not found
- 2026-12-26 16:06:58: pod rollout-657959664b-8mddt: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-8mddt: container app em waiting: CrashLoopBackOff
- 2026-12-26 16:06:58: Pod/rollout-657959664b-8mddt: Unhealthy 4x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:44: pod rollout-657959664b-95kns: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-95kns: container app em waiting: CrashLoopBackOff
- 2026-12-26 16:06:44: Pod/rollout-657959664b-95kns: Unhealthy 6x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:42: pod rollout-657959664b-bjr4f: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-bjr4f: container app em waiting: CrashLoopBackOff
- 2026-12-26 16:06:42: Pod/rollout-657959664b-bjr4f: Unhealthy 7x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:43: pod rollout-657959664b-c2994: container app: último término Error, exit 1; 5 restart(s)
- pod rollout-657959664b-c2994: container app em waiting: CrashLoopBackOff
- 2026-12-26 16:06:43: Pod/rollout-657959664b-c2994: Unhealthy 5x; última mensagem: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-2b2kc, rollout-657959664b-8mddt, rollout-657959664b-95kns, rollout-657959664b-bjr4f, rollout-657959664b-c2994: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: CACHE_URL variable is missing.

As evidências e os próximos passos abaixo são os do pod rollout-657959664b-2b2kc; os outros pods têm os seus em `pods/<pod>/summary.md`.

Evidências:

- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-2b2kc/raw/logs/app.previous.log` `L2`: `2026-12-26T19:06:41.532433145Z error: CACHE_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs rollout-657959664b-2b2kc -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 2 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod rollout-657959664b-2b2kc`

## Deployment

- Réplicas: desejadas 28, prontas 21, atualizadas 14, disponíveis 21, indisponíveis 14
- Revisão atual: 2
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 16:03:30

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 16:03:55 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 16:03:32 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 16:03:55 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 16:03:32 |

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
| rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-2b2kc/summary.md](pods/rollout-657959664b-2b2kc/summary.md) |
| rollout-657959664b-8mddt | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-8mddt/summary.md](pods/rollout-657959664b-8mddt/summary.md) |
| rollout-657959664b-95kns | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-95kns/summary.md](pods/rollout-657959664b-95kns/summary.md) |
| rollout-657959664b-bjr4f | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-bjr4f/summary.md](pods/rollout-657959664b-bjr4f/summary.md) |
| rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-c2994/summary.md](pods/rollout-657959664b-c2994/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 16:03:32 | Deployment/rollout | condição Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 16:03:32 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-56qsh |
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-dbmg4 |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-d5nx4 |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-vzncs |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6jq7f |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-g7mfh |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-2xhjx |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-f7wvh |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-q9bl5 |
| 2026-12-26 16:03:36 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-nqx2z (16x, primeiro em 2026-12-26 16:03:35) |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | ReplicaSet criado (revisão 2: app=busybox:1.36) |
| 2026-12-26 16:03:55 | Deployment/rollout | condição Available=True (MinimumReplicasAvailable) |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jdldt |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-hl76r |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-c2994 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-95kns |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-f7xrb |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-s86r5 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-kgr4p |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjr4f |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-psd27 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-d8bpn (5x, primeiro em 2026-12-26 16:03:55) |

## Lacunas da coleta

- pods rollout-657959664b-2b2kc, rollout-657959664b-8mddt, rollout-657959664b-95kns, rollout-657959664b-bjr4f, rollout-657959664b-c2994: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
