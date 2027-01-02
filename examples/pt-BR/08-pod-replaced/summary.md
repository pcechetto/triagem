# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:41:45
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-7hdfv`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-7hdfv)
  - Pod triagem-lab/oomkill-7df4bd888d-7hdfv não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-7hdfv não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 1; coletados: 1
- Pods não prontos, com restarts: 1, no nó triagem-worker2, revisão 1
- Pod `oomkill-7df4bd888d-926br`: Running, 0/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2027-01-01 22:41:40
- Eventos Warning: BackOff 7x em Pod/oomkill-7df4bd888d-7hdfv, último em 2027-01-01 22:41:34; BackOff 1x em Pod/oomkill-7df4bd888d-926br, último em 2027-01-01 22:41:41
- Log de `app` (Pod/oomkill-7df4bd888d-926br): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-926br): não foi possível ler

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2027-01-01 22:41:41: condição Available=False (MinimumReplicasUnavailable)
- 2027-01-01 22:38:38: revisão atual 1 criada (app=python:3.12-alpine)
- 2027-01-01 22:41:34: Pod/oomkill-7df4bd888d-7hdfv: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007)
- 2027-01-01 22:41:40: pod oomkill-7df4bd888d-926br: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2027-01-01 22:41:40: pod oomkill-7df4bd888d-926br: container app terminado: OOMKilled, exit 137

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-926br, container app

Pod oomkill-7df4bd888d-926br: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2027-01-02T01:41:40Z`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-926br --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-926br -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2027-01-01 22:38:38

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2027-01-01 22:38:38 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2027-01-01 22:41:41 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2027-01-01 22:38:38 |

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Não prontos, com restarts | 1 | triagem-worker2 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-926br | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-926br/summary.md](pods/oomkill-7df4bd888d-926br/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:38 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2027-01-01 22:38:38 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2027-01-01 22:38:38 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2027-01-01 22:38:38 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7hdfv |
| 2027-01-01 22:38:38 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7hdfv to triagem-worker2 |
| 2027-01-01 22:38:39 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2027-01-01 22:38:43 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.578s (4.578s including waiting). Image size: 18585591 bytes. |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:38:43) |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Started: Container started (6x, primeiro em 2027-01-01 22:38:43) |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2027-01-01 22:38:44) |
| 2027-01-01 22:41:34 | Pod/oomkill-7df4bd888d-7hdfv | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007) (7x, primeiro em 2027-01-01 22:38:45) |
| 2027-01-01 22:41:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-926br |
| 2027-01-01 22:41:41 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-7hdfv não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-7hdfv se perderam com a remoção do pod
- pod oomkill-7df4bd888d-926br: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- pod oomkill-7df4bd888d-926br: log anterior do container app indisponível: unable to retrieve container logs for containerd://5c5553156ca44416b265af34470efbd015801b335eca554c9c9649bec2e83fea

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
