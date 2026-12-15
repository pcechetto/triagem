# Evidências: deploy triagem-lab/pending

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:05:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 274c9e7-dirty
- Alvo recebido: `triagem-lab/pending`, resolvido como Deployment triagem-lab/pending
  - Pod triagem-lab/pending não existe
  - Deployment triagem-lab/pending existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-14 20:00:39: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-14 20:10:40: condição Progressing=False (ProgressDeadlineExceeded)
- 2026-12-14 20:00:39: revisão atual 1 criada (app=busybox:1.36)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-14 20:00:39

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-14 20:00:39 | Deployment does not have minimum availability. |
| Progressing | False | ProgressDeadlineExceeded | 2026-12-14 20:10:40 | ReplicaSet "pending-98dbd8d9f" has timed out progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| pending-98dbd8d9f | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-14 20:00:39 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| pending-98dbd8d9f-mslsf | Pending | 0/1 | 0 | - | [pods/pending-98dbd8d9f-mslsf/resumo.md](pods/pending-98dbd8d9f-mslsf/resumo.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | ReplicaSet/pending-98dbd8d9f | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-14 20:00:39 | Deployment/pending | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 20:10:40 | Deployment/pending | condição Progressing=False (ProgressDeadlineExceeded) |

## Lacunas da coleta

Nenhuma.

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
