# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:51
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-16-gcd2e5a5-dirty
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-wcng8`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-wcng8)
  - Pod triagem-lab/oomkill-7df4bd888d-wcng8 não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-wcng8 não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-16 13:46:50: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-16 13:39:44: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-16 13:46:47: Pod/oomkill-7df4bd888d-wcng8: BackOff 5x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432)
- 2026-12-16 13:46:49: pod oomkill-7df4bd888d-7cfw6: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 13:46:49: pod oomkill-7df4bd888d-7cfw6: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 13:39:44

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 13:39:44 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 13:46:50 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-16 13:39:44 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-7cfw6 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-7cfw6/summary.md](pods/oomkill-7df4bd888d-7cfw6/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-16 13:39:44 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 13:39:44 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-pgfmz |
| 2026-12-16 13:44:05 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wcng8 |
| 2026-12-16 13:44:05 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-wcng8 to triagem-worker2 |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Created: Container created (5x, primeiro em 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Started: Container started (5x, primeiro em 2026-12-16 13:44:06) |
| 2026-12-16 13:46:47 | Pod/oomkill-7df4bd888d-wcng8 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432) (5x, primeiro em 2026-12-16 13:44:07) |
| 2026-12-16 13:46:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7cfw6 |
| 2026-12-16 13:46:50 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-wcng8 não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-wcng8 se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
