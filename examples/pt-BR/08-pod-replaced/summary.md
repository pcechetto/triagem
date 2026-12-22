# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:22:43
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-q2mgb`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-q2mgb)
  - Pod triagem-lab/oomkill-7df4bd888d-q2mgb não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-q2mgb não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-k2k9z, container app

Pod oomkill-7df4bd888d-k2k9z: o container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-k2k9z/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-k2k9z/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-k2k9z/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-k2k9z/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-k2k9z --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-k2k9z -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-21 22:18:28: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-21 22:21:22: Pod/oomkill-7df4bd888d-q2mgb: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-q2mgb_triagem-lab(58e66ab9-eeee-48e2-bd71-38f04513d3c8)
- 2026-12-21 22:22:43: pod oomkill-7df4bd888d-k2k9z: container app: último término OOMKilled, exit 137; 1 restart(s)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-21 22:18:28

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-21 22:18:28 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-21 22:22:43 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-21 22:18:28 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-k2k9z | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-k2k9z/summary.md](pods/oomkill-7df4bd888d-k2k9z/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:28 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-21 22:18:28 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-21 22:18:28 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-21 22:18:28 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-q2mgb |
| 2026-12-21 22:18:28 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-q2mgb to triagem-worker2 |
| 2026-12-21 22:18:28 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-21 22:18:33 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.76s (4.76s including waiting). Image size: 18585591 bytes. |
| 2026-12-21 22:21:21 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Created: Container created (6x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:21:21 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Started: Container started (6x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:21:21 | Pod/oomkill-7df4bd888d-q2mgb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-21 22:18:34) |
| 2026-12-21 22:21:22 | Pod/oomkill-7df4bd888d-q2mgb | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-q2mgb_triagem-lab(58e66ab9-eeee-48e2-bd71-38f04513d3c8) (6x, primeiro em 2026-12-21 22:18:35) |
| 2026-12-21 22:22:38 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-k2k9z |
| 2026-12-21 22:22:43 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-q2mgb não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-q2mgb se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
