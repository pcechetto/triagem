// The extension in the Rancher lab (make rancher-lab), in a real browser, as the person who
// uses it: from the menu of a pod and from the page in the menu of the cluster.
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import { before, describe, test } from 'node:test';
import { setTimeout as sleep } from 'node:timers/promises';
import { BASE, DIR, open, shot } from './lab.mjs';

const cluster = fs.readFileSync(`${ DIR }/reader.config`, 'utf8').match(/k8s\/clusters\/([^"\s]+)/)[1];
const get = (app, path) => execFileSync('kubectl', ['--kubeconfig', `${ DIR }/direct.config`, '-n', 'triagem-lab', 'get', 'pods', '-l', `app=${ app }`,
  '-o', `jsonpath={.items[0].${ path }}`], { encoding: 'utf8' });
const podOf = (app) => get(app, 'metadata.name');

const go = (page, where) => page.goto(`${ BASE }/dashboard/c/${ cluster }/explorer/${ where }`);

async function ask(page, target) {
  await page.getByTestId('triagem-target').fill(target);
  await page.getByTestId('triagem-collect').click();
}

// The pods of a lab that was just created still have to fail: until then there is nothing to find.
before(async() => {
  for (const app of ['oomkill', 'hostile']) {
    for (let i = 0; !(Number(get(app, 'status.containerStatuses[0].restartCount')) > 0); i++) {
      assert.ok(i < 60, `the pod of ${ app } did not restart in 2 minutes`);
      await sleep(2000);
    }
  }
});

const codes = (page) => page.getByTestId('triagem-finding').evaluateAll((all) => all.map((e) => e.dataset.code));

describe('extension', { concurrency: 4 }, () => {
test('from the menu of a pod to the package', async(t) => {
  const { page, requests } = await open(t, 'reader');
  const pod = podOf('oomkill');

  await go(page, 'pod');
  const row = page.locator('tr', { hasText: pod });

  await row.waitFor();
  assert.ok(!requests.some((r) => r.url.includes('triagem.wasm')), 'the collector was downloaded before the first use');
  await row.locator('button[aria-haspopup]').last().click();
  await shot(page, 'menu');
  requests.length = 0;
  await page.getByText('Coletar evidências', { exact: true }).click();
  await page.getByTestId('triagem-result').waitFor();
  await shot(page, 'result');

  assert.ok(page.url().includes(`/explorer/triagem?target=${ pod }&namespace=triagem-lab&kind=pod`), page.url());
  assert.deepEqual(await codes(page), ['MemoryLimitExceeded']);
  const text = await page.getByTestId('triagem-result').innerText();

  assert.match(text, /O container app foi morto por usar mais memória que o limite \(64Mi\)/);
  assert.match(text, /O que fazer\s+Compare o uso atual com o limite\.\s+Veja o que o container fez antes de ser morto\.\s+Depois aumente o limite/);
  assert.match(text, /lastTermination\.reason: OOMKilled/);
  assert.ok(!text.includes('kubectl'), 'a command is visible outside the part for the terminal');

  // Only reads, and only in this Rancher. The pages of Rancher look for their own news, after
  // the login, at any moment.
  const own = [BASE, 'blob:', 'data:', 'https://updates.rancher.io/'];

  assert.deepEqual(requests.filter((r) => !own.some((start) => r.url.startsWith(start))), []);
  const reads = requests.filter((r) => r.url.includes(`/k8s/clusters/${ cluster }/api`));

  assert.ok(reads.length >= 10, `${ reads.length } requests to the cluster`);
  assert.deepEqual(reads.filter((r) => r.method !== 'GET' || /\/(secrets|configmaps|exec|attach|portforward|proxy)(\/|\?|$)/.test(r.url)), []);

  const [download] = await Promise.all([page.waitForEvent('download'), page.getByTestId('triagem-download').click()]);

  assert.match(download.suggestedFilename(), new RegExp(`^\\d{8}T\\d{6}Z_pod_triagem-lab_${ pod }\\.zip$`));
  const files = execFileSync('unzip', ['-Z1', await download.path()], { encoding: 'utf8' }).trim().split('\n');
  const folder = download.suggestedFilename().replace(/\.zip$/, '');

  assert.ok(['evidence.json', 'summary.md', 'raw/pod.yaml'].every((f) => files.includes(`${ folder }/${ f }`)), files.join(' '));
  await page.getByTestId('triagem-copy').click();
  await page.getByText('Copiado', { exact: true }).waitFor();
  assert.match(await page.evaluate(() => navigator.clipboard.readText()), /^# Evidências: pod triagem-lab\//);

  // The next collection does not download the collector again.
  requests.length = 0;
  await ask(page, 'triagem-lab/oomkill');
  await page.getByRole('heading', { name: 'Deployment triagem-lab/oomkill' }).waitFor();
  assert.deepEqual(await codes(page), ['MemoryLimitExceeded']);
  assert.ok(!requests.some((r) => r.url.includes('triagem.wasm')));
  await page.goBack();
  await page.getByRole('heading', { name: `Pod triagem-lab/${ pod }` }).waitFor();
});

test('from the page of the pod', async(t) => {
  const { page } = await open(t, 'reader');

  await go(page, `pod/triagem-lab/${ podOf('oomkill') }`);
  await page.locator('[data-testid=masthead-action-menu], .actions button[aria-haspopup]').first().click();
  await page.getByText('Coletar evidências', { exact: true }).click();
  await page.getByTestId('triagem-result').waitFor();
  assert.deepEqual(await codes(page), ['MemoryLimitExceeded']);
});

test('from the menu of the cluster, with the name of the alert', async(t) => {
  const { page } = await open(t, 'reader');

  await go(page, '');
  await page.locator('nav, .side-nav').getByText('triagem', { exact: true }).first().click();
  await page.getByTestId('triagem-target').waitFor();
  await shot(page, 'page');
  await ask(page, 'k3s'); // a node, by its name only
  await page.getByRole('heading', { name: /k3s$/ }).waitFor();
  await ask(page, 'does-not-exist');
  const failure = page.getByTestId('triagem-failure');

  await failure.waitFor();
  assert.equal(await failure.getAttribute('data-code'), 'notFound');
  assert.equal(await page.getByTestId('triagem-result').count(), 0, 'the result of the previous target is still there');
});

test('a log does not run in the page', async(t) => {
  const { page } = await open(t, 'reader');

  // Right after a restart the container is running, and no rule applies until it ends again.
  for (let i = 0; i < 5; i++) {
    await go(page, 'triagem?target=hostile&namespace=triagem-lab&kind=deploy');
    await page.getByTestId('triagem-result').waitFor();
    if ((await codes(page)).length) {
      break;
    }
    await page.waitForTimeout(2000);
  }
  assert.deepEqual(await codes(page), ['ContainerCrashing']);
  await page.getByTestId('triagem-summary').locator('summary').click();
  await shot(page, 'hostile');
  assert.match(await page.getByTestId('triagem-finding').innerText(), /<img src=x onerror="window\.hacked=1"><script>/);
  assert.equal(await page.locator('.triagem img, .triagem script, .triagem b').count(), 0);
  assert.equal(await page.evaluate(() => window.hacked), undefined);
});

test('a member of one project', async(t) => {
  const { page } = await open(t, 'project');

  await go(page, `triagem?target=${ podOf('oomkill') }&namespace=triagem-lab&kind=pod`);
  await page.getByTestId('triagem-gaps').waitFor();
  assert.match(await page.getByTestId('triagem-gaps').innerText(), /nó/);
  assert.deepEqual(await codes(page), ['MemoryLimitExceeded']);
  await ask(page, 'oomkill');
  const failure = page.getByTestId('triagem-failure');

  await failure.waitFor();
  assert.equal(await failure.getAttribute('data-code'), 'access');
  assert.match(await failure.innerText(), /Escreva o alvo com o namespace/);
});

test('a session that ended', async(t) => {
  const { page } = await open(t, 'reader');

  await go(page, 'triagem?target=triagem-lab/oomkill');
  await page.getByTestId('triagem-result').waitFor();
  assert.equal(await page.evaluate(async() => {
    const csrf = document.cookie.match(/CSRF=([^;]+)/)?.[1] || '';

    return (await fetch('/v3/tokens?action=logout', { method: 'POST', headers: { 'X-API-CSRF': csrf, 'Content-Type': 'application/json' }, body: '{}' })).status;
  }), 200);
  await page.getByTestId('triagem-collect').click();
  // Rancher itself may take the person to the login first.
  const failure = page.getByTestId('triagem-failure');

  await Promise.race([failure.waitFor(), page.waitForURL('**/auth/login**')]);
  if (await failure.count()) {
    await shot(page, 'session');
    assert.equal(await failure.getAttribute('data-code'), 'session');
    assert.match(await failure.getByRole('link').getAttribute('href'), /\/auth\/login/);
  }
});

test('in English', async(t) => {
  const { page } = await open(t, 'reader', 'en-US');

  await go(page, 'triagem?target=triagem-lab/oomkill');
  await page.getByTestId('triagem-result').waitFor();
  const text = await page.getByTestId('triagem-result').innerText();

  assert.match(text, /What may be wrong/);
  assert.match(text, /was killed for using more memory than its limit/);
});
});
