# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:57:42
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-h96kf`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-h96kf)
  - Pod triagem-lab/oomkill-7df4bd888d-h96kf não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-h96kf não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-rp2cj, container app

Pod oomkill-7df4bd888d-rp2cj: o container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-rp2cj --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-rp2cj -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-22 00:57:42: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-22 00:18:52: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-22 00:56:50: Pod/oomkill-7df4bd888d-h96kf: BackOff 34x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964)
- 2026-12-22 00:57:40: pod oomkill-7df4bd888d-rp2cj: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-22 00:57:41: pod oomkill-7df4bd888d-rp2cj: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-22 00:18:52

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 00:18:52 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-22 00:57:42 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-22 00:18:52 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-rp2cj/summary.md](pods/oomkill-7df4bd888d-rp2cj/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:52 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-22 00:18:52 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 00:18:52 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 00:18:52 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-h96kf |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-h96kf to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 00:21:05 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 2m13.331s (2m13.331s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Created: Container created (9x, primeiro em 2026-12-22 00:21:05) |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Started: Container started (9x, primeiro em 2026-12-22 00:21:05) |
| 2026-12-22 00:51:43 | Pod/oomkill-7df4bd888d-h96kf | [Normal] TaintManagerEviction: Cancelling deletion of Pod triagem-lab/oomkill-7df4bd888d-h96kf (5x, primeiro em 2026-12-22 00:21:12) |
| 2026-12-22 00:53:01 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (11x, primeiro em 2026-12-22 00:21:06) |
| 2026-12-22 00:56:50 | Pod/oomkill-7df4bd888d-h96kf | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964) (34x, primeiro em 2026-12-22 00:21:07) |
| 2026-12-22 00:57:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-rp2cj |
| 2026-12-22 00:57:42 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-h96kf não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-h96kf se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
