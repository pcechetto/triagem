# Evidências: deploy triagem-lab/crashloop

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `crashloop`, resolvido como Deployment triagem-lab/crashloop
  - namespace triagem-lab encontrado buscando "crashloop" em todos os namespaces
  - Pod triagem-lab/crashloop não existe
  - Deployment triagem-lab/crashloop existe

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-14 20:00:39

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-14 20:00:39 | ReplicaSet "crashloop-79d86df4bc" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-14 20:37:03 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| crashloop-79d86df4bc | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-14 20:00:39 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| crashloop-79d86df4bc-8fk9z | Running | 0/1 | 12 | Error | [pods/crashloop-79d86df4bc-8fk9z/resumo.md](pods/crashloop-79d86df4bc-8fk9z/resumo.md) |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | ReplicaSet/crashloop-79d86df4bc | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-14 20:00:39 | Deployment/crashloop | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-14 20:00:39 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-79d86df4bc from 0 to 1 |
| 2026-12-14 20:00:39 | ReplicaSet/crashloop-79d86df4bc | [Normal] SuccessfulCreate: Created pod: crashloop-79d86df4bc-8fk9z |
| 2026-12-14 20:37:03 | Deployment/crashloop | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

Nenhuma.
