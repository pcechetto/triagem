# Instalação

[English](install.md)

Legenda: [L] somente leitura, [M] altera a máquina local, [C] altera o cluster.

A triagem é um binário único. Não precisa de Go, de privilégio de administrador nem de mudança nos clusters: ela usa o kubeconfig que você já tem (EKS, Rancher ou qualquer outro). Cada pacote traz um instalador que copia o binário, ajusta o PATH e confere que ele roda.

Escolha o pacote do seu sistema:

| Sistema | Pacote |
|---|---|
| WSL ou Linux (x86) | `triagem_<versao>_linux_amd64.tar.gz` |
| Linux ARM64 | `triagem_<versao>_linux_arm64.tar.gz` |
| macOS Apple Silicon (M1 ou mais novo) | `triagem_<versao>_darwin_arm64.tar.gz` |
| macOS Intel | `triagem_<versao>_darwin_amd64.tar.gz` |
| Windows | `triagem_<versao>_windows_amd64.zip` |

Os pacotes ficam na [última release](https://github.com/pcechetto/triagem/releases/latest). Cada sistema também pode instalar com um comando só, sem baixar o pacote à mão: o instalador baixa o pacote certo e confere o SHA256 antes de instalar.

## 1. WSL

O WSL é um Linux à parte: use o kubeconfig e a AWS CLI de dentro dele, não os do Windows.

**Com o pacote baixado** no navegador do Windows, ele fica em `Downloads`:

```sh
cd /mnt/c/Users/<seu-usuário-windows>/Downloads
tar -xzf triagem_<versao>_linux_amd64.tar.gz           # [M]
sh triagem_<versao>_linux_amd64/install.sh             # [M] instala em ~/.local/bin e ajusta o PATH
```

**Com um comando:**

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh   # [M]
```

O instalador:
- copia o binário para `~/.local/bin`, sem `sudo`;
- cria o atalho `kubectl-triagem`, que permite usar `kubectl triagem ...`;
- acrescenta `~/.local/bin` ao PATH no `~/.bashrc` (ou `~/.zshrc`), se ainda não estiver lá;
- se não houver `~/.kube/config` no WSL, mostra onde está o kubeconfig do Windows e o comando para copiá-lo.

Kubeconfig do EKS chama o comando `aws`: instale a AWS CLI dentro do WSL.

Rode a triagem a partir do home do Linux (`cd ~`), não de `/mnt/c/...`. Num drive do Windows, as permissões 0700/0600 do pacote não valem e a pasta pode estar sincronizada com o OneDrive; a CLI avisa quando isso acontece.

## 2. macOS

**Com o pacote baixado:** dê dois cliques no `.tar.gz` em `Downloads` para extrair. Depois, no Terminal:

```sh
sh ~/Downloads/triagem_<versao>_darwin_arm64/install.sh     # [M]
```

**Com um comando:**

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh   # [M]
```

O instalador faz o mesmo que no WSL (`~/.local/bin`, `kubectl-triagem`, PATH no `~/.zshrc`). Com bash, o PATH vai para o arquivo que um shell de login lê: o primeiro que existir entre `~/.bash_profile`, `~/.bash_login` e `~/.profile`. Ele também remove a quarentena do Gatekeeper, porque o binário não é assinado e o macOS bloquearia a primeira execução.

## 3. Windows (PowerShell, fora do WSL)

**Com o pacote baixado:** clique com o botão direito no `.zip`, escolha **Extrair tudo** e dê dois cliques em `install.cmd`, dentro da pasta extraída.

**Com um comando** (PowerShell):

```powershell
irm https://github.com/pcechetto/triagem/releases/latest/download/install.ps1 | iex   # [M]
```

O instalador:
- copia `triagem.exe` e `kubectl-triagem.exe` para `%LOCALAPPDATA%\Programs\triagem`, sem administrador;
- remove a marca de "baixado da internet" (SmartScreen);
- acrescenta a pasta ao PATH do usuário.

Abra um terminal novo depois de instalar. O CI roda este instalador no Windows Server com o PowerShell 5.1; o SmartScreen e as políticas da empresa (GPO) ficam fora do teste. Se falhar, extraia o `.zip` e rode `triagem.exe` direto da pasta.

O `install.cmd` roda o `install.ps1` com `-ExecutionPolicy Bypass`, o que vale só para essa execução e não muda a política da máquina. Se uma GPO da empresa impuser `AllSigned`, o script será recusado. Nesse caso, instale à mão: copie `triagem.exe` para uma pasta sua e acrescente essa pasta ao PATH do usuário.

## 4. Conferir o acesso (todos os sistemas)

```sh
triagem doctor --context <cluster>    # [L] confere API, credencial e as permissões que a coleta usa
triagem --context <cluster> collect <nome-do-alerta>   # [M] grava o pacote em ./triagem-out
```

O `doctor` usa SelfSubjectAccessReview, a mesma API do `kubectl auth can-i`, e não grava nada. Ele mostra o que falta e o efeito disso no pacote. Exemplo: sem `pods/log`, o pacote sai sem logs. Só a falta de `list pods` impede a coleta.

Se o seu acesso se limita a alguns namespaces, confira um deles com `triagem doctor --context <cluster> -n <namespace>` (sem `-n`, vale o namespace do contexto ou, sem ele, todos). A coleta funciona ali, desde que cada alvo traga o namespace (`<namespace>/<nome>` ou `-n`): um alvo sem namespace é procurado em todos, o que exige `list` em pods e Deployments no cluster inteiro.

Problemas comuns:

| Sintoma | Causa provável |
|---|---|
| `triagem: command not found` logo após instalar | Terminal aberto antes da instalação: abra um novo. Se o instalador disse que não conseguiu escrever no arquivo do shell, acrescente a linha que ele mostrou |
| `executable aws not found` | kubeconfig do EKS usa a AWS CLI, que não está no PATH (no WSL, instale dentro do WSL) |
| `executable rancher not found` | O kubeconfig do [Rancher](#rancher) não tem token e chama a CLI do Rancher, que não está no PATH |
| Token expirado ou `Unauthorized` | EKS: `aws sso login`. Rancher: baixe de novo o kubeconfig |
| `clusters.management.cattle.io ... is forbidden` | [Rancher](#rancher). Com `User "system:unauthenticated"`, o token venceu: baixe de novo o kubeconfig. Com o seu usuário, você não é membro daquele cluster |
| `no such host`, `i/o timeout` | VPN desligada ou proxy. O client-go respeita `HTTPS_PROXY` e `NO_PROXY`; o endereço da API do cluster costuma precisar estar em `NO_PROXY` |
| `x509: certificate signed by unknown authority` | Proxy corporativo inspecionando TLS ou kubeconfig de outro cluster |

Para remover: `sh install.sh --uninstall` (WSL e macOS) ou `install.cmd -Uninstall` (Windows).

### Rancher

Use o kubeconfig que o Rancher gera para o cluster. O triagem passa pelo endereço do Rancher, com o seu token, e lê o que os seus papéis no Rancher permitem. Nada é instalado no Rancher.

- **O token vence,** em 30 dias por padrão (em versões antigas, como a 2.6, não vence por padrão). O Rancher então responde 403, e não `Unauthorized`; a mensagem está na tabela acima.
- **Papéis.** `View All Projects` e `View Nodes`, os dois no cluster, bastam para o pacote completo. Com `Read Only` em um projeto, colete com `-n <namespace>`: o pacote sai sem os dados do nó, e diz isso.
- **Kubeconfig sem token.** Se o admin do Rancher desligou o token, o kubeconfig chama o comando `rancher`: instale a CLI do Rancher.
- **Acesso direto.** Em clusters RKE2 e K3s com o Authorized Cluster Endpoint ligado, o kubeconfig traz mais um contexto, que não passa pelo Rancher. Só o [`--impersonate`](#5-opcional-garantia-também-pelo-rbac---impersonate) precisa dele.

Conferido com o Rancher v2.16.0 e v2.6.10, um cluster K3s registrado nele e usuários locais do Rancher.

### Idioma

A triagem sai em inglês, a não ser que encontre português, nesta ordem: `--lang pt-BR` no comando, a variável `TRIAGEM_LANG`, o locale do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG` começando com `pt`) e, no Windows, o idioma da interface. `TRIAGEM_LANG` com valor desconhecido é erro, para o engano não passar despercebido.

| Sistema | O que costuma acontecer | Para fixar em português |
|---|---|---|
| WSL | `LANG=C.UTF-8` por padrão: sai em inglês | `echo 'export TRIAGEM_LANG=pt-BR' >> ~/.bashrc` [M] |
| macOS | o Terminal define `LANG` pela região do sistema | `echo 'export TRIAGEM_LANG=pt-BR' >> ~/.zshrc` [M] |
| Windows | segue o idioma da interface do Windows | `setx TRIAGEM_LANG pt-BR` [M] (vale em terminais novos) |

Para conferir sem mudar nada: `triagem --help` [L] mostra a ajuda no idioma escolhido. Os instaladores seguem a mesma regra nas mensagens deles.

### Completion

Com ele, o Tab completa os comandos e as flags, os contextos do seu kubeconfig em `--context` e os valores de `--type` e `--lang`. Ele nunca chama o cluster, por isso não sugere pods nem namespaces.

| Shell | Para ativar (vale em terminais novos) |
|---|---|
| bash | `echo 'source <(triagem completion bash)' >> ~/.bashrc` [M]. Precisa do pacote `bash-completion` e do bash 4 ou mais novo: o bash do macOS não serve |
| zsh | `echo 'source <(triagem completion zsh)' >> ~/.zshrc` [M]. O `.zshrc` precisa ter `autoload -U compinit; compinit` antes dessa linha |
| fish | `mkdir -p ~/.config/fish/completions; triagem completion fish > ~/.config/fish/completions/triagem.fish` [M] |
| PowerShell | `if (!(Test-Path $PROFILE)) { New-Item -Force $PROFILE }; Add-Content $PROFILE 'triagem completion powershell \| Out-String \| Invoke-Expression'` [M] |

### Somente leitura

Todo pedido ao kube-apiserver passa por uma trava no próprio cliente antes de sair da máquina. Ela só permite GET e HEAD e bloqueia secrets, configmaps, exec, attach, portforward e proxy, mesmo que a sua credencial permita. A única exceção é o POST de SelfSubjectAccessReview do `doctor`, que não grava nada. O audit log do cluster registra você como quem coletou.

### Segurança da instalação

Para quem precisa avaliar antes de instalar numa máquina corporativa.

**O que os instaladores alteram** (só no usuário atual, sem `sudo` nem administrador):

| | WSL, Linux e macOS (`install.sh`) | Windows (`install.ps1`) |
|---|---|---|
| Binário | `~/.local/bin/triagem` e o atalho `kubectl-triagem` | `%LOCALAPPDATA%\Programs\triagem\` |
| PATH | uma linha marcada `# triagem: PATH` no rc do shell, se faltar (no zsh, o que está em `ZDOTDIR`). Se não puder escrever no arquivo, o instalador mostra a linha e não muda nada ali | PATH do usuário |
| Avisos do sistema | macOS: remove a quarentena só do binário instalado | remove a marca "baixado da internet" só dos `.exe` da pasta |

O `install.sh` roda o binário novo (`triagem version`) antes de trocar o que está instalado: se ele não rodar, o instalado fica. `sh install.sh --help` mostra as opções e não muda nada; um argumento desconhecido é recusado.

Os dois instaladores avisam quando removem a quarentena ou a marca. O binário não é assinado; sem isso, o Gatekeeper ou o SmartScreen bloqueiam a primeira execução. O `install.cmd` roda o `install.ps1` com `-ExecutionPolicy Bypass` só nesse processo, sem mudar a política do sistema.

**O que não alteram:** nada no cluster, nenhum serviço, tarefa agendada ou configuração do sistema. O binário não tem telemetria e só fala com o kube-apiserver do kubeconfig. O exec plugin do kubeconfig (por exemplo, `aws eks get-token`) roda como no kubectl.

**Verificar antes de instalar.** O SHA256 que o instalador confere vem da mesma release, então protege o download, não a autoria. Para conferir a autoria, baixe o pacote e verifique o atestado. Ele prova que o pacote foi compilado pelo GitHub Actions deste repositório, a partir da tag, e não numa máquina pessoal:

```sh
gh attestation verify triagem_<versao>_linux_amd64.tar.gz -R pcechetto/triagem   # [L]
tar -xzf triagem_<versao>_linux_amd64.tar.gz && sh triagem_<versao>_linux_amd64/install.sh   # [M]
```

**Versão fixa em vez da mais recente.** O comando de uma linha instala a `latest`. Para instalar exatamente uma versão já avaliada:

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/download/v0.15.1/install.sh \
  | TRIAGEM_URL=https://github.com/pcechetto/triagem/releases/download/v0.15.1 sh   # [M]
```

**Remover:** `sh install.sh --uninstall` ou `install.cmd -Uninstall`. A linha do PATH no rc do shell fica, para não quebrar outras ferramentas; apague-a à mão se quiser.

## 5. Opcional: garantia também pelo RBAC (`--impersonate`)

Para clusters em que se queira que o próprio cluster limite a coleta, a CLI pode impersonar a identidade `triagem` (grupo `triagem:read`). Aí o kube-apiserver autoriza cada chamada como essa identidade, não como o analista: mesmo um admin só lê o que o ClusterRole permite. O audit log registra o usuário real e a identidade impersonada. A trava do cliente continua valendo.

O admin aplica, uma vez por cluster:

```sh
base=https://raw.githubusercontent.com/pcechetto/triagem/v0.15.1/deploy
kubectl apply -f $base/rbac-read.yaml        # [C] ClusterRole de leitura + binding ao grupo triagem:read
curl -fsSLO $base/rbac-impersonate.yaml      # [M] quem pode impersonar essa identidade: ajuste o grupo antes
kubectl apply -f rbac-impersonate.yaml       # [C]
```

Use a versão que você tem instalada (`triagem version`). Os pacotes a partir da v0.5.2 também trazem esses arquivos em `deploy/`, para máquinas sem acesso à internet.

Em `rbac-impersonate.yaml`, ajuste só o grupo dos analistas:

- **EKS**: mantenha `triagem:analysts` e inclua esse grupo na access entry do IAM role da equipe (`kubernetesGroups: ["triagem:analysts"]`).
- **Rancher**: `--impersonate` não funciona pelo endereço do Rancher, seja qual for o RBAC do cluster, porque ele só repassa os usuários e grupos que conhece. Use o contexto do acesso direto (Authorized Cluster Endpoint), que só existe em clusters RKE2 e K3s. Nos outros, como o EKS, colete sem `--impersonate`.
  - `kubectl auth whoami --context <contexto direto>` [L] mostra o usuário e os grupos que o cluster vê.
  - Para uma pessoa, troque o subject por `kind: User` e esse nome de usuário (`u-...`).
  - Para um grupo do AD/LDAP, use o grupo como aparece ali, ex.: `activedirectory_group://CN=SRE,OU=Grupos,DC=empresa,DC=local`. Esse formato vem do código do Rancher; não foi conferido com um diretório real.

Validação e uso:

```sh
kubectl auth can-i list pods -A   --as=triagem --as-group=triagem:read   # [L] yes
kubectl auth can-i get secrets -A --as=triagem --as-group=triagem:read   # [L] no
triagem --impersonate doctor --context <cluster>                            # [L]
triagem --impersonate --context <cluster> collect <alvo>                    # [M] grava o pacote local
```

`deploy/rbac-read.yaml` também é a base do [modo webhook](webhook.md) (execução automática a partir do alerta), em que não há uma pessoa por trás e a garantia precisa ser do cluster. `deploy/rbac-metrics.yaml` [C] libera `metrics.k8s.io` (uso real de CPU e memória) e é opcional.
