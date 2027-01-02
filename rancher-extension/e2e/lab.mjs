// What the browser tests share: the Rancher lab (make rancher-lab), a browser and the login.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { after, before } from 'node:test';
import { chromium, firefox } from 'playwright';

export const BASE = 'https://127.0.0.1:8443';
export const DIR = path.join(os.homedir(), '.kube/triagem-rancher');
const SHOTS = process.env.SHOTS; // folder for screenshots, if any
const BROWSER = process.env.E2E_BROWSER || 'chromium'; // or firefox
const FAILURES = path.join(import.meta.dirname, '../../bin/rancher-e2e');

export const shot = (page, name, options = { fullPage: true }) => SHOTS && page.screenshot({ path: `${ SHOTS }/${ name }.png`, ...options });

let browser;

before(async() => {
  // Only Chromium has the permission to read the clipboard. In Firefox it is a preference.
  browser = BROWSER === 'firefox' ?
    await firefox.launch({ firefoxUserPrefs: { 'dom.events.testing.asyncClipboard': true } }) :
    await chromium.launch();
});
after(() => browser?.close());

let failures = 0;

// recordFailure keeps what the page showed and did when the test fails: some failures do not
// happen again.
function recordFailure(t, page, user) {
  const start = Date.now();
  const log = [];
  const add = (...what) => log.push(`${ Date.now() - start } ms ${ what.join(' ').replaceAll(BASE, '').slice(0, 500) }`);

  page.on('framenavigated', (f) => f === page.mainFrame() && add('page', f.url()));
  page.on('pageerror', (e) => add('error', e.stack));
  page.on('console', (m) => m.type() === 'error' && add('console', m.text()));
  page.on('response', (r) => add(r.status(), r.request().method(), r.url()));
  page.on('requestfailed', (r) => add('failed', r.method(), r.url(), r.failure()?.errorText));

  t.after(async() => {
    if (t.passed) {
      return;
    }
    const file = path.join(FAILURES, `${ t.name.replace(/\W+/g, '-') }-${ user }-${ process.pid }-${ ++failures }`);
    const text = await page.locator('body').innerText({ timeout: 5000 }).catch(String);

    fs.mkdirSync(FAILURES, { recursive: true });
    fs.writeFileSync(`${ file }.txt`, `${ new Date(start).toISOString() } ${ t.name }\n${ t.error?.stack }\n\n${ log.join('\n') }\n\n${ page.url() }\n${ text }\n`);
    await page.screenshot({ path: `${ file }.png`, timeout: 5000 }).catch(() => {});
    console.log(`what the page showed: ${ file }.txt`);
  });
}

// open logs in and returns the page and what it asked for since the last reset.
export async function open(t, user, locale = 'pt-BR') {
  const context = await browser.newContext({ ignoreHTTPSErrors: true, locale, timezoneId: 'America/Sao_Paulo', viewport: { width: 1400, height: 1000 }, permissions: BROWSER === 'firefox' ? [] : ['clipboard-read', 'clipboard-write'] });

  const page = await context.newPage();

  recordFailure(t, page, user); // before the page closes
  t.after(() => context.close());
  const requests = [];

  // The runner of CI has Rancher, K3s and all these pages in 4 CPUs: there Firefox alone took
  // 9 seconds to start the collector.
  page.setDefaultTimeout(process.env.CI ? 60000 : 20000);
  // On the first login of a user, the news of the Rancher version open over the page at any moment.
  const news = page.locator('#modals').getByRole('button', { name: 'Close', exact: true });

  await page.addLocatorHandler(news, () => news.click());
  page.on('request', (r) => requests.push({ method: r.method(), url: r.url() }));
  await page.goto(`${ BASE }/dashboard/auth/login`);
  await page.getByTestId('local-login-username').fill(user);
  await page.locator('input[type=password]').fill(fs.readFileSync(`${ DIR }/${ user }.password`, 'utf8'));
  await page.locator('#submit').click();
  await page.waitForURL((u) => !String(u).includes('/auth/login'));
  return { page, requests, context };
}

// settled waits for the result, and collects again while the killed container has no last
// termination. Kubernetes sometimes reports it so, and the page then tells the same problem in
// other words. It can last until the next restart, more than a minute later.
export async function settled(page) {
  const end = Date.now() + 100000;

  for (;;) {
    await page.getByTestId('triagem-result').waitFor();
    if (!/último término: nenhum registrado/i.test(await page.getByTestId('triagem-observed').innerText())) {
      return;
    }
    if (Date.now() > end) {
      throw new Error('the killed container still has no last termination');
    }
    await page.waitForTimeout(3000);
    await page.getByTestId('triagem-collect').click();
  }
}
