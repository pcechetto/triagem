# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:30:53
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 025092c-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-64j7m`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-6bfff64ccd-64j7m)
  - Pod triagem-lab/oomkill-6bfff64ccd-64j7m não existe
  - Deployment triagem-lab/oomkill-6bfff64ccd-64j7m não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-14 21:30:53: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-14 20:00:39: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-14 21:29:43: Pod/oomkill-6bfff64ccd-64j7m: BackOff 24x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-64j7m_triagem-lab(5ac011d4-8e3b-4010-9ed2-a7caa5e3a535)
- 2026-12-14 21:30:53: pod oomkill-6bfff64ccd-px6jd: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-14 20:00:39

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-14 20:00:39 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-14 21:30:53 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-14 20:00:39 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-px6jd | Running | 0/1 | 0 | - | [pods/oomkill-6bfff64ccd-px6jd/resumo.md](pods/oomkill-6bfff64ccd-px6jd/resumo.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-14 20:00:39 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-14 20:41:48 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-42s58 |
| 2026-12-14 21:04:17 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-bmqp6 |
| 2026-12-14 21:05:03 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-4hlc6 |
| 2026-12-14 21:05:36 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-64j7m |
| 2026-12-14 21:05:36 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-64j7m to triagem-worker |
| 2026-12-14 21:21:53 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Started: Container started (9x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:26:54 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (10x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:26:54 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Created: Container created (10x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:29:43 | Pod/oomkill-6bfff64ccd-64j7m | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-64j7m_triagem-lab(5ac011d4-8e3b-4010-9ed2-a7caa5e3a535) (24x, primeiro em 2026-12-14 21:05:38) |
| 2026-12-14 21:30:53 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 21:30:53 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-px6jd |

## Lacunas da coleta

- pod triagem-lab/oomkill-6bfff64ccd-64j7m não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-6bfff64ccd-64j7m se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
