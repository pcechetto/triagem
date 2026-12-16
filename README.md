# triagem

CLI de coleta de evidências para incidentes no Kubernetes. A partir do nome que veio no alerta (pod, deployment ou nó), gera um pacote com `summary.md` para leitura humana, `evidence.json` para automação ou IA e os arquivos brutos. Só coleta, sem diagnóstico, e somente leitura.

## Instalação

Binário único para WSL, macOS e Windows: sem Go, sem administrador e sem mudança nos clusters.

WSL, Linux ou macOS:

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://github.com/pcechetto/triagem/releases/latest/download/install.ps1 | iex
```

O instalador baixa o pacote do seu sistema na [última release](https://github.com/pcechetto/triagem/releases/latest), confere o SHA256 e instala na pasta do usuário. Sem acesso direto à internet, baixe o pacote pelo navegador e rode o instalador que vem dentro dele. O instalador do Windows ainda não foi validado numa máquina Windows; no WSL e no macOS, sim.

Para atualizar, rode o mesmo comando. Para instalar uma versão fixa em vez da mais recente, ou verificar o atestado antes, veja [Segurança da instalação](docs/instalacao.md#segurança-da-instalação).

Depois, num terminal novo:

```sh
triagem doctor --context <cluster>      # confere acesso; não altera nada
```

Detalhes por sistema, problemas comuns e como publicar uma versão: [`docs/instalacao.md`](docs/instalacao.md).

## Uso

Copie o nome que a trigger do Zabbix trouxe e escolha o cluster pelo host do alerta:

| A trigger trouxe | Comando |
|---|---|
| namespace e pod | `triagem --context <cluster> collect loja/api-7c9f8d6b5-x2k4q` |
| só o pod | `triagem --context <cluster> collect api-7c9f8d6b5-x2k4q` |
| namespace e deployment | `triagem --context <cluster> collect loja/api` |
| só o deployment | `triagem --context <cluster> collect api` |

Resolução do alvo:
1. pod existente;
2. senão, deployment existente;
3. senão, se o nome tiver o formato `<deployment>-<hash>-<sufixo>` de um pod já substituído, o deployment derivado. Os eventos do pod antigo ainda são buscados pelo nome; os logs dele se perderam.

Namespace, em ordem:
1. o do alvo (`loja/api`);
2. o de `-n/--namespace`;
3. o do contexto, definido pelo kubens ou por `kubectl config set-context --current --namespace <ns>`. Se o alvo não estiver lá, segue para o passo 4 e o resumo registra isso;
4. busca em todos os namespaces. Se o nome existir em mais de um, a CLI lista os candidatos e pede `-n`.

Sem `--context`, vale o current-context. Já dentro do contexto e do namespace certos, basta `triagem pod <pod>` ou `triagem deploy <deployment>`.

Outros comandos:

```
triagem pod [<namespace>/]<pod> [-n <namespace>]
triagem deploy [<namespace>/]<deployment> [-n <namespace>] [--max-pods 5]
triagem node <nó>
triagem doctor
triagem version
```

Flags globais: `--context`, `--kubeconfig`, `--output-dir` (padrão `./triagem-out`), `--tail 500`, `--max-pods 5`, `--timezone America/Sao_Paulo`, `--timeout 60s`, `--impersonate`, `--lang`. Também funciona como plugin: `kubectl triagem collect ...`.

## O pacote

`./triagem-out/<UTC>_<tipo>_<ns>_<nome>/` (nó: `<UTC>_node_<nome>/`), com permissões 0700/0600. Duas coletas do mesmo alvo no mesmo segundo viram `<nome>-2`, `<nome>-3`:

- `summary.md`: fatos principais primeiro, depois pod ou deployment, nó, linha do tempo de eventos e términos, trechos de log, lacunas da coleta e notas. Horários no fuso de `--timezone` (padrão America/Sao_Paulo), não no da máquina.
- `evidence.json`: os mesmos dados estruturados, em UTC, para automação ou IA. Chaves em inglês (`schemaVersion: 3`); fatos, notas e lacunas trazem um `code` estável, que é o que a automação deve usar, além do `text` legível.
- `raw/`: `pod.yaml`, `deployment.yaml` ou `node.yaml`, redigidos, e os logs de cada container (atual e `previous`): as últimas `--tail` linhas, com credenciais mascaradas.
- `pods/<pod>/`: no pacote de deployment, um subpacote para cada pod problemático (não pronto, com restarts ou Pending), até `--max-pods`.

Referência dos campos, dos códigos e de como interpretar ausências: [`docs/evidencias.md`](docs/evidencias.md). Mudanças de formato: [`CHANGELOG.md`](CHANGELOG.md). Exemplos reais gerados no laboratório, com dados sintéticos, nos dois idiomas: [`exemplos/en/`](exemplos/en/) e [`exemplos/pt-BR/`](exemplos/pt-BR/).

## Idioma

Mensagens, ajuda, `summary.md` e os textos do `evidence.json` saem em inglês por padrão, ou em português do Brasil. A escolha segue esta ordem: `--lang pt-BR`, a variável `TRIAGEM_LANG=pt-BR`, o locale do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG` começando com `pt`; no Windows, o idioma da interface) e, por fim, inglês. O contrato do JSON (chaves e códigos) não muda com o idioma. No WSL, o `LANG` padrão é `C.UTF-8`: defina `TRIAGEM_LANG=pt-BR` no `~/.bashrc` para ter português.

