# Evidências: deploy triagem-lab/crashloop

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:08
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `crashloop`, resolvido como Deployment triagem-lab/crashloop
  - namespace triagem-lab encontrado buscando "crashloop" em todos os namespaces
  - Pod triagem-lab/crashloop não existe
  - Deployment triagem-lab/crashloop existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 1; coletados: 1
- Pods com container em espera (CrashLoopBackOff): 1, no nó triagem-worker2, revisão 1
- Pod `crashloop-7c6cd645cc-8l6ww`: Running, 0/1 prontos, 4 restart(s); último término: `app` Error, exit 1, fim 2026-12-26 15:35:54
- Eventos Warning: BackOff 6x em Pod/crashloop-7c6cd645cc-8l6ww, último em 2026-12-26 15:37:07
- Log de `app` (Pod/crashloop-7c6cd645cc-8l6ww): 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/crashloop-7c6cd645cc-8l6ww): 4 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-26 15:35:54: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 15:34:24: revisão atual 1 criada (app=busybox:1.36)
- 2026-12-26 15:35:54: pod crashloop-7c6cd645cc-8l6ww: container app: último término Error, exit 1; 4 restart(s)
- pod crashloop-7c6cd645cc-8l6ww: container app em waiting: CrashLoopBackOff

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-8l6ww, container app

Pod crashloop-7c6cd645cc-8l6ww: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `pods/crashloop-7c6cd645cc-8l6ww/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/crashloop-7c6cd645cc-8l6ww/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/crashloop-7c6cd645cc-8l6ww/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/crashloop-7c6cd645cc-8l6ww/evidence.json` `/pod/containers/0/restartCount`: `4`
- `pods/crashloop-7c6cd645cc-8l6ww/raw/logs/app.previous.log` `L1`: `2026-12-26T18:35:54.672787410Z error: DB_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-8l6ww -c app --previous`
- confira a configuração que a aplicação espera: o evidence.json do pod lista 1 variável(is) de ambiente do container (nomes e origens, valores redigidos) em `/pod/containers/0/env`
- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-8l6ww`

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 15:34:24

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 15:34:24 | ReplicaSet "crashloop-7c6cd645cc" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 15:35:54 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 15:34:24 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Com container em espera (CrashLoopBackOff) | 1 | triagem-worker2 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 4 | Error | [pods/crashloop-7c6cd645cc-8l6ww/summary.md](pods/crashloop-7c6cd645cc-8l6ww/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:24 | ReplicaSet/crashloop-7c6cd645cc | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 15:34:24 | Deployment/crashloop | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 15:34:24 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-7c6cd645cc from 0 to 1 |
| 2026-12-26 15:34:24 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-8l6ww |
| 2026-12-26 15:35:54 | Deployment/crashloop | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod crashloop-7c6cd645cc-8l6ww: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
