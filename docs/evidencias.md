# Pacote de evidências (schemaVersion 2)

Referência para quem lê o pacote: o time de desenvolvimento e uma IA de apoio à análise. O pacote contém **fatos observados** no Kubernetes, coletados com acesso somente leitura. Não contém diagnóstico.

## Arquivos

| Arquivo | Para quem | Conteúdo |
|---|---|---|
| `resumo.md` | pessoas, card do incidente | Fatos principais primeiro, depois pod ou deployment, nó, linha do tempo, logs, lacunas e notas. Horários no fuso local (padrão America/Sao_Paulo) |
| `evidencias.json` | IA, automação | Os mesmos dados, estruturados, horários em UTC. É a entrada recomendada para uma IA |
| `bruto/pod.yaml` | quem precisa do spec completo | Objeto Pod com `env[].value`, `command`, `args`, probes e lifecycle hooks (`exec` e headers de `httpGet`) e anotações sensíveis redigidos ou mascarados |
| `bruto/deployment.yaml` | idem | Deployment com o template redigido do mesmo jeito |
| `bruto/no.yaml` | só no pacote de nó | Objeto Node sem `status.images` |
| `bruto/logs/<container>.log` e `.previous.log` | quem precisa do log completo | Até `tailLinhas` linhas, credenciais mascaradas. Log vazio não gera arquivo |
| `pods/<pod>/` | pacote de deployment | Um subpacote completo por pod problemático |

## Campos principais de `evidencias.json`

- `fatosPrincipais[]`: seleção do que já está no pacote: término anormal de container, container em waiting, condição `False`, rollout incompleto, nó com pressão, eventos `Warning` agregados por objeto e reason, logs com linhas de erro. Cada item tem `categoria`, `texto` e, quando existe, `quando`.
- `resolucao`: entrada recebida (ex.: nome vindo da trigger) e caminho até o alvo coletado.
- `pod.containers[]`: `estado`, `ultimoTermino` (reason, exitCode, sinal, início e fim), `restartCount`, `requests`, `limits`, `imagem` e `imagemId` (digest em execução), `probes[]` (tipo, ação, initialDelay, period, timeout, thresholds), `env[]` (nome e fonte; nunca o valor) e `obsLogs` (ex.: nunca iniciou, log vazio).
- `pod.owners[]`: ReplicaSet (revisão, imagens, criação) e Deployment. Responde se o pod é de um rollout recente.
- `deployment`: réplicas, condições, `replicaSets[]` por revisão e critério dos pods coletados.
- `no`: condições, `info` (kernel, OS, kubelet, runtime), `alocacao[]` (soma de requests e limits contra allocatable), `pods[]` e `criterioPods`. No pacote de um pod, `pods[]` traz só o mesmo namespace, pods com restarts ou não prontos e os maiores em request de memória; `podsOmitidos` conta o resto.
- `eventos[]`: objeto, tipo, reason, mensagem, contagem, primeiro e último. No pacote de um pod, eventos de rotina do nó ficam de fora.
- `logs[]`: `linhas` (total), `trecho` (últimas linhas distintas; repetidas viram `[repetida N vezes]`, ignorando horários) e `erros` (linhas com error, fatal, panic, exception, caused by, traceback anteriores ao trecho, formato `L<n>: texto`).
- `lacunas[]`: o que **não** pôde ser coletado e por quê.
- `parametros`: limites da coleta (tail, bytes, linhas do trecho, max-pods) e o acesso usado.
- `notas[]`: regras para interpretar ausências.

## Como interpretar ausências

1. Eventos expiram (padrão de 1h no kube-apiserver). Sem evento não quer dizer que o fato não ocorreu.
2. O Kubernetes guarda só o último término de cada container. Reinícios anteriores aparecem apenas em `restartCount`.
3. Logs de um pod removido se perdem. A lacuna registra quando o alvo era um pod que já não existe.
4. Uso real de CPU e memória só existe com metrics-server e permissão em `metrics.k8s.io`. Sem isso, há apenas requests e limits.

## O que nunca sai do cluster

Valores de variáveis de ambiente, secrets e configmaps (sem permissão de leitura) e credenciais reconhecidas em logs, `command`, `args`, probes `exec` e anotações: Bearer e Basic, JWT, usuário e senha em URL, chaves AWS, chaves privadas e pares `password`, `senha`, `secret`, `token`, `api_key` com `=` ou `:`. O mascaramento é por padrão: uma credencial em formato desconhecido pode passar, por isso logs ainda pedem cuidado ao serem encaminhados.
