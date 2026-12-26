# Evidências: deploy lab/crashloop

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-14 12:10:00
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `kind-triagem`
- Versão do triagem: teste
- Alvo recebido: `crashloop-79d86df4bc-zzzzz`, resolvido como Deployment lab/crashloop (derivado do pod crashloop-79d86df4bc-zzzzz)
  - namespace lab encontrado buscando "crashloop-79d86df4bc-zzzzz" em todos os namespaces
  - Pod lab/crashloop-79d86df4bc-zzzzz não existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Available=False
- Pods do Deployment: 1; coletados: 1
- Pods não prontos, com restarts: 1, no nó worker-1, revisão 2
- Pod `crashloop-79d86df4bc-q8w2e`: Running, 0/1 prontos, 6 restart(s); último término: `app` Error, exit 1, fim 2026-12-14 12:05:00
- Eventos Warning: nenhum na API no momento da coleta
- Log de `app` (Pod/crashloop-79d86df4bc-q8w2e): 1 linha(s) coletada(s), 1 reconhecida(s) como linha de erro
- Log da execução anterior de `app` (Pod/crashloop-79d86df4bc-q8w2e): 1 linha(s) coletada(s), 1 reconhecida(s) como linha de erro

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerCrashing: Pod/crashloop-79d86df4bc-q8w2e, container app

Pod crashloop-79d86df4bc-q8w2e: o container app sai sozinho com código 1 e é reiniciado em loop; a última linha de erro da execução anterior é: error: DB_URL variable is missing.

Evidências:

- `pods/crashloop-79d86df4bc-q8w2e/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/crashloop-79d86df4bc-q8w2e/raw/logs/app.previous.log` `L1`: `2026-12-14T15:05:00Z error: DB_URL variable is missing`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- leia o log inteiro da execução anterior: `kubectl -n lab logs crashloop-79d86df4bc-q8w2e -c app --previous`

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

### Todos os pods, por estado

| Estado | Revisão | Nó | Pods |
|---|---|---|---|
| Não prontos, com restarts | 2 | worker-1 | 1 |

### Pods coletados

pods problemáticos (não prontos, com restarts, Pending, presos na remoção ou encerrados): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| crashloop-79d86df4bc-q8w2e | Running | 0/1 | 6 | Error | [pods/crashloop-79d86df4bc-q8w2e/summary.md](pods/crashloop-79d86df4bc-q8w2e/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 12:00:00 | ReplicaSet/crashloop-5c7d9f8b6a | ReplicaSet criado (revisão 1: app=busybox:1.35) |
| 2026-12-14 12:01:00 | Deployment/crashloop | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 12:05:00 | ReplicaSet/crashloop-79d86df4bc | ReplicaSet criado (revisão 2: app=busybox:1.36) |

## Lacunas da coleta

- pod lab/crashloop-79d86df4bc-zzzzz não existe mais no cluster; coletado o Deployment crashloop derivado do nome
- pod crashloop-79d86df4bc-q8w2e: logs deste pod indisponíveis: sem permissão para get pods/log
