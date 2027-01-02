// What was observed comes first in every collection, with or without a problem. In the
// Rancher lab, as extension.test.mjs.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import { before, describe, test } from 'node:test';
import { BASE, DIR, open, settled, shot } from './lab.mjs';

const cluster = fs.readFileSync(`${ DIR }/reader.config`, 'utf8').match(/k8s\/clusters\/([^"\s]+)/)[1];

before(() => {
  execFileSync('kubectl', ['--kubeconfig', `${ DIR }/direct.config`, '-n', 'triagem-lab', 'wait', '--for=condition=Ready', '--timeout=120s',
    'pod/healthy', 'pod/error-at-the-end', 'pod/recovered']);
  execFileSync('kubectl', ['--kubeconfig', `${ DIR }/direct.config`, '-n', 'triagem-lab', 'wait', '--timeout=120s', 'pod', '-l', 'app=repeated',
    '--for=jsonpath={.status.containerStatuses[0].state.waiting.reason}=CreateContainerConfigError']);
});

const result = (page) => page.getByTestId('triagem-result').waitFor();

async function collect(t, query, user = 'reader', locale = 'pt-BR', wait = result) {
  const { page } = await open(t, user, locale);

  await page.goto(`${ BASE }/dashboard/c/${ cluster }/explorer/triagem?${ query }`);
  await wait(page);
  await shot(page, `observed-${ query.replace(/\W+/g, '-') }-${ user }-${ locale }`);

  return {
    page,
    lines:    await page.getByTestId('triagem-observed').locator('li').allInnerTexts(),
    headings: await page.locator('[data-testid=triagem-result] h3').allInnerTexts(),
    text:     await page.getByTestId('triagem-result').innerText(),
  };
}

const has = (lines, want) => assert.ok(lines.some((l) => want instanceof RegExp ? want.test(l) : l === want), `${ want } not in:\n${ lines.join('\n') }`);

describe('what was observed', { concurrency: 4 }, () => {
test('a pod without any problem', async(t) => {
  const { lines, headings, text } = await collect(t, 'target=healthy&namespace=triagem-lab&kind=pod');

  assert.deepEqual(lines.slice(0, 5), ['Fase: Running, no nó k3s', 'Containers prontos: 1/1', 'Restarts: 0', 'Último término: nenhum registrado', 'Condições do pod em False: nenhuma']);
  has(lines, /^Log de app: 2 linha\(s\) coletada\(s\), 0 reconhecida\(s\) como linha de erro/);
  assert.match(headings[0], /^O que foi observado/);
  assert.ok(!headings.some((h) => h.includes('O que pode estar errado')));
  assert.match(text, /Nenhuma regra se aplicou aos dados coletados\./);
});

test('an error in the last line of the log', async(t) => {
  const { lines } = await collect(t, 'target=error-at-the-end&namespace=triagem-lab&kind=pod');

  has(lines, /^Log de app: 2 linha\(s\) coletada\(s\), 1 reconhecida\(s\) como linha de erro/);
});

test('a pod that recovered: the facts first, and the hypothesis below', async(t) => {
  const { lines, headings } = await collect(t, 'target=recovered&namespace=triagem-lab&kind=pod');

  has(lines, 'Containers prontos: 1/1');
  has(lines, 'Restarts: 1');
  has(lines, /^Último término: app OOMKilled, exit 137, fim /);
  has(lines, /^Log da execução anterior de app: /);
  assert.match(headings[0], /^O que foi observado/);
  assert.match(headings[1], /^O que pode estar errado/);
});

test('a Deployment and a node', async(t) => {
  const [deploy, node] = await Promise.all([collect(t, 'target=oomkill&namespace=triagem-lab&kind=deploy', 'reader', 'pt-BR', settled), collect(t, 'target=k3s&kind=node')]);

  has(deploy.lines, /^Réplicas: desejadas 1, prontas \d/);
  has(deploy.lines, /^Pod oomkill-\S+: .*último término: app OOMKilled/);
  has(node.lines, /^Condições do nó: .*Ready=True/);
  has(node.lines, /^Pods no nó: \d+ \(/);
});

test('in English', async(t) => {
  const { lines, headings, text } = await collect(t, 'target=healthy&namespace=triagem-lab&kind=pod', 'reader', 'en-US');

  assert.match(headings[0], /^What was observed/);
  has(lines, 'Last termination: none recorded');
  assert.match(text, /No rule matched the collected data\./);
});

// As many as in the summary, which keeps apart the pods with another text.
test('the same problem in all the pods of a Deployment comes once', async(t) => {
  const { page } = await collect(t, 'target=repeated&namespace=triagem-lab&kind=deploy');
  const titles = await page.getByTestId('triagem-finding').locator('h4').allInnerTexts();
  const summary = await page.getByTestId('triagem-summary').locator('pre').textContent();
  const inSummary = summary.split('\n## Hipóteses\n')[1].split('\n## ')[0].match(/^### .*$/gm);

  assert.equal(titles.length, inSummary.length, `${ titles.join('\n') }\n\nin the summary:\n${ inSummary.join('\n') }`);
  has(titles, /^3 pods · app/);
  assert.match(await page.getByTestId('triagem-note').first().innerText(), /são os do pod repeated-\S+; os outros pods têm os seus em pods\/<pod>\/summary\.md/);
});

test('a member of one project: what could not be read is not shown as none', async(t) => {
  const { lines, page } = await collect(t, 'target=healthy&namespace=triagem-lab&kind=pod', 'project');

  has(lines, 'Containers prontos: 1/1');
  has(lines, 'Eventos Warning: nenhum entre os lidos; não foi possível ler parte dos eventos');
  assert.match(await page.getByTestId('triagem-gaps').innerText(), /Nó k3s não lido/);
});

test('a member of one project: the gaps of the pods of a Deployment, as in the summary', async(t) => {
  const { page } = await collect(t, 'target=oomkill&namespace=triagem-lab&kind=deploy', 'project');
  const shown = await page.getByTestId('triagem-gaps').locator('li').allInnerTexts();
  const summary = await page.getByTestId('triagem-summary').locator('pre').textContent();
  const inSummary = summary.split('## Lacunas da coleta\n\n')[1].split('\n\n')[0].trim().split('\n');

  has(shown, /^Pod oomkill-\S+: nó k3s não lido/);
  assert.equal(shown.length, inSummary.length, `${ shown.join('\n') }\n\nin the summary:\n${ inSummary.join('\n') }`);
});
});
