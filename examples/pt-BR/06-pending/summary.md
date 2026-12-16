# Evidências: deploy triagem-lab/pending

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-16-gcd2e5a5-dirty
- Alvo recebido: `triagem-lab/pending`, resolvido como Deployment triagem-lab/pending
  - Pod triagem-lab/pending não existe
  - Deployment triagem-lab/pending existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-16 13:39:44: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-16 13:39:44: revisão atual 1 criada (app=busybox:1.36)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 13:39:44

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-16 13:39:44 | Deployment does not have minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-16 13:39:44 | ReplicaSet "pending-658cddc497" is progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| pending-658cddc497 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-16 13:39:44 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| pending-658cddc497-jb8hb | Pending | 0/1 | 0 | - | [pods/pending-658cddc497-jb8hb/summary.md](pods/pending-658cddc497-jb8hb/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:44 | ReplicaSet/pending-658cddc497 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-16 13:39:44 | Deployment/pending | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-16 13:39:44 | Deployment/pending | condição Progressing=True (ReplicaSetUpdated) |
| 2026-12-16 13:39:44 | Deployment/pending | [Normal] ScalingReplicaSet: Scaled up replica set pending-658cddc497 from 0 to 1 |
| 2026-12-16 13:39:44 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-jb8hb |

## Lacunas da coleta

Nenhuma.

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
