# Evidências: deploy lab/crashloop

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 12:10:00
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `kind-triagem`
- Versão do triagem: teste
- Alvo recebido: `crashloop-79d86df4bc-zzzzz`, resolvido como Deployment lab/crashloop (derivado do pod crashloop-79d86df4bc-zzzzz)
  - namespace lab encontrado buscando "crashloop-79d86df4bc-zzzzz" em todos os namespaces
  - Pod lab/crashloop-79d86df4bc-zzzzz não existe

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 2
- Estratégia: RollingUpdate
- Criado em: 2026-12-14 12:00:00

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-14 12:01:00 |  |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| crashloop-79d86df4bc | 2 | true | 0/1 | app=busybox:1.36 | 2026-12-14 12:05:00 |
| crashloop-5c7d9f8b6a | 1 | false | 0/0 | app=busybox:1.35 | 2026-12-14 12:00:00 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| crashloop-79d86df4bc-q8w2e | Running | 0/1 | 6 | Error | [pods/crashloop-79d86df4bc-q8w2e/resumo.md](pods/crashloop-79d86df4bc-q8w2e/resumo.md) |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 12:00:00 | ReplicaSet/crashloop-5c7d9f8b6a | ReplicaSet criado (revisão 1: app=busybox:1.35) |
| 2026-12-14 12:01:00 | Deployment/crashloop | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 12:05:00 | ReplicaSet/crashloop-79d86df4bc | ReplicaSet criado (revisão 2: app=busybox:1.36) |

## Lacunas da coleta

- pod lab/crashloop-79d86df4bc-zzzzz não existe mais no cluster; coletado o Deployment crashloop derivado do nome
