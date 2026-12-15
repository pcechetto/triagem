# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-td5xn`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-6bfff64ccd-td5xn)
  - Pod triagem-lab/oomkill-6bfff64ccd-td5xn não existe
  - Deployment triagem-lab/oomkill-6bfff64ccd-td5xn não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-15 10:11:43: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-15 10:11:22: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-15 10:11:43: Pod/oomkill-6bfff64ccd-td5xn: BackOff 3x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-td5xn_triagem-lab(03772d4f-5283-42bf-84d2-d8e0f327346f)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-15 10:11:22

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-15 10:11:22 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-15 10:11:43 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-15 10:11:22 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-8g44p | Pending | 0/1 | 0 | ContainerCreating | [pods/oomkill-6bfff64ccd-8g44p/resumo.md](pods/oomkill-6bfff64ccd-8g44p/resumo.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:22 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-15 10:11:22 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-15 10:11:22 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-6bfff64ccd from 0 to 1 |
| 2026-12-15 10:11:22 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-td5xn |
| 2026-12-15 10:11:22 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-td5xn to triagem-worker2 |
| 2026-12-15 10:11:22 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-15 10:11:27 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.046s (5.046s including waiting). Image size: 18578230 bytes. |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Created: Container created (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Started: Container started (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:42 | Pod/oomkill-6bfff64ccd-td5xn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-15 10:11:28) |
| 2026-12-15 10:11:43 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-15 10:11:43 | Pod/oomkill-6bfff64ccd-td5xn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-td5xn_triagem-lab(03772d4f-5283-42bf-84d2-d8e0f327346f) (3x, primeiro em 2026-12-15 10:11:29) |
| 2026-12-15 10:11:49 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-8g44p |

## Lacunas da coleta

- pod triagem-lab/oomkill-6bfff64ccd-td5xn não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-6bfff64ccd-td5xn se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
