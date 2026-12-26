# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:48:25
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-jptrd`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-jptrd)
  - Pod triagem-lab/oomkill-7df4bd888d-jptrd não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-jptrd não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 1; coletados: 1
- Pods não prontos, com restarts: 1, no nó triagem-worker, revisão 1
- Pod `oomkill-7df4bd888d-np86q`: Running, 0/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2026-12-26 17:48:22
- Eventos Warning: BackOff 6x em Pod/oomkill-7df4bd888d-jptrd, último em 2026-12-26 17:48:01; BackOff 1x em Pod/oomkill-7df4bd888d-np86q, último em 2026-12-26 17:48:24
- Log de `app` (Pod/oomkill-7df4bd888d-np86q): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-np86q): não foi possível ler

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-26 17:48:24: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 17:45:21: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-26 17:48:01: Pod/oomkill-7df4bd888d-jptrd: BackOff 6x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819)
- 2026-12-26 17:48:22: pod oomkill-7df4bd888d-np86q: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-26 17:48:23: pod oomkill-7df4bd888d-np86q: container app terminado: OOMKilled, exit 137

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-np86q, container app

Pod oomkill-7df4bd888d-np86q: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T20:48:22Z`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-np86q --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-np86q -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 17:45:21

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 17:45:21 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 17:48:24 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-26 17:45:21 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Não prontos, com restarts | 1 | triagem-worker | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-np86q | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-np86q/summary.md](pods/oomkill-7df4bd888d-np86q/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-26 17:45:21 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 17:45:21 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jptrd |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-jptrd to triagem-worker |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 17:45:25 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 3.969s (3.969s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Created: Container created (6x, primeiro em 2026-12-26 17:45:25) |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Started: Container started (6x, primeiro em 2026-12-26 17:45:25) |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 17:45:26) |
| 2026-12-26 17:48:01 | Pod/oomkill-7df4bd888d-jptrd | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819) (6x, primeiro em 2026-12-26 17:45:27) |
| 2026-12-26 17:48:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-np86q |
| 2026-12-26 17:48:24 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-jptrd não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-jptrd se perderam com a remoção do pod
- pod oomkill-7df4bd888d-np86q: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- pod oomkill-7df4bd888d-np86q: log anterior do container app indisponível: unable to retrieve container logs for containerd://cebb78f7ae0f06c1d27367df91fee28b7a05c8388acd67184f1fb992f22b4c66

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
