# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:59
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-6-g0feff32-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-cpztk`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-6bfff64ccd-cpztk)
  - Pod triagem-lab/oomkill-6bfff64ccd-cpztk não existe
  - Deployment triagem-lab/oomkill-6bfff64ccd-cpztk não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-16 12:41:59: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-16 12:41:38: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-16 12:41:57: Pod/oomkill-6bfff64ccd-cpztk: BackOff 3x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b)
- 2026-12-16 12:41:58: pod oomkill-6bfff64ccd-qxmlh: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 12:41:58: pod oomkill-6bfff64ccd-qxmlh: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 12:41:38

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 12:41:38 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 12:41:59 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-16 12:41:38 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-qxmlh | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-6bfff64ccd-qxmlh/summary.md](pods/oomkill-6bfff64ccd-qxmlh/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-16 12:41:38 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 12:41:38 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-6bfff64ccd from 0 to 1 |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-cpztk to triagem-worker2 |
| 2026-12-16 12:41:39 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.412s (5.412s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Created: Container created (3x, primeiro em 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Started: Container started (3x, primeiro em 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b) (3x, primeiro em 2026-12-16 12:41:45) |
| 2026-12-16 12:41:58 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-qxmlh |
| 2026-12-16 12:41:59 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-6bfff64ccd-cpztk não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-6bfff64ccd-cpztk se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
