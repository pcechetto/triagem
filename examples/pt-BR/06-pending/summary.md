# Evidências: deploy triagem-lab/pending

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:08
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/pending`, resolvido como Deployment triagem-lab/pending
  - Pod triagem-lab/pending não existe
  - Deployment triagem-lab/pending existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Available=False, Progressing=True
- Pods do Deployment: 1; coletados: 1
- Pods Pending (Unschedulable): 1, sem nó, revisão 1
- Pod `pending-658cddc497-g6zln`: Pending, 0/1 prontos, 0 restart(s); último término: nenhum registrado
- Eventos Warning: FailedScheduling 3x em Pod/pending-658cddc497-g6zln, último em 2026-12-26 15:34:40
- Log de `app` (Pod/pending-658cddc497-g6zln): nunca iniciou (sem status); sem logs

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-26 15:34:26: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 15:34:24: revisão atual 1 criada (app=busybox:1.36)
- 2026-12-26 15:34:40: Pod/pending-658cddc497-g6zln: FailedScheduling 3x; última mensagem: 0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodUnschedulable: Pod/pending-658cddc497-g6zln

Pod pending-658cddc497-g6zln: o pod não pode ser agendado: nenhum nó atende aos requisitos dele (2 Insufficient memory, 2 node(s) had untolerated taint(s)); o pod pede mais do recurso memory do que os nós têm livre (app=64Gi); alguns nós têm taints que o pod não tolera, e o scheduler não diz quais.

Evidências:

- `pods/pending-658cddc497-g6zln/evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `pods/pending-658cddc497-g6zln/evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.`
- `pods/pending-658cddc497-g6zln/evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare os requests com o que cada nó já tem alocado: `kubectl describe nodes`
- depois reduza os requests ou aumente a capacidade do cluster
- liste os taints de cada nó: `kubectl get nodes -o 'custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key'`

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 15:34:24

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-26 15:34:26 | Deployment does not have minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 15:34:24 | ReplicaSet "pending-658cddc497" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| pending-658cddc497 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 15:34:24 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Pending (Unschedulable) | 1 | não agendado | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| pending-658cddc497-g6zln | Pending | 0/1 | 0 | Unschedulable | [pods/pending-658cddc497-g6zln/summary.md](pods/pending-658cddc497-g6zln/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:24 | ReplicaSet/pending-658cddc497 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-26 15:34:24 | Deployment/pending | condição Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 15:34:24 | Deployment/pending | [Normal] ScalingReplicaSet: Scaled up replica set pending-658cddc497 from 0 to 1 |
| 2026-12-26 15:34:24 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-g6zln |
| 2026-12-26 15:34:26 | Deployment/pending | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod pending-658cddc497-g6zln: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
