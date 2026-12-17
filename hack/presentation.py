#!/usr/bin/env python3
"""Generates the presentation page from the example packages, one per language:
examples/presentation.html (English, from examples/en/) and
examples/presentation.pt-BR.html (Portuguese, from examples/pt-BR/).

Effect: CHANGES THE LOCAL MACHINE (writes two files). Usage: python3 -I hack/presentation.py
The pages are self-contained (only the font comes from Google Fonts) and open offline.
"""
import html
import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
EXAMPLES = ROOT / "examples"

# lang: (packages folder, output file, html lang)
LANGS = {
    "en": ("en", "presentation.html", "en"),
    "pt-BR": ("pt-BR", "presentation.pt-BR.html", "pt-BR"),
}

UI = {
    "en": {
        "title": "triagem: from alert to evidence package",
        "search": "Demo of a command-line tool that turns the name from a monitoring alert into an evidence package for a Kubernetes pod or deployment. For each case it shows the alert, the terminal command, the generated file tree and the summary rendered as GitHub-style Markdown, with hypotheses, tables, a timeline and colored statuses, in the Catppuccin palette.",
        "h1a": "From the alert to the",
        "h1b": "evidence package",
        "intro": "Paste the name from the alert (pod or deployment, with or without namespace). triagem reads the cluster without changing anything and writes a summary of observed facts, with rule-based hypotheses that cite them, ready for the incident ticket.",
        "ariaCases": "Cases",
        "ariaFlow": "Case flow",
        "alertTitle": "Alert received",
        "problem": "PROBLEM",
        "sample": "sample text",
        "copy": "Copy",
        "copied": "Copied",
        "unavailable": "Unavailable",
        "packageTitle": "Package written",
        "written": "package written",
        "back": "← Back",
        "footer": "Synthetic data from a kind lab cluster. Collected by a ServiceAccount that can only impersonate the read identity: get, list and watch, with no access to secrets or configmaps.",
        "other": ("presentation.pt-BR.html", "pt-BR", "Português"),
    },
    "pt-BR": {
        "title": "triagem: do alerta ao pacote",
        "search": "Demonstração de uma ferramenta de linha de comando que transforma o nome vindo de um alerta de monitoramento em um pacote de evidências de um pod ou deployment do Kubernetes. Para cada caso mostra o alerta, o comando no terminal, a árvore de arquivos gerada e o resumo renderizado como um arquivo Markdown no estilo GitHub, com hipóteses, tabelas, linha do tempo e status coloridos, na paleta Catppuccin.",
        "h1a": "Do alerta ao",
        "h1b": "pacote de evidências",
        "intro": "Cole o nome que veio no alerta (pod ou deployment, com ou sem namespace). A triagem lê o cluster sem alterar nada e gera um resumo com fatos observados e hipóteses de regras que citam esses fatos, pronto para o card do incidente.",
        "ariaCases": "Casos",
        "ariaFlow": "Fluxo do caso",
        "alertTitle": "Alerta recebido",
        "problem": "PROBLEMA",
        "sample": "texto de exemplo",
        "copy": "Copiar",
        "copied": "Copiado",
        "unavailable": "Indisponível",
        "packageTitle": "Pacote gerado",
        "written": "pacote gerado",
        "back": "← Voltar",
        "footer": "Dados sintéticos gerados num cluster kind de laboratório. Coleta feita por uma ServiceAccount que só pode impersonar a identidade de leitura: get, list e watch, sem acesso a secrets ou configmaps.",
        "other": ("presentation.html", "en", "English"),
    },
}

# The input comes from each package (resolution.input), so the alert always matches it.
CASES = [
    {
        "id": "oomkill",
        "dir": "01-oomkill",
        "en": {
            "label": "OOMKill",
            "alert": "Pod {input}: container restarting",
            "note": "The alert brought namespace and pod. The pod still exists: the package has the last termination (OOMKilled, exit 137), limits, events, logs and the node.",
        },
        "pt-BR": {
            "label": "OOMKill",
            "alert": "Pod {input}: container reiniciando",
            "note": "O alerta trouxe namespace e pod. O pod ainda existe: o pacote traz o último término (OOMKilled, exit 137), limits, eventos, logs e o nó.",
        },
    },
    {
        "id": "replaced",
        "dir": "08-pod-replaced",
        "en": {
            "label": "Pod already replaced",
            "alert": "Pod {input}: container restarting",
            "note": "The same alert, read after the pod was recreated. The name no longer exists; the CLI derives the Deployment from the name, collects the new pod and still recovers the old pod's events by name.",
        },
        "pt-BR": {
            "label": "Pod já substituído",
            "alert": "Pod {input}: container reiniciando",
            "note": "O mesmo alerta, lido depois que o pod foi recriado. O nome não existe mais; a CLI deriva o Deployment do nome, coleta o pod novo e ainda recupera os eventos do pod antigo pelo nome.",
        },
    },
    {
        "id": "deployment",
        "dir": "07-deployment-crashloop",
        "en": {
            "label": "Deployment only",
            "alert": "Deployment {input}: replicas unavailable",
            "note": "The alert brought only the deployment name, without namespace. The CLI searches every namespace, collects the rollout and one subpackage per problematic pod.",
        },
        "pt-BR": {
            "label": "Só o deployment",
            "alert": "Deployment {input}: réplicas indisponíveis",
            "note": "O alerta trouxe só o nome do deployment, sem namespace. A CLI procura em todos os namespaces, coleta o rollout e um subpacote por pod problemático.",
        },
    },
]


