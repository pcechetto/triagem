# Pacote de evidências (schemaVersion 3)

Referência para quem lê o pacote: o time de desenvolvimento e uma IA de apoio à análise. O pacote contém **fatos observados** no Kubernetes, coletados com acesso somente leitura. Não contém diagnóstico.

O contrato da máquina (chaves do JSON, nomes de arquivo, valores de enum e códigos) é em inglês e só muda com novo `schemaVersion`, registrado no [`CHANGELOG.md`](../CHANGELOG.md). Os textos (`text`, `summary.md`) são para leitura e podem mudar de redação ou idioma: automação deve usar o `code` e os campos estruturados, nunca o texto.

## Idioma

`language` (`en` ou `pt-BR`) diz o idioma dos textos do pacote, o mesmo do `summary.md`. O padrão é inglês; português vem de `--lang pt-BR`, de `TRIAGEM_LANG=pt-BR` ou do locale do sistema (ver [instalação](instalacao.md#idioma)). O idioma muda só estes campos de texto:

- `keyFacts[].text`, `notes[].text` e `gaps[].text`;
- `resolution.resolved` e `resolution.steps`;
- `parameters.access`;
- `pod.containers[].logNote` e `pod.owners[].detail`;
- `deployment.podSelection` e `node.podSelection`.

O resto (chaves, códigos, enums, valores vindos do Kubernetes, logs e arquivos brutos) é igual nos dois idiomas. Os marcadores que a coleta insere nos dados também são fixos, em inglês: `[MASKED]`, `[MASKED: jwt]`, `[MASKED: aws key]`, `[MASKED: private key]` (credencial mascarada), `[REDACTED]` (valor redigido no YAML), `[repeated N times]` (no trecho de log) e, em `env[].source`, `literal, redacted` e `literal, empty`.

## Arquivos

| Arquivo | Para quem | Conteúdo |
|---|---|---|
| `summary.md` | pessoas, card do incidente | Fatos principais primeiro, depois pod ou deployment, nó, linha do tempo, logs, lacunas e notas. Horários no fuso local (padrão America/Sao_Paulo) |
| `evidence.json` | IA, automação | Os mesmos dados, estruturados, horários em UTC. É a entrada recomendada para uma IA |
| `raw/pod.yaml` | quem precisa do spec completo | Objeto Pod com `env[].value`, `command`, `args`, probes e lifecycle hooks (`exec` e headers de `httpGet`) e anotações sensíveis redigidos ou mascarados |
| `raw/deployment.yaml` | idem | Deployment com o template redigido do mesmo jeito |
| `raw/node.yaml` | só no pacote de nó | Objeto Node sem `status.images` |
| `raw/logs/<container>.log` e `.previous.log` | quem precisa do log completo | Até `parameters.tailLines` linhas, credenciais mascaradas. Log vazio não gera arquivo |
| `pods/<pod>/` | pacote de deployment | Um subpacote completo por pod problemático |

## Campos principais de `evidence.json`

- `kind` (`pod`, `deploy` ou `node`), `language`, `target`, `collectedAt`, `context`, `clusterVersion`, `cliVersion`.
- `keyFacts[]`: seleção do que já está no pacote: término anormal de container, container em waiting, condição `False`, rollout incompleto, nó com pressão, eventos `Warning` agregados por objeto e reason, logs com linhas de erro. Cada item tem `code` (tabela abaixo), `category` (`container`, `pod`, `deployment`, `node`, `event`, `log`), `text` e, quando se aplicam, `object` (`Kind/nome`, ex.: `Pod/api-1`), `container`, `condition` (tipo da condição, ex.: `Ready`), `reason` (do Kubernetes, ex.: `OOMKilled`) e `at`. No pacote de deployment, os fatos de container e de log dos pods coletados também sobem para cá, com `object` apontando o pod.
- `resolution`: `input` (ex.: nome vindo da trigger), `resolved` e `steps` (caminho até o alvo coletado).
- `pod.containers[]`: `state` (`type`: `running`, `waiting`, `terminated` ou `unknown`), `lastTermination` (reason, exitCode, signal, `startedAt`, `finishedAt`), `restartCount`, `requests`, `limits`, `image` e `imageId` (digest em execução), `probes[]` (type, action, initialDelay, period, timeout, thresholds), `env[]` (`name` e `source`; nunca o valor) e `logNote` (ex.: nunca iniciou, log vazio).
- `pod.owners[]`: ReplicaSet (revision, images, createdAt) e Deployment. Responde se o pod é de um rollout recente.
- `deployment`: réplicas (`desired`, `ready`, `updated`, `available`, `unavailable`), `conditions`, `replicaSets[]` por revisão (`current` marca a atual) e `podSelection` (critério dos pods em `selectedPods`).
- `node`: `conditions`, `info` (kernel, os, kubelet, runtime, architecture), `allocation[]` (soma de requests e limits contra allocatable), `pods[]` e `podSelection`. No pacote de um pod, `pods[]` traz só o mesmo namespace, pods com restarts ou não prontos e os maiores em request de memória; `podsOmitted` conta o resto.
- `events[]`: `object`, `type`, `reason`, `message`, `source`, `count`, `firstSeen` e `lastSeen`. No pacote de um pod, eventos de rotina do nó ficam de fora.
- `logs[]`: `file`, `lines` (total), `excerpt` (últimas linhas distintas; repetidas viram `[repeated N times]`, ignorando horários), `errorLines` (linhas com error, fatal, panic, exception, caused by, traceback anteriores ao trecho, formato `L<n>: texto`) e `sameAsPrevious`.
- `gaps[]`: o que **não** pôde ser coletado e por quê, cada um com `code` e `text`.
- `parameters`: limites da coleta (`tailLines`, `logByteLimit`, `excerptLines`, `maxPods`) e o acesso usado (`access`).
- `notes[]`: regras para interpretar ausências, com `code` e `text`.
- `rawFiles[]` e `subpackages[]`: caminhos relativos dos arquivos brutos e dos subpacotes.

## Códigos

Um código não muda de significado. Códigos novos podem surgir sem mudar o `schemaVersion`; quem automatiza deve tolerar código desconhecido.

### Fatos (`keyFacts[].code`)

| Código | Quando aparece |
|---|---|
| `PodUnscheduled` | pod sem nó atribuído |
| `ContainerAbnormalTermination` | último término do container com exit diferente de 0 ou reason diferente de Completed (`reason`, ex.: `OOMKilled`) |
| `ContainerWaiting` | container em waiting com reason relevante (`reason`, ex.: `CrashLoopBackOff`, `ImagePullBackOff`) |
| `ContainerTerminated` | container terminado agora com exit diferente de 0 |
| `PodConditionFalse` | condição do pod `False` (`condition`, `reason`) |
| `DeploymentReplicasNotReady` | menos réplicas prontas que desejadas |
| `DeploymentConditionFalse` | condição do deployment `False` (`condition`, `reason`) |
| `DeploymentCurrentRevision` | criação da revisão atual (ReplicaSet e imagens) |
| `NodeConditionAbnormal` | nó não Ready ou com pressão (`condition`, `reason`) |
| `NodeUnschedulable` | nó em cordon |
| `WarningEvent` | eventos Warning agregados por objeto e reason |
| `LogErrorLines` | log com linhas de erro antes do trecho final |

### Notas (`notes[].code`)

| Código | Significado |
|---|---|
| `TimestampsUTC` | horários do JSON em UTC |
| `EventsExpire` | eventos expiram; ausência de evento não prova nada |
| `LastTerminationOnly` | só o último término de cada container é guardado |
| `ValuesRedacted` | valores de env redigidos e credenciais mascaradas |
| `ReadOnlyNoDiagnosis` | coleta somente leitura, sem diagnóstico |

### Lacunas (`gaps[].code`)

| Código | Significado |
|---|---|
| `RawManifestFailed` | YAML bruto do objeto não gerado |
| `EventsNotListed` | eventos de um objeto não listados |
| `EventsExpired` | nenhum evento restante de um pod já removido |
| `InvalidSelector` | selector do deployment inválido |
| `ReplicaSetsNotListed` | ReplicaSets do deployment não listados |
| `OwnerNotRead` | ReplicaSet ou Deployment dono do pod não lido |
| `PodsNotListed` | pods do deployment ou do nó não listados |
| `PodNotCollected` | pod do deployment não coletado |
| `NodeNotRead` | nó do pod não lido |
| `MetricsUnavailable` | sem uso real de CPU e memória (metrics-server ausente ou sem permissão) |
| `LogUnavailable` | log de um container indisponível |
| `PodGone` | o pod pedido não existe mais; coletado o Deployment derivado do nome |
| `LogsLostWithPod` | logs perdidos com a remoção do pod |
| `ClusterVersionUnavailable` | versão do cluster não obtida |

## Como interpretar ausências

1. Eventos expiram (padrão de 1h no kube-apiserver). Sem evento não quer dizer que o fato não ocorreu.
2. O Kubernetes guarda só o último término de cada container. Reinícios anteriores aparecem apenas em `restartCount`.
3. Logs de um pod removido se perdem. A lacuna `LogsLostWithPod` registra quando o alvo era um pod que já não existe.
4. Uso real de CPU e memória só existe com metrics-server e permissão em `metrics.k8s.io`. Sem isso, há a lacuna `MetricsUnavailable` e apenas requests e limits.

## O que nunca sai do cluster

Valores de variáveis de ambiente, secrets e configmaps (sem permissão de leitura) e credenciais reconhecidas em logs, `command`, `args`, probes `exec` e anotações: Bearer e Basic, JWT, usuário e senha em URL, chaves AWS, chaves privadas e pares `password`, `senha`, `secret`, `token`, `api_key` com `=` ou `:`. O mascaramento é por padrão: uma credencial em formato desconhecido pode passar, por isso logs ainda pedem cuidado ao serem encaminhados.
