# Evidências: deploy triagem-lab/nodelost

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:10:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `triagem-lab/nodelost`, resolvido como Deployment triagem-lab/nodelost
  - Pod triagem-lab/nodelost não existe
  - Deployment triagem-lab/nodelost existe

## O que foi observado

- O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.
- Réplicas: desejadas 2, prontas 0, atualizadas 2, disponíveis 0, indisponíveis 2
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 2; coletados: 2
- Pod `nodelost-7c748d696c-7cbw5`: Running, 2/2 prontos, 0 restart(s); último término: nenhum registrado
- Pod `nodelost-7c748d696c-b7kvw`: Running, 2/2 prontos, 0 restart(s); último término: nenhum registrado
- Eventos Warning: NodeNotReady 1x em Pod/nodelost-7c748d696c-7cbw5, último em 2026-12-26 13:10:34; NodeNotReady 1x em Pod/nodelost-7c748d696c-b7kvw, último em 2026-12-26 13:10:34
- Log de `app` (Pod/nodelost-7c748d696c-7cbw5): não foi possível ler
- Log de `agent` (Pod/nodelost-7c748d696c-7cbw5): não foi possível ler
- Log de `app` (Pod/nodelost-7c748d696c-b7kvw): não foi possível ler
- Log de `agent` (Pod/nodelost-7c748d696c-b7kvw): não foi possível ler

### Fatos principais

- deployment com 0 de 2 réplicas prontas
- 2026-12-26 13:10:34: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-26 13:09:41: revisão atual 1 criada (app=busybox:1.36, agent=busybox:1.36)
- 2026-12-26 13:10:34: Pod/nodelost-7c748d696c-7cbw5: NodeNotReady 1x; última mensagem: Node is not ready
- 2026-12-26 13:10:34: Pod/nodelost-7c748d696c-b7kvw: NodeNotReady 1x; última mensagem: Node is not ready

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### NodeNotReady: Node/triagem-worker2

Pods nodelost-7c748d696c-7cbw5, nodelost-7c748d696c-b7kvw: o nó triagem-worker2 perdeu contato com o control plane há <1 min (Kubelet stopped posting node status): provavelmente a máquina está desligada, o kubelet dela parou ou a rede entre os dois caiu; a fase e o estado dos containers dos pods dele são os últimos informados.

Evidências:

- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/conditions/3/status`: `Unknown`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/conditions/3/lastTransition`: `2026-12-26T16:10:34Z`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/collectedAt`: `2026-12-26T16:10:39Z`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `pods/nodelost-7c748d696c-7cbw5/evidence.json` `/events/12/message`: `Node triagem-worker2 status is now: NodeNotReady`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja se outros nós também não estão prontos, o que aponta para a rede ou o control plane, e não para esta máquina: `kubectl get nodes`
- veja as condições, os taints e os eventos do nó: `kubectl describe node triagem-worker2`
- confira se a máquina está ligada e, nela, o kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- veja o que roda no nó: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Deployment

- Réplicas: desejadas 2, prontas 0, atualizadas 2, disponíveis 0, indisponíveis 2
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-26 13:09:41

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 13:09:41 | ReplicaSet "nodelost-7c748d696c" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 13:10:34 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| nodelost-7c748d696c | 1 | true | 0/2 | app=busybox:1.36, agent=busybox:1.36 | 2026-12-26 13:09:41 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, em remoção ou encerrados): 2 de 2.

> O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| nodelost-7c748d696c-7cbw5 | Running | 2/2 | 0 | - | [pods/nodelost-7c748d696c-7cbw5/summary.md](pods/nodelost-7c748d696c-7cbw5/summary.md) |
| nodelost-7c748d696c-b7kvw | Running | 2/2 | 0 | - | [pods/nodelost-7c748d696c-b7kvw/summary.md](pods/nodelost-7c748d696c-b7kvw/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:09:41 | ReplicaSet/nodelost-7c748d696c | ReplicaSet criado (revisão 1: app=busybox:1.36, agent=busybox:1.36) |
| 2026-12-26 13:09:41 | Deployment/nodelost | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 13:09:41 | Deployment/nodelost | [Normal] ScalingReplicaSet: Scaled up replica set nodelost-7c748d696c from 0 to 2 |
| 2026-12-26 13:09:41 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-7cbw5 |
| 2026-12-26 13:09:41 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-b7kvw |
| 2026-12-26 13:10:34 | Deployment/nodelost | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pods nodelost-7c748d696c-7cbw5, nodelost-7c748d696c-b7kvw: uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados
- pods nodelost-7c748d696c-7cbw5, nodelost-7c748d696c-b7kvw: logs deste pod indisponíveis: o nó triagem-worker2 perdeu contato com o control plane, e o kubelet dele não respondeu

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
- O nó triagem-worker2 perdeu contato com o control plane (Ready=Unknown): a fase e o estado dos containers dos pods dele são os últimos que o kubelet informou, e podem ter mudado desde então.
