#!/usr/bin/env python3
"""Gera exemplos/apresentacao.html a partir dos pacotes em exemplos/pt-BR/.

Efeito: ALTERA A MÁQUINA LOCAL (escreve um arquivo). Uso: python3 -I hack/apresentacao.py
A página é autocontida (só a fonte vem do Google Fonts) e abre offline.
"""
import json
import pathlib
import sys

RAIZ = pathlib.Path(__file__).resolve().parent.parent
EX = RAIZ / "exemplos"
PACOTES = EX / "pt-BR"  # a página é em português

CASOS = [
    {
        "id": "oomkill",
        "rotulo": "OOMKill",
        "alerta": "Pod triagem-lab/oomkill-6bfff64ccd-h6rl2: container reiniciando",
        "entrada": "triagem-lab/oomkill-6bfff64ccd-h6rl2",
        "nota": "A trigger trouxe namespace e pod. O pod ainda existe: o pacote traz o último término (OOMKilled, exit 137), limits, eventos, logs e o nó.",
        "dir": "01-oomkill",
    },
    {
        "id": "substituido",
        "rotulo": "Pod já substituído",
        "alerta": "Pod triagem-lab/oomkill-6bfff64ccd-h6rl2: container reiniciando",
        "entrada": "triagem-lab/oomkill-6bfff64ccd-h6rl2",
        "nota": "O mesmo alerta, lido depois que o pod foi recriado. O nome não existe mais; a CLI deriva o Deployment do nome, coleta o pod novo e ainda recupera os eventos do pod antigo pelo nome.",
        "dir": "08-pod-substituido",
    },
    {
        "id": "deployment",
        "rotulo": "Só o deployment",
        "alerta": "Deployment crashloop: réplicas indisponíveis",
        "entrada": "crashloop",
        "nota": "A trigger trouxe só o nome do deployment, sem namespace. A CLI procura em todos os namespaces, coleta o rollout e um subpacote por pod problemático.",
        "dir": "07-deployment-crashloop",
    },
]


def carregar():
    casos = []
    for c in CASOS:
        d = PACOTES / c["dir"]
        if not (d / "summary.md").exists():
            sys.exit(f"exemplo ausente: {d}; rode make exemplos")
        subs = {str(p.parent.relative_to(d)) + "/summary.md": p.read_text() for p in sorted(d.glob("pods/*/summary.md"))}
        casos.append({**c, "resumo": (d / "summary.md").read_text(), "subs": subs})
    return casos


