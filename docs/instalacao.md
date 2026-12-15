# Instalação

Legenda: [L] somente leitura, [M] altera a máquina local, [C] altera o cluster.

A triagem é um binário único, sem dependências, e não exige nenhuma mudança nos clusters. Ela usa o kubeconfig que você já tem (Rancher ou EKS), com as suas permissões, e o audit log do cluster registra você como quem coletou.

O "somente leitura" é garantido por uma trava no próprio cliente: todo pedido ao kube-apiserver passa por ela antes de sair da máquina. Só GET é permitido, e secrets, configmaps, exec, attach, portforward e proxy ficam bloqueados mesmo que a sua credencial permita. A única exceção é o POST de SelfSubjectAccessReview que o `doctor` usa, a mesma API do `kubectl auth can-i`, que não grava nada.

## 1. Instalar o binário

Baixe o arquivo da sua plataforma e o `SHA256SUMS` do local de distribuição definido pela equipe.

### Windows (PowerShell)

```powershell
Get-FileHash .\triagem_<versao>_windows_amd64.zip -Algorithm SHA256              # [L] compare com SHA256SUMS
$dest = "$env:LOCALAPPDATA\Programs\triagem"
Expand-Archive .\triagem_<versao>_windows_amd64.zip -DestinationPath $dest -Force   # [M]
[Environment]::SetEnvironmentVariable("Path", "$([Environment]::GetEnvironmentVariable('Path','User'));$dest", "User")   # [M] PATH do usuário, sem admin
```

Abra um novo terminal. O binário não é assinado: o SmartScreen pode avisar na primeira execução.

### macOS

```sh
shasum -a 256 -c SHA256SUMS --ignore-missing                     # [L]
mkdir -p ~/bin && tar -xzf triagem_<versao>_darwin_arm64.tar.gz -C ~/bin triagem   # [M]
xattr -d com.apple.quarantine ~/bin/triagem                      # [M] binário não assinado; o Gatekeeper bloquearia
```

Use `darwin_amd64` em Mac Intel. Garanta `~/bin` no PATH.

### Linux e WSL

```sh
sha256sum -c SHA256SUMS --ignore-missing                         # [L]
mkdir -p ~/.local/bin && tar -xzf triagem_<versao>_linux_amd64.tar.gz -C ~/.local/bin triagem   # [M]
```

No WSL, use o kubeconfig e a AWS CLI de dentro do WSL, não os do Windows.

### Opcional: como plugin do kubectl

Copiar o binário com o nome `kubectl-triagem` (no Windows, `kubectl-triagem.exe`) em qualquer pasta do PATH permite usar `kubectl triagem collect ...`. Nada mais muda.

## 2. Antes do primeiro incidente

```sh
triagem doctor --context <cluster>    # [L] confere API, credencial e as permissões que a coleta usa
```

O `doctor` mostra o que falta e o efeito disso no pacote. Exemplo: sem `pods/log`, o pacote sai sem logs. Só falta de `list pods` impede a coleta. Permissões a mais (secrets, delete) aparecem como bloqueadas pela trava.

Problemas comuns:

| Sintoma | Causa provável |
|---|---|
| `executable aws not found` | kubeconfig do EKS usa a AWS CLI, que não está no PATH |
| Token expirado ou `Unauthorized` | EKS: `aws sso login`. Rancher: baixe de novo o kubeconfig |
| `no such host`, `i/o timeout` | VPN desligada ou proxy. O client-go respeita `HTTPS_PROXY` e `NO_PROXY`; o endereço da API do cluster costuma precisar estar em `NO_PROXY` |
| `x509: certificate signed by unknown authority` | Proxy corporativo inspecionando TLS ou kubeconfig de outro cluster |

## 3. Opcional: garantia também pelo RBAC (`--impersonate`)

Para clusters em que se queira que o próprio cluster limite a coleta, a CLI pode impersonar a identidade `triagem` (grupo `triagem:leitura`). Aí o kube-apiserver autoriza cada chamada como essa identidade, não como o analista: mesmo um admin só lê o que o ClusterRole permite. O audit log registra o usuário real e a identidade impersonada. A trava do cliente continua valendo.

O admin aplica, uma vez por cluster:

```sh
kubectl apply -f deploy/rbac-leitura.yaml      # [C] ClusterRole de leitura + binding ao grupo triagem:leitura
kubectl apply -f deploy/rbac-impersonar.yaml   # [C] quem pode impersonar essa identidade
```

Em `rbac-impersonar.yaml`, ajuste só o grupo dos analistas:

- **EKS**: mantenha `triagem:analistas` e inclua esse grupo na access entry do IAM role da equipe (`kubernetesGroups: ["triagem:analistas"]`).
- **Rancher**: troque pelo principal do grupo do AD/LDAP, no formato que o Rancher repassa ao cluster (ex.: `activedirectory_group://CN=SRE,OU=Grupos,DC=empresa,DC=local`). A validar em homologação: o proxy do Rancher precisa repassar os cabeçalhos de impersonation; se não repassar, use o Authorized Cluster Endpoint.

Validação e uso:

```sh
kubectl auth can-i list pods -A   --as=triagem --as-group=triagem:leitura   # [L] yes
kubectl auth can-i get secrets -A --as=triagem --as-group=triagem:leitura   # [L] no
triagem --impersonate doctor --context <cluster>                            # [L]
triagem --impersonate --context <cluster> collect <alvo>                    # [M] grava o pacote local
```

`deploy/rbac-leitura.yaml` também é a base da fase 3 (execução automática a partir do alerta), em que não há uma pessoa por trás e a garantia precisa ser do cluster. `deploy/rbac-metricas.yaml` [C] libera `metrics.k8s.io` (uso real de CPU e memória) e é opcional.

## 4. Mantenedor: gerar uma versão

```sh
git tag v0.x.y
make release      # [M] dist/: 5 pacotes (Windows, macOS arm64 e amd64, Linux amd64 e arm64) + SHA256SUMS
```

Os binários são estáticos (`CGO_ENABLED=0`), então funcionam em qualquer distribuição Linux. Qualquer CI só precisa rodar `make release` e publicar `dist/`.

Dependem de decisão da empresa: onde o repositório e os binários ficam, e a assinatura de código (Authenticode no Windows, notarização da Apple), que elimina os avisos do SmartScreen e do Gatekeeper.