def load(lang):
    packages = EXAMPLES / LANGS[lang][0]
    cases = []
    for c in CASES:
        d = packages / c["dir"]
        if not (d / "summary.md").exists():
            sys.exit(f"missing example: {d}; run make examples")
        inp = json.loads((d / "evidence.json").read_text())["resolution"]["input"]
        text = c[lang]
        subs = {str(p.parent.relative_to(d)) + "/summary.md": p.read_text() for p in sorted(d.glob("pods/*/summary.md"))}
        cases.append({
            "id": c["id"], "dir": c["dir"], "input": inp, "label": text["label"],
            "alert": text["alert"].format(input=inp), "note": text["note"],
            "summary": (d / "summary.md").read_text(), "subs": subs,
        })
    return cases


PAGE = r"""<!DOCTYPE html>
<html lang="__LANG__">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>__TITLE__</title>
<meta name="claude:search" content="__SEARCH__">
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
.brand{display:flex;align-items:center;gap:10px;font:600 15px "JetBrains Mono",monospace;color:var(--sub);margin-bottom:14px}
.brand svg{flex:none}
.lang{margin-left:auto;font:600 14px Inter,sans-serif;color:var(--blue);text-decoration:none;padding:6px 10px;border:1px solid var(--s1);border-radius:6px}
.lang:hover{background:var(--base)}
h1{font:700 clamp(32px,5vw,46px)/1.08 Inter,sans-serif;margin:0 0 10px;color:var(--text)}
h1 span{color:var(--mauve)}
header p{max-width:66ch;margin:0 0 24px;color:var(--sub);font-size:17px}
.tabs{display:flex;gap:4px;overflow-x:auto}
.tabs button{flex:none;font:600 15px Inter,sans-serif;min-height:44px;padding:0 16px;border:0;border-bottom:2px solid transparent;background:none;color:var(--sub);cursor:pointer;display:flex;align-items:center;gap:8px}
.tabs button i{font-style:normal;font:600 12px "JetBrains Mono",monospace;background:var(--s0);color:var(--sub);border-radius:999px;padding:1px 8px}
.tabs button:hover{color:var(--text)}
.tabs button[aria-selected=true]{color:var(--text);border-bottom-color:var(--peach)}
button:focus-visible,a:focus-visible{outline:2px solid var(--blue);outline-offset:2px;border-radius:6px}
.flow{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.25fr) minmax(0,.9fr);gap:16px;padding-block:28px 8px}
@media(max-width:900px){.flow{grid-template-columns:minmax(0,1fr)}}
.block{background:var(--mantle);border:1px solid var(--s0);border-radius:10px;overflow:hidden;display:flex;flex-direction:column}
.block h2{margin:0;padding:10px 14px;font:600 13px Inter,sans-serif;color:var(--sub);background:var(--crust);border-bottom:1px solid var(--s0);display:flex;justify-content:space-between;align-items:center;gap:8px}
.alert{padding:14px;border-left:4px solid var(--red);margin:14px;background:var(--base);border-radius:6px}
.alert b{display:inline-block;font:700 12px Inter,sans-serif;color:var(--crust);background:var(--red);border-radius:4px;padding:1px 7px;margin-bottom:6px}
.alert div{font-weight:600}
.alert small{display:block;color:var(--sub);font-size:13px;margin-top:4px}
.term{margin:0;padding:16px;font:14px/1.6 "JetBrains Mono",monospace;background:var(--crust);color:var(--text);flex:1;white-space:pre-wrap;overflow-wrap:anywhere}
.term .p{color:var(--green)}.term .c{color:var(--mauve)}.term .a{color:var(--peach)}.term .o{color:var(--sub)}
.copy{font:600 12px Inter,sans-serif;min-height:28px;padding:0 10px;border:1px solid var(--s1);border-radius:6px;background:var(--base);color:var(--text);cursor:pointer}
.tree{margin:0;padding:14px 16px;font:14px/1.75 "JetBrains Mono",monospace;list-style:none}
.tree li{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tree .d{color:var(--blue)}.tree .f{color:var(--text)}.tree .m{color:var(--sub)}
.note{color:var(--sub);max-width:90ch;margin:8px 0 0;font-size:15.5px}
.note::before{content:"";display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--peach);margin-right:8px;vertical-align:1px}
.file{border:1px solid var(--s0);border-radius:10px;margin-block:24px 40px;background:var(--base);overflow:hidden}
.file>h2{margin:0;padding:10px 16px;background:var(--mantle);border-bottom:1px solid var(--s0);font:600 14px "JetBrains Mono",monospace;color:var(--sub);display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.file>h2 .path{color:var(--text)}
.back{font:600 13px Inter,sans-serif;min-height:32px;padding:0 12px;border:1px solid var(--s1);border-radius:6px;background:var(--base);color:var(--blue);cursor:pointer}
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
@media(prefers-reduced-motion:no-preference){.tabs button{transition:color .15s,border-color .15s}}
</style>
</head>
<body>
<header><div class="in">
<div class="brand"><svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true"><rect x="2" y="3" width="20" height="18" rx="4" fill="var(--mauve)"/><path d="M7 9l3 3-3 3M12 15h5" stroke="var(--crust)" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round"/></svg>triagem<a class="lang" href="__OTHERHREF__" hreflang="__OTHERLANG__">__OTHERNAME__</a></div>
<h1>__H1A__ <span>__H1B__</span></h1>
<p>__INTRO__</p>
<nav class="tabs" role="tablist" id="tabs" aria-label="__ARIACASES__"></nav>
</div></header>

<main class="in">
<section class="flow" aria-label="__ARIAFLOW__">
<div class="block"><h2>__ALERTTITLE__</h2><div class="alert"><b>__PROBLEM__</b><div id="alert"></div><small>__SAMPLE__</small></div></div>
<div class="block"><h2>Terminal <button class="copy" id="copy" type="button">__COPY__</button></h2><pre class="term" id="term"></pre></div>
<div class="block"><h2>__PACKAGETITLE__</h2><ul class="tree" id="tree"></ul></div>
</section>
<p class="note" id="note"></p>
<article class="file"><h2 id="filehead"></h2><div class="doc" id="doc"></div></article>
</main>

<footer><div class="in">__FOOTER__</div></footer>

<script id="data" type="application/json">__DATA__</script>
<script>
{
const {ui: UI, cases} = JSON.parse(document.getElementById('data').textContent);
const esc = s => s.replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const RED = /\b(OOMKilled|CrashLoopBackOff|ImagePullBackOff|ErrImagePull|FailedScheduling|Unhealthy|BackOff|Killing|Error|Warning|MinimumReplicasUnavailable|ContainersNotReady|ProgressDeadlineExceeded)\b/g;

function status(s) {
  return s.replace(RED, '<span class="t r">$1</span>')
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

function cells(line) {
  return line.trim().replace(/^\||\|$/g, '').split(/(?<!\\)\|/).map(c => c.trim().replace(/\\\|/g, '|'));
}

function render(md, subs) {
  const L = md.split('\n'), out = [];
  let i = 0;
  while (i < L.length) {
    const l = L[i];
    if (/^`{3,}/.test(l)) {
      const fence = l.match(/^`+/)[0], buf = [];
      i++;
      while (i < L.length && L[i] !== fence) buf.push(L[i++]);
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
      const header = cells(rows[0]);
      const body = rows.slice(2).map(r => '<tr>' + cells(r).map(c => '<td>' + inline(c, subs, true) + '</td>').join('') + '</tr>').join('');
      out.push('<div class="scroll"><table><thead><tr>' + header.map(c => '<th>' + inline(c, subs) + '</th>').join('') + '</tr></thead><tbody>' + body + '</tbody></table></div>');
    } else if (/^ *- /.test(l)) {
      let html = '<ul>', level = 0;
      while (i < L.length && /^ *- /.test(L[i])) {
        const n = L[i].match(/^ */)[0].length >= 2 ? 1 : 0;
        if (n > level) html += '<ul>';
        if (n < level) html += '</ul>';
        level = n;
        html += '<li>' + inline(L[i].replace(/^ *- /, ''), subs) + '</li>';
        i++;
      }
      out.push(html + (level ? '</ul>' : '') + '</ul>');
    } else if (l.trim() === '') {
      i++;
    } else {
      out.push('<p>' + inline(l, subs) + '</p>');
      i++;
    }
  }
  return out.join('\n');
}

function tree(item) {
  const subs = Object.keys(item.subs || {});
  const lines = [['d', item.dir + '/'], ['f', '├── summary.md'], ['f', '├── evidence.json']];
  if (subs.length) {
    lines.push(['d', '├── raw/'], ['m', '│   └── deployment.yaml'], ['d', '└── pods/']);
    subs.forEach((k, n) => lines.push(['f', '    ' + (n === subs.length - 1 ? '└── ' : '├── ') + k.split('/')[1] + '/']));
  } else {
    lines.push(['d', '└── raw/'], ['m', '    ├── pod.yaml'], ['m', '    └── logs/<container>{,.previous}.log']);
  }
  return lines.map(([c, t]) => '<li class="' + c + '">' + esc(t) + '</li>').join('');
}

const doc = document.getElementById('doc'), fileHead = document.getElementById('filehead');
let current = cases[0];

function command(item) { return 'triagem --context lab collect ' + item.input; }

function show(item, sub) {
  current = item;
  for (const b of document.querySelectorAll('#tabs button')) b.setAttribute('aria-selected', b.dataset.id === item.id);
  document.getElementById('alert').textContent = item.alert;
  document.getElementById('term').innerHTML =
    '<span class="p">$</span> <span class="c">triagem</span> --context lab <span class="c">collect</span> <span class="a">' + esc(item.input) + '</span>\n' +
    '<span class="o">' + esc(UI.written) + ': triagem-out/' + esc(item.dir) + '</span>';
  document.getElementById('tree').innerHTML = tree(item);
  document.getElementById('note').textContent = item.note;
  if (sub) {
    fileHead.innerHTML = '<button class="back" id="back" type="button">' + esc(UI.back) + '</button><span class="path">' + esc(item.dir + '/' + sub) + '</span>';
    doc.innerHTML = render(item.subs[sub], null);
    document.getElementById('back').addEventListener('click', () => show(item));
  } else {
    fileHead.innerHTML = '<span class="path">' + esc(item.dir + '/summary.md') + '</span>';
    doc.innerHTML = render(item.summary, item.subs);
  }
}

document.getElementById('tabs').innerHTML = cases.map((c, n) =>
  '<button type="button" role="tab" data-id="' + c.id + '"><i>' + (n + 1) + '</i>' + esc(c.label) + '</button>').join('');
document.getElementById('tabs').addEventListener('click', e => {
  const b = e.target.closest('button');
  if (!b) return;
  const c = cases.find(x => x.id === b.dataset.id);
  history.replaceState(null, '', '#' + c.id);
  show(c);
});
doc.addEventListener('click', e => {
  const a = e.target.closest('a[data-sub]');
  if (!a) return;
  e.preventDefault();
  show(current, a.dataset.sub);
  fileHead.scrollIntoView();
});
document.getElementById('copy').addEventListener('click', async e => {
  try { await navigator.clipboard.writeText(command(current)); e.target.textContent = UI.copied; }
  catch { e.target.textContent = UI.unavailable; }
  setTimeout(() => { e.target.textContent = UI.copy; }, 1500);
});
const initial = cases.find(c => '#' + c.id === location.hash) || cases[0];
show(initial);
}
</script>
</body>
</html>
"""


