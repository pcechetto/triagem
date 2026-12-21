# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 19:49:23
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.7.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-2tddb`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-2tddb)
  - Pod triagem-lab/oomkill-7df4bd888d-2tddb não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-2tddb não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-9d4s4, container app

Pod oomkill-7df4bd888d-9d4s4: o container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-9d4s4 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-9d4s4 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-21 19:49:23: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-21 19:45:04: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-21 19:49:13: Pod/oomkill-7df4bd888d-2tddb: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-2tddb_triagem-lab(507d6541-dd11-40dd-9e09-66b59e40a462)
- 2026-12-21 19:49:21: pod oomkill-7df4bd888d-9d4s4: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-21 19:49:22: pod oomkill-7df4bd888d-9d4s4: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-21 19:45:04

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-21 19:45:04 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-21 19:49:23 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-21 19:45:04 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-9d4s4 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-9d4s4/summary.md](pods/oomkill-7df4bd888d-9d4s4/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 19:45:04 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-21 19:45:04 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-21 19:45:04 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-21 19:45:04 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-2tddb |
| 2026-12-21 19:45:04 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-2tddb to triagem-worker2 |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Created: Container created (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Started: Container started (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:49:13 | Pod/oomkill-7df4bd888d-2tddb | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-2tddb_triagem-lab(507d6541-dd11-40dd-9e09-66b59e40a462) (6x, primeiro em 2026-12-21 19:45:06) |
| 2026-12-21 19:49:16 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-9d4s4 |
| 2026-12-21 19:49:23 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-2tddb não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-2tddb se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
