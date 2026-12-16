# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:04
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-7jpjn`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-6bfff64ccd-7jpjn)
  - Pod triagem-lab/oomkill-6bfff64ccd-7jpjn não existe
  - Deployment triagem-lab/oomkill-6bfff64ccd-7jpjn não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Fatos principais

- 2026-12-16 11:55:46: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-16 11:56:01: Pod/oomkill-6bfff64ccd-7jpjn: BackOff 2x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-7jpjn_triagem-lab(eb0909b9-bdb9-4fc4-974a-696beb8f1ab7)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 11:55:46

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 11:55:46 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-16 11:56:03 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-16 11:55:46 |

### Pods coletados

nenhum pod problemático entre 1; 1 coletado como referência.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-v79sf | Running | 1/1 | 0 | - | [pods/oomkill-6bfff64ccd-v79sf/summary.md](pods/oomkill-6bfff64ccd-v79sf/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 11:55:46 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-16 11:55:46 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 11:55:46 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-6bfff64ccd from 0 to 1 |
| 2026-12-16 11:55:46 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-7jpjn |
| 2026-12-16 11:55:46 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-7jpjn to triagem-worker2 |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Created: Container created (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:00 | Pod/oomkill-6bfff64ccd-7jpjn | [Normal] Started: Container started (3x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:56:01 | Pod/oomkill-6bfff64ccd-7jpjn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-7jpjn_triagem-lab(eb0909b9-bdb9-4fc4-974a-696beb8f1ab7) (2x, primeiro em 2026-12-16 11:55:48) |
| 2026-12-16 11:56:03 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |
| 2026-12-16 11:56:03 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-v79sf |

## Lacunas da coleta

- pod triagem-lab/oomkill-6bfff64ccd-7jpjn não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-6bfff64ccd-7jpjn se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
