# Evidências: deploy triagem-lab/noaccount

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:38:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/noaccount`, resolvido como Deployment triagem-lab/noaccount
  - Pod triagem-lab/noaccount não existe
  - Deployment triagem-lab/noaccount existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 0, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False, ReplicaFailure=True
- Pods do Deployment: 0
- Eventos Warning: FailedCreate 16x em ReplicaSet/noaccount-74fdd87986, último em 2026-12-26 15:37:10

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-26 15:34:26: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 15:34:25: revisão atual 1 criada (app=busybox:1.36)
- 2026-12-26 15:37:10: ReplicaSet/noaccount-74fdd87986: FailedCreate 16x; última mensagem: Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodCreationFailing: Deployment/noaccount

O Kubernetes recusa criar pods do Deployment noaccount (0 de 1 prontos, última recusa há 1 min): a ServiceAccount does-not-exist não existe no namespace triagem-lab.

Evidências:

- `evidence.json` `/deployment/conditions/2/reason`: `FailedCreate`
- `evidence.json` `/events/1/message`: `Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found`
- `evidence.json` `/events/1/count`: `16`
- `evidence.json` `/events/1/lastSeen`: `2026-12-26T18:37:10Z`
- `evidence.json` `/deployment/ready`: `0`
- `evidence.json` `/deployment/desired`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja as ServiceAccounts do namespace: `kubectl -n triagem-lab get serviceaccounts`
- depois confira o nome em serviceAccountName no template do pod e a etapa do deploy que cria a ServiceAccount

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 0, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 15:34:24

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetCreated | 2026-12-26 15:34:25 | Created new replica set "noaccount-74fdd87986" |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 15:34:26 | Deployment does not have minimum availability. |
| ReplicaFailure | True | FailedCreate | 2026-12-26 15:34:25 | pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| noaccount-74fdd87986 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 15:34:25 |

### Pods coletados

nenhum pod encontrado para o deployment.

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:25 | ReplicaSet/noaccount-74fdd87986 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 15:34:25 | Deployment/noaccount | condição Progressing=True (NewReplicaSetCreated) |
| 2026-12-26 15:34:25 | Deployment/noaccount | condição ReplicaFailure=True (FailedCreate) |
| 2026-12-26 15:34:25 | Deployment/noaccount | [Normal] ScalingReplicaSet: Scaled up replica set noaccount-74fdd87986 from 0 to 1 |
| 2026-12-26 15:34:26 | Deployment/noaccount | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-26 15:37:10 | ReplicaSet/noaccount-74fdd87986 | [Warning] FailedCreate: Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found (16x, primeiro em 2026-12-26 15:34:25) |

## Lacunas da coleta

Nenhuma.

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
