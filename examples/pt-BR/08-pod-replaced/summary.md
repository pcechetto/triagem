# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:13
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-ntdtc`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-ntdtc)
  - Pod triagem-lab/oomkill-7df4bd888d-ntdtc não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-ntdtc não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 1; coletados: 1
- Pods não prontos, com restarts: 1, no nó triagem-worker2, revisão 1
- Pod `oomkill-7df4bd888d-x7qs2`: Running, 0/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2026-12-26 23:32:11
- Eventos Warning: BackOff 8x em Pod/oomkill-7df4bd888d-ntdtc, último em 2026-12-26 23:32:08; BackOff 1x em Pod/oomkill-7df4bd888d-x7qs2, último em 2026-12-26 23:32:12
- Log de `app` (Pod/oomkill-7df4bd888d-x7qs2): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-x7qs2): não foi possível ler

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-26 23:32:12: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 23:23:22: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-26 23:32:08: Pod/oomkill-7df4bd888d-ntdtc: BackOff 8x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-ntdtc_triagem-lab(d5e79377-ca19-408c-bb7b-a6e89ab9702d)
- 2026-12-26 23:32:11: pod oomkill-7df4bd888d-x7qs2: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-26 23:32:11: pod oomkill-7df4bd888d-x7qs2: container app terminado: OOMKilled, exit 137

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-x7qs2, container app

Pod oomkill-7df4bd888d-x7qs2: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-27T02:32:11Z`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-x7qs2 --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-x7qs2 -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 23:23:22

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 23:23:22 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 23:32:12 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-26 23:23:22 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Não prontos, com restarts | 1 | triagem-worker2 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-x7qs2/summary.md](pods/oomkill-7df4bd888d-x7qs2/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:22 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-26 23:23:22 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 23:23:22 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 23:23:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6h5dw |
| 2026-12-26 23:27:54 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-ntdtc |
| 2026-12-26 23:27:54 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-ntdtc to triagem-worker |
| 2026-12-26 23:27:54 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 23:27:59 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.38s (4.38s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Created: Container created (6x, primeiro em 2026-12-26 23:27:59) |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Started: Container started (6x, primeiro em 2026-12-26 23:27:59) |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 23:28:00) |
| 2026-12-26 23:32:08 | Pod/oomkill-7df4bd888d-ntdtc | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-ntdtc_triagem-lab(d5e79377-ca19-408c-bb7b-a6e89ab9702d) (8x, primeiro em 2026-12-26 23:28:01) |
| 2026-12-26 23:32:11 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-x7qs2 |
| 2026-12-26 23:32:12 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-ntdtc não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-ntdtc se perderam com a remoção do pod
- pod oomkill-7df4bd888d-x7qs2: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- pod oomkill-7df4bd888d-x7qs2: log anterior do container app indisponível: unable to retrieve container logs for containerd://e1706acd59da4c7c6b72b4056241070ecb59f504533f0ac61c602cb8342fbddf

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
