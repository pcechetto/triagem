// The texts of the page. Rancher only comes in English and Chinese, so the language is the
// one of the browser, like the texts of the package.

const en = {
  action:       'Collect evidence',
  menu:         'triagem',
  intro:        'Finds out what may be wrong with a pod, a Deployment or a node. It only reads the cluster, with your own access in Rancher: nothing is changed.',
  field:        'Name of the pod, Deployment or node',
  help:         'Paste the name as it came in the alert. If you know the namespace, write namespace/name.',
  collect:      'Collect evidence',
  downloading:  'Downloading the collector…',
  reading:      'Reading the cluster…',
  collected:    'Collected at',
  hypotheses:   'What may be wrong',
  hypothesesIs: 'These come from fixed rules and are not a confirmed cause. Check the evidence before you act.',
  none:         'No known problem was recognized in this target. Download the package and send it to whoever will analyze it.',
  evidence:     'Evidence',
  steps:        'What to do',
  terminal:     'For those who use a terminal',
  gaps:         'What could not be read',
  summary:      'Full summary',
  download:     'Download package (.zip)',
  copy:         'Copy summary',
  copied:       'Copied',
  copyFailed:   'The browser did not allow the copy. Open the full summary below and copy it from there.',
  care:         'The package has parts of the logs of the application. Send it only to people who may see them.',
  other:        'has the same name and was not collected.',
  failed:       'The collection did not work',
  failedOther:  'Something unexpected happened. Try again; if it repeats, send the detail below to whoever supports triagem.',
  detail:       'Detail',
  login:        'Log in to Rancher',
  loadFailed:   'The collector could not be downloaded from Rancher. Reload the page and try again.',
};

const ptBR: typeof en = {
  action:       'Coletar evidências',
  menu:         'triagem',
  intro:        'Descobre o que pode estar errado com um pod, um Deployment ou um nó. Só lê o cluster, com o seu próprio acesso no Rancher: nada é alterado.',
  field:        'Nome do pod, Deployment ou nó',
  help:         'Cole o nome como veio no alerta. Se souber o namespace, escreva namespace/nome.',
  collect:      'Coletar evidências',
  downloading:  'Baixando o coletor…',
  reading:      'Lendo o cluster…',
  collected:    'Coletado em',
  hypotheses:   'O que pode estar errado',
  hypothesesIs: 'Isto vem de regras fixas e não é causa confirmada. Confira a evidência antes de agir.',
  none:         'Nenhum problema conhecido foi reconhecido neste alvo. Baixe o pacote e envie a quem vai analisar.',
  evidence:     'Evidência',
  steps:        'O que fazer',
  terminal:     'Para quem usa terminal',
  gaps:         'O que não foi possível ler',
  summary:      'Resumo completo',
  download:     'Baixar pacote (.zip)',
  copy:         'Copiar resumo',
  copied:       'Copiado',
  copyFailed:   'O navegador não permitiu a cópia. Abra o resumo completo abaixo e copie de lá.',
  care:         'O pacote tem trechos dos logs da aplicação. Envie só para quem pode vê-los.',
  other:        'tem o mesmo nome e não foi coletado.',
  failed:       'A coleta não funcionou',
  failedOther:  'Aconteceu algo inesperado. Tente de novo; se repetir, envie o detalhe abaixo a quem dá suporte ao triagem.',
  detail:       'Detalhe',
  login:        'Entrar no Rancher',
  loadFailed:   'Não foi possível baixar o coletor do Rancher. Recarregue a página e tente de novo.',
};

export type Texts = typeof en;

export function language(browser: string): 'en' | 'pt-BR' {
  return /^pt\b/i.test(browser) ? 'pt-BR' : 'en';
}

export function texts(browser: string): Texts {
  return language(browser) === 'pt-BR' ? ptBR : en;
}
