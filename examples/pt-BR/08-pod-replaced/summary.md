# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-hpk9s`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-hpk9s)
  - Pod triagem-lab/oomkill-7df4bd888d-hpk9s não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-hpk9s não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Condições do Deployment: Progressing=True, Available=True
- Pods do Deployment: 1; coletados: 1
- Pods prontos, com restarts: 1, no nó triagem-worker2, revisão 1
- Pod `oomkill-7df4bd888d-f7trb`: Running, 1/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2026-12-26 15:37:13
- Eventos Warning: BackOff 6x em Pod/oomkill-7df4bd888d-hpk9s, último em 2026-12-26 15:37:02
- Log de `app` (Pod/oomkill-7df4bd888d-f7trb): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-f7trb): vazio

### Fatos principais

- 2026-12-26 15:34:24: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-26 15:37:02: Pod/oomkill-7df4bd888d-hpk9s: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb)
- 2026-12-26 15:37:13: pod oomkill-7df4bd888d-f7trb: container app: último término OOMKilled, exit 137; 1 restart(s)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f7trb, container app

Pod oomkill-7df4bd888d-f7trb: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T18:37:13Z`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f7trb --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f7trb -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 15:34:24

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 15:34:24 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-26 15:37:14 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-26 15:34:24 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Prontos, com restarts | 1 | triagem-worker2 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-f7trb | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-f7trb/summary.md](pods/oomkill-7df4bd888d-f7trb/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-26 15:34:24 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 15:34:24 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hpk9s |
| 2026-12-26 15:34:24 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-hpk9s to triagem-worker |
| 2026-12-26 15:34:25 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 15:34:31 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.865s (5.865s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Created: Container created (5x, primeiro em 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Started: Container started (5x, primeiro em 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-26 15:34:31) |
| 2026-12-26 15:37:02 | Pod/oomkill-7df4bd888d-hpk9s | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb) (6x, primeiro em 2026-12-26 15:34:32) |
| 2026-12-26 15:37:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f7trb |
| 2026-12-26 15:37:14 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-hpk9s não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-hpk9s se perderam com a remoção do pod
- pod oomkill-7df4bd888d-f7trb: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
