# Evidências: deploy triagem-lab/crashloop

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:03
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `crashloop`, resolvido como Deployment triagem-lab/crashloop
  - namespace triagem-lab encontrado buscando "crashloop" em todos os namespaces
  - Pod triagem-lab/crashloop não existe
  - Deployment triagem-lab/crashloop existe

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-16 11:55:52: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-16 11:55:46: revisão atual 1 criada (app=busybox:1.36)
- 2026-12-16 11:55:51: pod crashloop-77bb5f6585-xdt7q: container app: último término Error, exit 1; 1 restart(s)
- pod crashloop-77bb5f6585-xdt7q: container app em waiting: CrashLoopBackOff

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 11:55:46

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 11:55:46 | ReplicaSet "crashloop-77bb5f6585" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 11:55:52 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| crashloop-77bb5f6585 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-16 11:55:46 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| crashloop-77bb5f6585-xdt7q | Running | 0/1 | 1 | Error | [pods/crashloop-77bb5f6585-xdt7q/summary.md](pods/crashloop-77bb5f6585-xdt7q/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 11:55:46 | ReplicaSet/crashloop-77bb5f6585 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-16 11:55:46 | Deployment/crashloop | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 11:55:46 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-77bb5f6585 from 0 to 1 |
| 2026-12-16 11:55:46 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-xdt7q |
| 2026-12-16 11:55:52 | Deployment/crashloop | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

Nenhuma.

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
