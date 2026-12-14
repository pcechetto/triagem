# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-h6rl2`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-6bfff64ccd-h6rl2)
  - Pod triagem-lab/oomkill-6bfff64ccd-h6rl2 não existe
  - Deployment triagem-lab/oomkill-6bfff64ccd-h6rl2 não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-14 20:00:39

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-14 20:00:39 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-14 20:36:57 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-14 20:00:39 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-42s58 | Pending | 0/1 | 0 | ContainerCreating | [pods/oomkill-6bfff64ccd-42s58/resumo.md](pods/oomkill-6bfff64ccd-42s58/resumo.md) |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-14 20:00:39 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-14 20:00:39 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-6bfff64ccd from 0 to 1 |
| 2026-12-14 20:00:39 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-h6rl2 |
| 2026-12-14 20:00:39 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-h6rl2 to triagem-worker |
| 2026-12-14 20:00:39 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-14 20:00:44 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.811s (4.811s including waiting). Image size: 18578230 bytes. |
| 2026-12-14 20:16:38 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Created: Container created (9x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:16:38 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Started: Container started (9x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:36:57 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 20:36:57 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (12x, primeiro em 2026-12-14 20:00:45) |
| 2026-12-14 20:40:52 | Pod/oomkill-6bfff64ccd-h6rl2 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-h6rl2_triagem-lab(4d5ed1eb-8621-47c5-b68f-f60da4d7d72e) (40x, primeiro em 2026-12-14 20:00:46) |
| 2026-12-14 20:41:48 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-42s58 |

## Lacunas da coleta

- pod triagem-lab/oomkill-6bfff64ccd-h6rl2 não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-6bfff64ccd-h6rl2 se perderam com a remoção do pod