def page(lang):
    ui = UI[lang]
    other_href, other_lang, other_name = ui["other"]
    js_ui = {k: ui[k] for k in ("copy", "copied", "unavailable", "written", "back")}
    data = json.dumps({"ui": js_ui, "cases": load(lang)}, ensure_ascii=False).replace("</", "<\\/")
    fields = {
        "LANG": LANGS[lang][2], "TITLE": ui["title"], "SEARCH": ui["search"], "H1A": ui["h1a"], "H1B": ui["h1b"],
        "INTRO": ui["intro"], "ARIACASES": ui["ariaCases"], "ARIAFLOW": ui["ariaFlow"],
        "ALERTTITLE": ui["alertTitle"], "PROBLEM": ui["problem"], "SAMPLE": ui["sample"], "COPY": ui["copy"],
        "PACKAGETITLE": ui["packageTitle"], "FOOTER": ui["footer"],
        "OTHERHREF": other_href, "OTHERLANG": other_lang, "OTHERNAME": other_name,
    }
    out = PAGE
    for k, v in fields.items():
        out = out.replace(f"__{k}__", html.escape(v, quote=True))
    return out.replace("__DATA__", data)


def main():
    for lang, (_, name, _) in LANGS.items():
        dest = EXAMPLES / name
        dest.write_text(page(lang))
        print(f"page written: {dest}")


if __name__ == "__main__":
    main()
