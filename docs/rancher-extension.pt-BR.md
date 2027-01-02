# Extensão do Rancher

[In English](rancher-extension.md)

Coleta as evidências de um pod, um Deployment ou um nó de dentro do Rancher, sem terminal, sem kubeconfig e sem instalar nada no computador. Ela diz o que pode estar errado, com a evidência, e baixa o mesmo pacote da CLI.

**Precisa do Rancher 2.10 ou mais novo.** A versão aparece no canto inferior esquerdo da tela do Rancher. O Rancher 2.6 não tem extensões, e as da 2.7 à 2.9 têm outro formato. Nessas versões, use a CLI [pelo Rancher](install.pt-BR.md#rancher).

- [Como usar](#como-usar), para a operação
- [Como instalar](#como-instalar), para o admin do Rancher

## Como usar

### Pelo pod, Deployment ou nó

Na lista, abra o menu ⋮ da linha e escolha **Coletar evidências**. A tela do pod, do Deployment ou do nó tem o mesmo menu, no canto superior direito.

![Menu de um pod no Rancher, com "Coletar evidências" no fim](images/rancher-menu.pt-BR.png)

### Pelo nome que veio no alerta

Abra o cluster, escolha **triagem** no menu da esquerda, cole o nome como veio no alerta e clique em **Coletar evidências**. Com o namespace (`namespace/nome`), a busca é mais rápida.

### O resultado

![Resultado de uma coleta: o que foi observado e, abaixo, o que pode estar errado, com o que fazer](images/rancher-result.pt-BR.png)

1. **O que foi observado** vem primeiro em toda coleta, com ou sem problema: o estado, os restarts, o último término, as condições, os eventos Warning e o número de linhas de erro em cada log. O que não foi possível ler aparece assim, nunca como zero ou nenhum.
2. **O que pode estar errado** aparece abaixo, só quando uma regra fixa se aplica. Não é causa confirmada: confira a evidência antes de agir.
3. **O que não foi possível ler** é tão importante quanto o resto: o que aparece ali não foi conferido.
4. **Baixar pacote (.zip)** tem tudo, para anexar ao card. **Copiar resumo** copia o texto, para colar nele.

O pacote tem trechos dos logs da aplicação. Envie só para quem pode vê-los.

Nada é alterado no cluster: a tela só lê, com o seu próprio acesso no Rancher.

### Mensagens

| Mensagem | O que fazer |
|---|---|
| Sua sessão no Rancher terminou | Entre de novo no Rancher e repita |
| Seu usuário não tem acesso a este cluster, ou não pode ler este alvo | Peça o acesso ao admin do Rancher |
| Seu usuário não pode procurar em todos os namespaces | Escreva também o namespace: `namespace/nome` |
| Mais de um namespace tem esse nome | Escolha um dos que aparecem na mensagem e escreva `namespace/nome` |
| O Kubernetes cortou o nome deste pod, e ele pode ser de mais de um Deployment | Escreva o nome de um dos Deployments da mensagem |
| Não encontrado | Confira o nome e o cluster. Um pod que foi substituído tem outro nome: use o Deployment. Um nó também pode ter sido trocado: veja a lista de nós |
| Nenhum pod ou Deployment tem este nome, e seu usuário não pode ler os nós | Confira o nome. Para um StatefulSet, DaemonSet, Job ou CronJob, escreva o nome de um dos pods dele. Para um nó, peça o acesso aos nós ao admin do Rancher |
| O cluster não respondeu pelo Rancher | Confira a VPN e se o cluster está Active no Rancher |

A primeira coleta de cada aba do navegador baixa o coletor, de 11 MB, e pode levar alguns segundos. As seguintes não.

## Como instalar

Uma instalação no Rancher vale para todos os clusters dele. Nada é instalado neles.

### Antes de aceitar

- **Toda extensão do Rancher roda com a sessão de quem está com o Rancher aberto,** então o código de uma extensão poderia fazer tudo o que essa pessoa pode. O Rancher não limita isso. Só instale extensões com origem que você consegue conferir.
- **Esta só lê.** O coletor só faz pedidos GET e se recusa a ler Secrets e ConfigMaps ou a abrir shell, proxy ou port-forward num pod. Os valores de variáveis de ambiente são ocultados. Ela não chama nenhum endereço fora do Rancher, não tem telemetria e não grava nada no navegador.
- **Dá para conferir a origem.** O código é aberto, e a imagem tem um atestado que diz qual commit e qual workflow a geraram:

  ```sh
  gh attestation verify oci://ghcr.io/pcechetto/triagem-rancher:0.18.1 -R pcechetto/triagem   # [L] só leitura
  ```

- **Ela não dá acesso a ninguém.** Cada pessoa lê o que os papéis dela já permitem. Para um pacote completo, bastam `View All Projects` e `View Nodes` no cluster. Quem é membro de um projeto só recebe o pacote sem os dados do nó, e a tela diz isso.

### O que é preciso

- Rancher 2.10 ou mais novo.
- Um admin do Rancher.
- O cluster `local`, onde o Rancher roda, precisa conseguir baixar a imagem de `ghcr.io`. Sem acesso à internet, copie a imagem para o registry da empresa e use esse endereço:

  ```sh
  docker buildx imagetools create --tag registry.example.com/tools/triagem-rancher:0.18.1 ghcr.io/pcechetto/triagem-rancher:0.18.1   # grava no seu registry
  ```

  Mantenha `triagem-rancher` como última parte do nome: o Rancher monta o endereço do catálogo com ela.

### Instalar

As telas de administração do Rancher são em inglês.

1. **Extensions**, no menu da esquerda > ⋮ no canto superior direito > **Manage Extension Catalogs** > **Import Extension Catalog**.
2. Em **Catalog Image Reference**, `ghcr.io/pcechetto/triagem-rancher:0.18.1`, sem `v` antes da versão > **Load**.

   ![Janela de importação do catálogo, com o endereço da imagem](images/rancher-import.png)

3. De volta a **Extensions** > **Available**, abra o menu ⋮ de **triagem** > **Install**. Em versões mais antigas, como a 2.10, os botões ficam no próprio cartão. O Rancher a marca como "Third-Party" porque ela não é da SUSE.
4. No fim, clique em **Reload** ou recarregue a página do navegador. As outras pessoas veem a extensão quando recarregarem a delas.

Se **triagem** não estiver na lista, o Rancher leu o catálogo antes de ele ficar pronto, e só tenta de novo depois de alguns minutos. No cluster `local`, **Apps** > **Repositories** > ⋮ de `triagem-rancher-charts` > **Refresh**.

O que ela cria, tudo no cluster `local`: um Deployment e um Service (`triagem-rancher`, `triagem-rancher-svc`) e um UIPlugin (`triagem`) no namespace `cattle-ui-plugin-system`, e um repositório (`triagem-rancher-charts`). Mantenha o catálogo instalado: o Rancher pode baixar a extensão dele de novo.

### Atualizar

1. No cluster `local`, namespace `cattle-ui-plugin-system`: Deployment `triagem-rancher` > **Edit Config** > troque a versão em **Container Image** > **Save**.
2. **Apps** > **Repositories** > ⋮ de `triagem-rancher-charts` > **Refresh**.
3. **Extensions** > **Installed** > ⋮ de **triagem** > **Upgrade** (**Update** nas versões mais antigas), e recarregue a página.

### Remover

1. **Extensions** > **Installed** > ⋮ de **triagem** > **Uninstall**.
2. ⋮ no canto superior direito > **Manage Extension Catalogs** > ⋮ de `triagem-rancher` > **Uninstall**.

Nesta ordem, não sobra nada.

### Problemas

| O que acontece | Por quê, e o que fazer |
|---|---|
| "Unable to determine image name" | A versão está com `v`. Use `0.18.1` |
| O catálogo não fica Active | O cluster `local` não consegue baixar a imagem. Veja os eventos do pod em `cattle-ui-plugin-system` |
| triagem não aparece em **Available** | **Refresh** no repositório, como acima |
| Está instalada, mas não aparece no menu dos clusters | Recarregue a página do navegador |
| "Não foi possível baixar o coletor", e o **Detalhe** tem `Content Security Policy` | A configuração `ui-csp-policy` do Rancher, que existe desde a 2.16, foi alterada para restringir `script-src`. O coletor é WebAssembly: acrescente `'wasm-unsafe-eval'` ao `script-src`. A política padrão não o bloqueia |

Conferido em laboratório com o Rancher v2.16.0, em Docker e instalado por Helm, e v2.10.3, em Docker, com usuários locais. Não conferido: usuários de um diretório externo (AD, LDAP, SSO). A extensão não participa do login, então não deve haver diferença.
