# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 19:27:15
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.6.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-64vml`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-64vml)
  - Pod triagem-lab/oomkill-7df4bd888d-64vml não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-64vml não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-rffb6, container app

Pod oomkill-7df4bd888d-rffb6: o container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-rffb6/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-rffb6/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-rffb6/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-rffb6/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-rffb6 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-rffb6 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-18 19:22:58: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-18 19:27:04: Pod/oomkill-7df4bd888d-64vml: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-64vml_triagem-lab(5c916140-e9a5-4d08-a76e-365af733689c)
- 2026-12-18 19:27:15: pod oomkill-7df4bd888d-rffb6: container app: último término OOMKilled, exit 137; 1 restart(s)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-18 19:22:58

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-18 19:22:58 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-18 19:27:15 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-18 19:22:58 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-rffb6 | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-rffb6/summary.md](pods/oomkill-7df4bd888d-rffb6/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 19:22:58 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-18 19:22:58 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-18 19:22:58 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-18 19:22:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-64vml |
| 2026-12-18 19:22:58 | Pod/oomkill-7df4bd888d-64vml | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-64vml to triagem-worker2 |
| 2026-12-18 19:22:59 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 19:23:04 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.843s (4.843s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Created: Container created (6x, primeiro em 2026-12-18 19:23:04) |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Started: Container started (6x, primeiro em 2026-12-18 19:23:04) |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-18 19:23:04) |
| 2026-12-18 19:27:04 | Pod/oomkill-7df4bd888d-64vml | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-64vml_triagem-lab(5c916140-e9a5-4d08-a76e-365af733689c) (7x, primeiro em 2026-12-18 19:23:05) |
| 2026-12-18 19:27:14 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-rffb6 |
| 2026-12-18 19:27:15 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-64vml não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-64vml se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