## Segurança

- **Somente leitura no cliente** (`internal/kube/readonly.go`): todo pedido ao kube-apiserver passa por uma trava antes de sair da máquina. Ela só permite GET (mais o POST de SelfSubjectAccessReview do `doctor`, que não grava nada) e bloqueia secrets, configmaps, exec, attach, portforward e proxy, mesmo que a credencial permita. Tem teste próprio.
- **Credencial:** por padrão, a do próprio analista. O audit log do cluster registra quem coletou. O campo `parameters.access` do pacote registra o modo usado.
- **Redação:** no `pod.yaml` e no `deployment.yaml`, valores de `env` viram `[REDACTED]` e a anotação `last-applied-configuration` sai. Credenciais reconhecidas são mascaradas em logs, `command`, `args`, probes e lifecycle hooks (`exec` e headers de `httpGet`): Bearer, JWT, senha em URL, `password=`, chaves AWS e privadas. Headers como `Authorization` e `Cookie` e anotações com nome de credencial (`token`, `secret`, `password`...) são redigidos inteiros. É mascaramento por padrão: formatos desconhecidos passam, por exemplo senha como argumento solto (`redis-cli -a <senha>`) ou `--pass=`.
- **Pacote em disco:** diretórios 0700 e arquivos 0600. No WSL, grave no home do Linux: em `/mnt/c/...` essas permissões não valem e a pasta pode sincronizar com o OneDrive (a CLI avisa).
- **Instalação:** sem administrador, só no usuário atual. O que muda na máquina e como verificar o atestado antes de instalar está em [docs/instalacao.md](docs/instalacao.md#segurança-da-instalação).
- **Opcional, `--impersonate`:** a CLI impersona `triagem` (grupo `triagem:leitura`), e o RBAC do cluster também passa a limitar a coleta a get, list e watch, sem secrets nem configmaps (`deploy/rbac-leitura.yaml` e `deploy/rbac-impersonar.yaml`). É o mesmo RBAC que a fase 3, de execução automática sem pessoa por trás, vai exigir. `deploy/rbac-metricas.yaml` libera métricas e também é opcional.

## Desenvolvimento

Laboratório local com kind sobre Colima. Legenda: [L] somente leitura, [M] altera a máquina local, [C] altera o cluster de laboratório.

```sh
brew install go colima docker kind kubectl                 # [M]
colima start --cpu 4 --memory 6 --disk 40 --vm-type vz     # [M]
make test                                                  # [L] testes unitários (client-go fake) e golden files
make cluster                                               # [C] cria o cluster kind
make rbac && make rbac-check                               # [C] aplica o RBAC e a SA do lab; [L] valida com kubectl auth can-i
make e2e                                                   # [C] 6 cenários de falha + coleta pela SA do lab com --impersonate
make exemplos                                              # [C][M] regenera exemplos/en e exemplos/pt-BR (apaga 1 pod do lab)
make build && bin/triagem doctor --context kind-triagem    # [M] compila; [L] confere acesso
make release VERSAO=v0.x.y                                 # [M] gera dist/ com pacotes, instaladores e SHA256SUMS
make limpar-cluster                                        # [C] apaga o cluster kind
```

Para atualizar os golden files depois de mudar o formato do resumo ou do JSON: `go test ./internal/report -update` [M], e revise o diff. Mudança no golden do JSON é mudança de contrato e vai para o `CHANGELOG.md`.

`deploy/lab-sa.yaml` é só do laboratório: a SA não tem leitura própria, e o e2e prova que, sem impersonation, ela não lê nada.

Licença: [Apache-2.0](LICENSE).

Roteiro: fase 1 (coleta, atual); fase 2 (regras de diagnóstico citando a evidência); fase 3 (disparo pelo alerta, Helm, EKS); fase 4 (rascunho de card por LLM, só com dados sintéticos até aprovação).
