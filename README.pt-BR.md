# triagem

[English](README.md)

CLI de coleta de evidências para incidentes no Kubernetes. A partir do nome que veio no alerta (pod, deployment ou nó), gera um pacote com `summary.md` para leitura humana, `evidence.json` para automação ou IA e os arquivos brutos. Somente leitura. Além dos fatos, regras fixas levantam [hipóteses](#hipóteses), como container morto por memória, probe falhando ou nó sem contato, e citam a evidência em que se apoiam: arquivo, caminho no JSON e valor.

## Instalação

Binário único para Linux (inclusive WSL), macOS e Windows: sem Go, sem administrador e sem mudança nos clusters.

Linux, WSL ou macOS:

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://github.com/pcechetto/triagem/releases/latest/download/install.ps1 | iex
```

O instalador baixa o pacote do seu sistema na [última release](https://github.com/pcechetto/triagem/releases/latest), confere o SHA256 e instala na pasta do usuário. Sem acesso direto à internet, baixe o pacote pelo navegador e rode o instalador que vem dentro dele. O CI roda os instaladores no Linux, no macOS e no Windows Server (PowerShell 5.1).

Para atualizar, rode o mesmo comando. Para instalar uma versão fixa em vez da mais recente, ou verificar o atestado antes, veja [Segurança da instalação](docs/install.pt-BR.md#segurança-da-instalação).

Depois, num terminal novo:

```sh
triagem doctor --context <cluster>      # confere acesso; não altera nada
```

Para completar comandos, contextos e flags com Tab, veja [Completion](docs/install.pt-BR.md#completion).

Detalhes por sistema e problemas comuns: [`docs/install.pt-BR.md`](docs/install.pt-BR.md).

## Uso

Copie o nome que veio no alerta e escolha o cluster com `--context`:

| O alerta trouxe | Comando |
|---|---|
| namespace e pod | `triagem --context <cluster> collect loja/api-7c9f8d6b5-x2k4q` |
| só o pod | `triagem --context <cluster> collect api-7c9f8d6b5-x2k4q` |
| namespace e deployment | `triagem --context <cluster> collect loja/api` |
| só o deployment | `triagem --context <cluster> collect api` |
| nó | `triagem --context <cluster> node worker-03` |

O formato `<tipo>/<nome>` do kubectl também funciona, com o namespace em `-n`: `pod/<pod>`, `deploy/<deployment>`, `deployment.apps/<deployment>` e `node/<nó>`. Um StatefulSet, DaemonSet, Job ou CronJob é coletado por um dos pods dele.

Resolução do alvo:
1. pod existente;
2. senão, deployment existente;
3. senão, se o nome tiver o formato `<deployment>-<hash>-<sufixo>` de um pod já substituído, o deployment derivado. Os eventos do pod antigo ainda são buscados pelo nome; os logs dele se perderam. Um hash só com dígitos pode ser de um pod de CronJob: o deployment só é usado se o ReplicaSet `<deployment>-<hash>` existir. Um Deployment de nome longo tem pods com nome de 63 caracteres, cortado pelo Kubernetes sem o `-<hash>-`: para esses, o deployment cujo nome bate com a parte que ficou.

Namespace, em ordem:
1. o do alvo (`loja/api`);
2. o de `-n/--namespace`;
3. o do contexto, definido pelo kubens ou por `kubectl config set-context --current --namespace <ns>`. Se o alvo não estiver lá, segue para o passo 4 e o resumo registra isso. O Deployment derivado do nome de um pod substituído também sai do passo 4;
4. busca em todos os namespaces. Se o nome existir em mais de um, a CLI lista os candidatos e pede `-n`.

Sem `--context`, vale o current-context.

Outros comandos:

```
triagem pod [<namespace>/]<pod> [-n <namespace>]
triagem deploy [<namespace>/]<deployment> [-n <namespace>]
triagem node [node/]<nó>
triagem doctor
triagem serve      # modo webhook, veja abaixo
triagem version
```

O alvo pode ser colado como veio: com aspas ou pontuação em volta, como `<namespace>:<nome>`, como `<tipo>/<nome>` ou como o kubelet escreve, `<pod>_<namespace>(<uid>)`. Se ele não estiver lá, o erro diz o que o cluster tem com esse nome e o comando para coletar. O terminal mostra o que foi coletado e o contexto: confira os dois.

Durante a coleta, o terminal mostra o andamento e, no fim, o que foi observado e as hipóteses; sem hipótese, os fatos principais. As evidências, os próximos passos e o resto ficam no `summary.md`. Tudo isso vai para o stderr: o stdout só tem a linha com o caminho do pacote.

`pod` e `deploy` procuram só esse tipo, como `collect --type pod|deploy`; `pod` ainda cai no deployment derivado quando o pod foi substituído.

Flags globais: `--context`, `--kubeconfig`, `--output-dir` (padrão `./triagem-out`), `--tail 500`, `--max-pods 5`, `--timezone` (padrão: o da máquina), `--timeout 60s`, `--impersonate`, `--lang`. Ctrl-C guarda o que já foi coletado num pacote parcial e sai com erro. Também funciona como plugin do kubectl: `kubectl triagem collect ...`.

## Dentro do Rancher

Para quem não usa terminal, a extensão do Rancher põe "Coletar evidências" no menu dos pods, Deployments e nós, e uma página em cada cluster. Ela usa a sessão da própria pessoa no Rancher, não instala nada nos clusters e baixa o mesmo pacote. Um admin a instala uma vez no Rancher, 2.10 ou mais novo: [`docs/rancher-extension.pt-BR.md`](https://github.com/pcechetto/triagem/blob/main/docs/rancher-extension.pt-BR.md).

## Modo webhook

`triagem serve` recebe alertas do Alertmanager, ou um JSON genérico de outras ferramentas, e coleta na hora, antes de os eventos expirarem e os logs anteriores se perderem. Os pacotes ficam no servidor, onde você lista e baixa. Ele sempre usa `--impersonate` e dois tokens: o que fica na ferramenta de monitoramento não lê pacotes. Como rodar e configurar: [`docs/webhook.md`](docs/webhook.md) (em inglês). A instalação é por um chart Helm.

## O pacote

`./triagem-out/<UTC>_<tipo>_<ns>_<nome>/` (nó: `<UTC>_node_<nome>/`), com permissões 0700/0600. Duas coletas do mesmo alvo no mesmo segundo viram `<nome>-2`, `<nome>-3`:

- `summary.md`: primeiro o que foi observado, com os valores, mesmo quando não há nada errado; depois as hipóteses, quando uma regra se aplica, pod ou deployment, nó, linha do tempo de eventos e términos, trechos de log, lacunas da coleta e notas. Horários no fuso da máquina, ou no de `--timezone` (um nome IANA, como `America/Sao_Paulo`), com o fuso e o deslocamento de UTC no cabeçalho.
- `evidence.json`: os mesmos dados estruturados, em UTC, para automação ou IA. Fatos, hipóteses, notas e lacunas trazem um `code` estável, que é o que a automação deve usar, além do `text` legível. Cada hipótese lista as evidências (arquivo, ponteiro JSON ou linha do log, e valor) e próximos passos só de leitura.
- `raw/`: `pod.yaml` ou `deployment.yaml` (redigidos) ou `node.yaml`, e os logs de cada container (atual e `previous`): as últimas `--tail` linhas, com credenciais mascaradas.
- `pods/<pod>/`: no pacote de deployment, um subpacote para cada pod problemático (não pronto, com restarts, Pending, preso na remoção ou encerrado), até `--max-pods`, começando pelo mais grave de cada estado e, depois, de cada revisão e nó; se nenhum estiver com problema agora, também o pod saudável mais novo como referência. Um pod em remoção normal, como na redução de réplicas, só ocupa a vaga que sobrar. O `summary.md` conta todos os pods por estado, revisão e nó.

Referência dos campos e dos códigos, e como interpretar ausências: [`docs/evidence.md`](docs/evidence.md) (em inglês). Mudanças de formato: [`CHANGELOG.md`](CHANGELOG.md). Pacotes reais do laboratório, com dados sintéticos, nos dois idiomas: [`examples/pt-BR/`](examples/pt-BR/) e [`examples/en/`](examples/en/).

## Hipóteses

Regras fixas leem o pacote, nunca o cluster, e não há IA envolvida. Uma hipótese é uma causa provável para conferir primeiro, não uma causa raiz confirmada:

| Código | Significado |
|---|---|
| `PodCreationFailing` | o Kubernetes recusa criar pods do Deployment: um ResourceQuota cheio, o nível de PodSecurity do namespace ou uma ServiceAccount que não existe, por exemplo |
| `PodUnschedulable` | o scheduler não encontra nó para o pod |
| `ImagePullFailing` | a imagem de um container não pode ser baixada |
| `MemoryLimitExceeded` | um container foi morto por memória (OOMKilled) |
| `LivenessProbeFailing` | o kubelet reinicia um container porque a liveness probe dele falha |
| `StartupProbeFailing` | o kubelet reinicia um container porque a startup probe dele falha antes de a aplicação subir |
| `ReadinessProbeFailing` | um container não está pronto porque a readiness probe dele falha |
| `ContainerCrashing` | um container termina com erro e é reiniciado em loop |
| `ContainerNotStarting` | o runtime não consegue iniciar um container: o programa dele não existe ou não pode ser executado, ou uma montagem é inválida, por exemplo |
| `ContainerCompletesInLoop` | um container termina com código 0 e é reiniciado em loop, porque a `restartPolicy` é `Always` |
| `ContainerExitedWithError` | um container terminou com erro e não foi reiniciado, e o pod dele terminou como `Failed`, como em um Job que falha |
| `VolumeClaimNotBound` | um PersistentVolumeClaim do pod não tem volume, e o pod fica esperando |
| `PodEvicted` | o kubelet despejou (eviction) ou recusou o pod |
| `NodeNotReady` | um nó perdeu contato com o control plane, ou o kubelet dele informa que o nó não está pronto |
| `NodeUnderPressure` | um nó informa pressão de memória, disco ou PID |
| `ConfigMapOrSecretMissing` | um container ou um volume referencia um ConfigMap, Secret ou chave que não foi encontrado, e o pod não inicia |
| `VolumeNotMounting` | um volume do pod não pode ser ligado ao nó dele ou montado ali, e o pod não inicia |
| `PodSandboxFailing` | o nó não consegue criar o sandbox do pod, que guarda a rede dele (o plugin de rede falhou, por exemplo), e nenhum container inicia |
| `InitContainerNotFinishing` | um init container está rodando há algum tempo sem terminar, e os containers do pod esperam por ele |
| `SidecarNotStarted` | os containers do pod esperam um sidecar nativo que não passa na startup probe |
| `ReadinessGateNotMet` | os containers estão prontos, mas o pod espera uma condição dos `readinessGates`, que outro controller marca |
| `RemovalHeldByFinalizer` | o pod está sendo removido e não tem mais nada para parar, mas os finalizers dele, que o texto cita, o mantêm em `Terminating` |

O critério de cada regra e o que ela cita: [`docs/evidence.md`](docs/evidence.md) (em inglês).

## Idioma

Mensagens, ajuda, `summary.md` e os textos do `evidence.json` saem em inglês por padrão, ou em português do Brasil. A escolha segue esta ordem: `--lang pt-BR`, a variável `TRIAGEM_LANG=pt-BR`, o locale do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG` começando com `pt`; no Windows, o idioma da interface) e, por fim, inglês. O contrato do JSON (chaves e códigos) não muda com o idioma. Os títulos fixos da ajuda (`Usage`, `Flags`) e os erros de sintaxe do comando saem sempre em inglês. No WSL, o `LANG` padrão é `C.UTF-8`: defina `TRIAGEM_LANG=pt-BR` no `~/.bashrc` para ter português ([detalhes por sistema](docs/install.pt-BR.md#idioma)).

## Segurança

- **Somente leitura no cliente** (`internal/kube/readonly.go`): todo pedido ao kube-apiserver passa por uma trava antes de sair da máquina. Ela só permite GET e HEAD (mais o POST de SelfSubjectAccessReview do `doctor`, que não grava nada) e bloqueia secrets, configmaps, exec, attach, portforward e proxy, mesmo que a credencial permita.
- **Credencial:** por padrão, a do próprio analista. O audit log do cluster registra quem coletou. O campo `parameters.access` do pacote registra o modo usado.
- **Redação:** no `pod.yaml` e no `deployment.yaml`, valores de `env` viram `[REDACTED]` e a anotação `last-applied-configuration` sai. As anotações do `node.yaml` passam pelo mesmo tratamento. Credenciais reconhecidas são mascaradas em logs, nas mensagens de eventos e de status (inclusive a mensagem de término do container), `command`, `args`, probes e lifecycle hooks (`exec`, caminho e headers de `httpGet`): Bearer, Basic e os outros esquemas de `Authorization`, JWT, cookies, senha ou token em URL, `jdbc:oracle:thin:user/<senha>@host`, `<password>...</password>`, `password=`, `AccountKey=`, `DB_PASS=`, `DBPASS=`, `--password <valor>`, `passphrase=`, `JSESSIONID=` e `session_id=`, `curl -u usuario:<senha>`, `mysql -p<senha>`, `redis-cli -a <senha>`, `ldapsearch -w <senha>`, `sshpass -p <senha>`, os tokens do GitHub, do GitLab, do Slack, do Google, do npm, do Hugging Face e do Stripe, webhooks do Slack, a assinatura de um SAS do Azure (`sig=`), chaves AWS e privadas. Headers como `Authorization` e `Cookie` e anotações com nome de credencial (`token`, `secret`, `password`...) são redigidos inteiros. É mascaramento por padrão: formatos desconhecidos passam, por exemplo senha como argumento solto (`myapp login <senha>`). Só credenciais são mascaradas: dado pessoal que a aplicação escreve no log, como e-mail, CPF ou número de cartão, sai como está.
- **Pacote em disco:** diretórios 0700 e arquivos 0600. No WSL, grave no home do Linux: em `/mnt/c/...` essas permissões não valem e a pasta pode sincronizar com o OneDrive (a CLI avisa).
- **Instalação:** sem administrador, só no usuário atual. O que muda na máquina e como verificar o atestado antes de instalar: [Segurança da instalação](docs/install.pt-BR.md#segurança-da-instalação).
- **Opcional, `--impersonate`:** a CLI impersona `triagem` (grupo `triagem:read`), e o RBAC do cluster também passa a limitar a coleta a get, list e watch, sem secrets nem configmaps (`deploy/rbac-read.yaml` e `deploy/rbac-impersonate.yaml`). O modo webhook, que não tem uma pessoa por trás de cada execução, sempre o exige. `deploy/rbac-metrics.yaml` libera métricas e também é opcional.

Achou uma vulnerabilidade? Veja [`SECURITY.md`](SECURITY.md) (em inglês).

## Desenvolvimento

Laboratório local com kind sobre Colima, cenários de falha, e2e, golden files e como publicar uma versão: [`docs/development.md`](https://github.com/pcechetto/triagem/blob/main/docs/development.md) (em inglês). Os testes unitários só precisam de Go: `make test`.

## Roteiro

1. Coleta (pronta): o pacote de evidências descrito acima.
2. Regras de diagnóstico que citam a evidência (pronta): as [hipóteses](#hipóteses) acima, cada uma com um cenário no laboratório.
3. Modo webhook (pronto): servidor, imagem de container e chart Helm, testados no kind com o Alertmanager. A seguir: EKS e testes reais com Zabbix e Datadog.

Licença: [Apache-2.0](LICENSE).