PAGINA = r"""<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Triagem: do alerta ao pacote</title>
<meta name="claude:search" content="Demonstração de uma ferramenta de linha de comando que transforma o nome vindo de um alerta de monitoramento em um pacote de evidências de um pod ou deployment do Kubernetes. Para cada caso mostra o alerta, o comando no terminal, a árvore de arquivos gerada e o resumo renderizado como um arquivo Markdown no estilo GitHub, com tabelas, linha do tempo e status coloridos, na paleta Catppuccin.">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&family=JetBrains+Mono:wght@400;600&display=swap" rel="stylesheet">
<style>
:root{color-scheme:light dark;
--base:light-dark(#eff1f5,#1e1e2e);--mantle:light-dark(#e6e9ef,#181825);--crust:light-dark(#dce0e8,#11111b);
--s0:light-dark(#ccd0da,#313244);--s1:light-dark(#bcc0cc,#45475a);--ov:light-dark(#8c8fa1,#7f849c);
--text:light-dark(#4c4f69,#cdd6f4);--sub:light-dark(#6c6f85,#a6adc8);
--mauve:light-dark(#8839ef,#cba6f7);--blue:light-dark(#1e66f5,#89b4fa);--green:light-dark(#40a02b,#a6e3a1);
--red:light-dark(#d20f39,#f38ba8);--peach:light-dark(#fe640b,#fab387);--yellow:light-dark(#df8e1d,#f9e2af);--teal:light-dark(#179299,#94e2d5)}
:root[data-theme=light]{color-scheme:light}:root[data-theme=dark]{color-scheme:dark}
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--base);color:var(--text);font:16px/1.6 Inter,system-ui,sans-serif;overflow-x:clip}
.in{max-width:1240px;margin:0 auto;padding-inline:max(4vw,16px)}
header{background:var(--mantle);border-bottom:1px solid var(--s0);padding-block:32px 0}
.marca{display:flex;align-items:center;gap:10px;font:600 15px "JetBrains Mono",monospace;color:var(--sub);margin-bottom:14px}
.marca svg{flex:none}
h1{font:700 clamp(32px,5vw,46px)/1.08 Inter,sans-serif;margin:0 0 10px;color:var(--text)}
h1 span{color:var(--mauve)}
header p{max-width:66ch;margin:0 0 24px;color:var(--sub);font-size:17px}
.abas{display:flex;gap:4px;overflow-x:auto}
.abas button{flex:none;font:600 15px Inter,sans-serif;min-height:44px;padding:0 16px;border:0;border-bottom:2px solid transparent;background:none;color:var(--sub);cursor:pointer;display:flex;align-items:center;gap:8px}
.abas button i{font-style:normal;font:600 12px "JetBrains Mono",monospace;background:var(--s0);color:var(--sub);border-radius:999px;padding:1px 8px}
.abas button:hover{color:var(--text)}
.abas button[aria-selected=true]{color:var(--text);border-bottom-color:var(--peach)}
button:focus-visible,a:focus-visible{outline:2px solid var(--blue);outline-offset:2px;border-radius:6px}
.fluxo{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.25fr) minmax(0,.9fr);gap:16px;padding-block:28px 8px}
@media(max-width:900px){.fluxo{grid-template-columns:minmax(0,1fr)}}
.bloco{background:var(--mantle);border:1px solid var(--s0);border-radius:10px;overflow:hidden;display:flex;flex-direction:column}
.bloco h2{margin:0;padding:10px 14px;font:600 13px Inter,sans-serif;color:var(--sub);background:var(--crust);border-bottom:1px solid var(--s0);display:flex;justify-content:space-between;align-items:center;gap:8px}
.alerta{padding:14px;border-left:4px solid var(--red);margin:14px;background:var(--base);border-radius:6px}
.alerta b{display:inline-block;font:700 12px Inter,sans-serif;color:var(--crust);background:var(--red);border-radius:4px;padding:1px 7px;margin-bottom:6px}
.alerta div{font-weight:600}
.alerta small{display:block;color:var(--sub);font-size:13px;margin-top:4px}
.term{margin:0;padding:16px;font:14px/1.6 "JetBrains Mono",monospace;background:var(--crust);color:var(--text);flex:1;white-space:pre-wrap;overflow-wrap:anywhere}
.term .p{color:var(--green)}.term .c{color:var(--mauve)}.term .a{color:var(--peach)}.term .o{color:var(--sub)}
.copiar{font:600 12px Inter,sans-serif;min-height:28px;padding:0 10px;border:1px solid var(--s1);border-radius:6px;background:var(--base);color:var(--text);cursor:pointer}
.arvore{margin:0;padding:14px 16px;font:14px/1.75 "JetBrains Mono",monospace;list-style:none}
.arvore li{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.arvore .d{color:var(--blue)}.arvore .f{color:var(--text)}.arvore .m{color:var(--sub)}
.nota{color:var(--sub);max-width:90ch;margin:8px 0 0;font-size:15.5px}
.nota::before{content:"";display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--peach);margin-right:8px;vertical-align:1px}
.arquivo{border:1px solid var(--s0);border-radius:10px;margin-block:24px 40px;background:var(--base);overflow:hidden}
.arquivo>h2{margin:0;padding:10px 16px;background:var(--mantle);border-bottom:1px solid var(--s0);font:600 14px "JetBrains Mono",monospace;color:var(--sub);display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.arquivo>h2 .caminho{color:var(--text)}
.voltar{font:600 13px Inter,sans-serif;min-height:32px;padding:0 12px;border:1px solid var(--s1);border-radius:6px;background:var(--base);color:var(--blue);cursor:pointer}
.doc{padding:clamp(16px,3vw,32px);max-width:1080px}
.doc h1{font-size:clamp(26px,3.5vw,34px);padding-bottom:10px;border-bottom:1px solid var(--s0)}
.doc h2{font:700 23px/1.25 Inter,sans-serif;margin:36px 0 12px;padding-bottom:8px;border-bottom:1px solid var(--s0);color:var(--mauve)}
.doc h3{font-size:17px;margin:24px 0 8px;color:var(--text)}
.doc blockquote{margin:0 0 18px;padding:8px 16px;color:var(--sub);border-left:4px solid var(--s1)}
.doc ul{padding-left:22px}.doc li{margin:2px 0}
.doc code,.doc pre{font:13.5px/1.55 "JetBrains Mono",monospace}
.doc code{background:var(--s0);padding:2px 6px;border-radius:5px}
.doc pre{background:var(--crust);padding:14px 16px;border-radius:8px;border:1px solid var(--s0);white-space:pre}
.scroll,pre{overflow-x:auto}
table{border-collapse:collapse;font-size:14px;width:100%;margin:4px 0}
th,td{text-align:left;padding:7px 12px;border:1px solid var(--s0);vertical-align:top}
th{font-weight:600;background:var(--mantle);white-space:nowrap}
tbody tr:nth-child(even){background:color-mix(in srgb,var(--mantle) 60%,transparent)}
.doc a{color:var(--blue);font-weight:600;text-decoration:none}.doc a:hover{text-decoration:underline}
.t{font:600 12.5px "JetBrains Mono",monospace;border-radius:999px;padding:1px 8px;white-space:nowrap}
.t.r{color:var(--red);background:color-mix(in srgb,var(--red) 14%,transparent)}
.t.y{color:var(--yellow);background:color-mix(in srgb,var(--yellow) 16%,transparent)}
.t.g{color:var(--green);background:color-mix(in srgb,var(--green) 14%,transparent)}
footer{border-top:1px solid var(--s0);background:var(--mantle);color:var(--sub);font-size:14px;padding-block:22px}
@media(prefers-reduced-motion:no-preference){.abas button{transition:color .15s,border-color .15s}}
</style>
</head>
<body>
<header><div class="in">
<div class="marca"><svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true"><rect x="2" y="3" width="20" height="18" rx="4" fill="var(--mauve)"/><path d="M7 9l3 3-3 3M12 15h5" stroke="var(--crust)" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round"/></svg>triagem</div>
<h1>Do alerta ao <span>pacote de evidências</span></h1>
<p>Cole o nome que veio na trigger (pod ou deployment, com ou sem namespace). A triagem lê o cluster sem alterar nada e gera um resumo só com fatos observados, pronto para o card do incidente.</p>
<nav class="abas" role="tablist" id="abas" aria-label="Casos"></nav>
</div></header>

<main class="in">
<section class="fluxo" aria-label="Fluxo do caso">
<div class="bloco"><h2>Alerta recebido</h2><div class="alerta"><b>PROBLEMA</b><div id="alerta"></div><small>texto de exemplo</small></div></div>
<div class="bloco"><h2>Terminal <button class="copiar" id="copiar" type="button">Copiar</button></h2><pre class="term" id="term"></pre></div>
<div class="bloco"><h2>Pacote gerado</h2><ul class="arvore" id="arvore"></ul></div>
</section>
<p class="nota" id="nota"></p>
<article class="arquivo"><h2 id="cab"></h2><div class="doc" id="doc"></div></article>
</main>

<footer><div class="in">Dados sintéticos gerados num cluster kind de laboratório. Coleta feita como uma ServiceAccount com get, list e watch apenas, sem acesso a secrets ou configmaps.</div></footer>

<script id="dados" type="application/json">__DADOS__</script>
<script>
{
const casos = JSON.parse(document.getElementById('dados').textContent);
const esc = s => s.replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const VERMELHO = /\b(OOMKilled|CrashLoopBackOff|ImagePullBackOff|ErrImagePull|FailedScheduling|Unhealthy|BackOff|Killing|Error|Warning|MinimumReplicasUnavailable|ContainersNotReady|ProgressDeadlineExceeded)\b/g;

function status(s) {
  return s.replace(VERMELHO, '<span class="t r">$1</span>')
    .replace(/^(False)$/, '<span class="t r">$1</span>')
    .replace(/^(True)$/, '<span class="t g">$1</span>');
}

function inline(t, subs, cel) {
  let s = esc(t);
  if (cel) s = status(s);
  s = s.replace(/`([^`]+)`/g, '<code>$1</code>');
  s = s.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (m, txt, href) =>
    subs && subs[href] ? '<a href="#" data-sub="' + href + '">' + txt + '</a>' : txt);
  return s;
}

function celulas(linha) {
  return linha.trim().replace(/^\||\|$/g, '').split(/(?<!\\)\|/).map(c => c.trim().replace(/\\\|/g, '|'));
}

function render(md, subs) {
  const L = md.split('\n'), out = [];
  let i = 0;
  while (i < L.length) {
    const l = L[i];
    if (/^`{3,}/.test(l)) {
      const cerca = l.match(/^`+/)[0], buf = [];
      i++;
      while (i < L.length && L[i] !== cerca) buf.push(L[i++]);
      i++;
      out.push('<pre>' + esc(buf.join('\n')) + '</pre>');
    } else if (/^#{1,3} /.test(l)) {
      const n = l.match(/^#+/)[0].length;
      out.push('<h' + n + '>' + inline(l.slice(n + 1), subs) + '</h' + n + '>');
      i++;
    } else if (l.startsWith('> ')) {
      out.push('<blockquote>' + inline(l.slice(2), subs) + '</blockquote>');
      i++;
    } else if (l.startsWith('|')) {
      const rows = [];
      while (i < L.length && L[i].startsWith('|')) rows.push(L[i++]);
      const cab = celulas(rows[0]);
      const corpo = rows.slice(2).map(r => '<tr>' + celulas(r).map(c => '<td>' + inline(c, subs, true) + '</td>').join('') + '</tr>').join('');
      out.push('<div class="scroll"><table><thead><tr>' + cab.map(c => '<th>' + inline(c, subs) + '</th>').join('') + '</tr></thead><tbody>' + corpo + '</tbody></table></div>');
    } else if (/^ *- /.test(l)) {
      let html = '<ul>', nivel = 0;
      while (i < L.length && /^ *- /.test(L[i])) {
        const n = L[i].match(/^ */)[0].length >= 2 ? 1 : 0;
        if (n > nivel) html += '<ul>';
        if (n < nivel) html += '</ul>';
        nivel = n;
        html += '<li>' + inline(L[i].replace(/^ *- /, ''), subs) + '</li>';
        i++;
      }
      out.push(html + (nivel ? '</ul>' : '') + '</ul>');
    } else if (l.trim() === '') {
      i++;
    } else {
      out.push('<p>' + inline(l, subs) + '</p>');
      i++;
    }
  }
  return out.join('\n');
}

function arvore(caso) {
  const subs = Object.keys(caso.subs || {});
  const linhas = [['d', caso.dir + '/'], ['f', '├── summary.md'], ['f', '├── evidence.json']];
  if (subs.length) {
    linhas.push(['d', '├── raw/'], ['m', '│   └── deployment.yaml'], ['d', '└── pods/']);
    subs.forEach((k, n) => linhas.push(['f', '    ' + (n === subs.length - 1 ? '└── ' : '├── ') + k.split('/')[1] + '/']));
  } else {
    linhas.push(['d', '└── raw/'], ['m', '    ├── pod.yaml'], ['m', '    └── logs/<container>{,.previous}.log']);
  }
  return linhas.map(([c, t]) => '<li class="' + c + '">' + esc(t) + '</li>').join('');
}

const doc = document.getElementById('doc'), cab = document.getElementById('cab');
let atual = casos[0];

function comando(caso) { return 'triagem --context lab collect ' + caso.entrada; }

function mostrar(caso, sub) {
  atual = caso;
  for (const b of document.querySelectorAll('#abas button')) b.setAttribute('aria-selected', b.dataset.id === caso.id);
  document.getElementById('alerta').textContent = caso.alerta;
  document.getElementById('term').innerHTML =
    '<span class="p">$</span> <span class="c">triagem</span> --context lab <span class="c">collect</span> <span class="a">' + esc(caso.entrada) + '</span>\n' +
    '<span class="o">pacote gerado: triagem-out/' + esc(caso.dir) + '</span>';
  document.getElementById('arvore').innerHTML = arvore(caso);
  document.getElementById('nota').textContent = caso.nota;
  if (sub) {
    cab.innerHTML = '<button class="voltar" id="voltar" type="button">← Voltar</button><span class="caminho">' + esc(caso.dir + '/' + sub) + '</span>';
    doc.innerHTML = render(caso.subs[sub], null);
    document.getElementById('voltar').addEventListener('click', () => mostrar(caso));
  } else {
    cab.innerHTML = '<span class="caminho">' + esc(caso.dir + '/summary.md') + '</span>';
    doc.innerHTML = render(caso.resumo, caso.subs);
  }
}

document.getElementById('abas').innerHTML = casos.map((c, n) =>
  '<button type="button" role="tab" data-id="' + c.id + '"><i>' + (n + 1) + '</i>' + esc(c.rotulo) + '</button>').join('');
document.getElementById('abas').addEventListener('click', e => {
  const b = e.target.closest('button');
  if (!b) return;
  const c = casos.find(x => x.id === b.dataset.id);
  history.replaceState(null, '', '#' + c.id);
  mostrar(c);
});
doc.addEventListener('click', e => {
  const a = e.target.closest('a[data-sub]');
  if (!a) return;
  e.preventDefault();
  mostrar(atual, a.dataset.sub);
  cab.scrollIntoView();
});
document.getElementById('copiar').addEventListener('click', async e => {
  try { await navigator.clipboard.writeText(comando(atual)); e.target.textContent = 'Copiado'; }
  catch { e.target.textContent = 'Indisponível'; }
  setTimeout(() => { e.target.textContent = 'Copiar'; }, 1500);
});
const inicial = casos.find(c => '#' + c.id === location.hash) || casos[0];
mostrar(inicial);
}
</script>
</body>
</html>
"""


def main():
    dados = json.dumps(carregar(), ensure_ascii=False).replace("</", "<\\/")
    destino = EX / "apresentacao.html"
    destino.write_text(PAGINA.replace("__DADOS__", dados))
    print(f"página gerada: {destino}")


if __name__ == "__main__":
    main()
