// What the browser tests share: the Rancher lab (make rancher-lab), a browser and the login.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { after, before } from 'node:test';
import { chromium } from 'playwright';

export const BASE = 'https://127.0.0.1:8443';
export const DIR = path.join(os.homedir(), '.kube/triagem-rancher');
const SHOTS = process.env.SHOTS; // folder for screenshots, if any

export const shot = (page, name, options = { fullPage: true }) => SHOTS && page.screenshot({ path: `${ SHOTS }/${ name }.png`, ...options });

let browser;

before(async() => {
  browser = await chromium.launch();
});
after(() => browser?.close());

// open logs in and returns the page and what it asked for since the last reset.
export async function open(t, user, locale = 'pt-BR') {
  const context = await browser.newContext({ ignoreHTTPSErrors: true, locale, timezoneId: 'America/Sao_Paulo', viewport: { width: 1400, height: 1000 }, permissions: ['clipboard-read', 'clipboard-write'] });

  t.after(() => context.close());
  const page = await context.newPage();
  const requests = [];

  page.setDefaultTimeout(20000);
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
