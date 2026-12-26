# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:08
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-95fvc`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-95fvc)
  - Pod triagem-lab/oomkill-7df4bd888d-95fvc não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-95fvc não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Condições do Deployment: Progressing=True, Available=True
- Pods do Deployment: 1; coletados: 1
- Pods prontos, com restarts: 1, no nó triagem-worker2, revisão 1
- Pod `oomkill-7df4bd888d-22blk`: Running, 1/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2026-12-26 16:08:08
- Eventos Warning: BackOff 7x em Pod/oomkill-7df4bd888d-95fvc, último em 2026-12-26 16:07:49
- Log de `app` (Pod/oomkill-7df4bd888d-22blk): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-22blk): vazio

### Fatos principais

- 2026-12-26 16:03:30: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-26 16:07:49: Pod/oomkill-7df4bd888d-95fvc: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-95fvc_triagem-lab(ee8b4e69-b330-4f24-a833-6b4e338c6912)
- 2026-12-26 16:08:08: pod oomkill-7df4bd888d-22blk: container app: último término OOMKilled, exit 137; 1 restart(s)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-22blk, container app

Pod oomkill-7df4bd888d-22blk: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T19:08:08Z`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-22blk --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-22blk -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 16:03:30

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 16:03:30 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-26 16:08:08 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-26 16:03:30 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Prontos, com restarts | 1 | triagem-worker2 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-22blk | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-22blk/summary.md](pods/oomkill-7df4bd888d-22blk/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:30 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-26 16:03:30 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 16:03:30 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 16:03:30 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-95fvc |
| 2026-12-26 16:03:30 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-95fvc to triagem-worker2 |
| 2026-12-26 16:03:31 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 16:03:35 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.35s (4.35s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Created: Container created (6x, primeiro em 2026-12-26 16:03:35) |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Started: Container started (6x, primeiro em 2026-12-26 16:03:35) |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 16:03:36) |
| 2026-12-26 16:07:49 | Pod/oomkill-7df4bd888d-95fvc | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-95fvc_triagem-lab(ee8b4e69-b330-4f24-a833-6b4e338c6912) (7x, primeiro em 2026-12-26 16:03:37) |
| 2026-12-26 16:08:07 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-22blk |
| 2026-12-26 16:08:08 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-95fvc não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-95fvc se perderam com a remoção do pod
- pod oomkill-7df4bd888d-22blk: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
