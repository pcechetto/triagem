// The catalog image in the Rancher lab, as an admin uses it: import it and install the
// extension, update to the image in NEXT, if any, and remove everything. Before: make
// rancher-lab, and make rancher-catalog with hack/rancher-lab.sh catalog for each image that
// is not published. To keep the extension installed: --test-name-pattern=import
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { test } from 'node:test';
import { BASE, open, shot } from './lab.mjs';

const { IMAGE, NEXT } = process.env; // e.g. ghcr.io/pcechetto/triagem-rancher:0.11.0
const NS = 'cattle-ui-plugin-system';
const server = (...args) => execFileSync('docker', ['exec', 'triagem-rancher-server', ...args], { encoding: 'utf8' });

// Only in this lab: Rancher runs in Docker, outside the cluster that has the catalog, so it
// does not resolve the names of Services. In a Helm installation, it is a pod.
function resolve(ip) {
  const hosts = server('cat', '/etc/hosts').split('\n').filter((line) => line && !line.includes('triagem-rancher-svc'));

  if (ip) {
    hosts.push(`${ ip } triagem-rancher-svc.${ NS }.svc`);
  }
  execFileSync('docker', ['exec', '-i', 'triagem-rancher-server', 'sh', '-c', 'cat > /etc/hosts'], { input: `${ hosts.join('\n') }\n` });
}

const tagOf = (image) => image.split(':').at(-1);
const catalog = (field) => server('kubectl', 'get', 'clusterrepo/triagem-rancher-charts', '-o', `jsonpath={.status.${ field }}`);
const plugin = () => server('kubectl', '-n', NS, 'get', 'uiplugin', 'triagem', '--ignore-not-found', '-o', 'jsonpath={.spec.plugin.version} {.status.cacheState}').trim();
const cardOf = (page) => page.locator('[data-testid^="item-card-"][data-testid$="triagem"], [data-testid="extension-card-triagem"]').first();

async function catalogs(page) {
  await page.goto(`${ BASE }/dashboard/c/local/uiplugins`);
  await page.getByTestId('extensions-page-menu').click();
  await shot(page, 'admin-menu', {});
  await page.getByText('Manage Extension Catalogs').click();
}

// choose clicks an action of the card: in its menu or, in older versions such as 2.10, in a
// button of the card itself.
async function choose(page, name, old, screenshot) {
  await cardOf(page).waitFor();
  await page.waitForTimeout(1000); // the actions change when the catalog is read
  const button = cardOf(page).getByTestId(`extension-card-${ old }-btn-triagem`);
  const menu = cardOf(page).getByTestId('item-card-header-action-menu');

  await button.or(menu).first().waitFor();
  if (await menu.count()) {
    await menu.click();
    await page.getByRole('menuitem', { name }).waitFor();
  }
  await shot(page, screenshot, {});
  await (await menu.count() ? page.getByRole('menuitem', { name }) : button).click();
}

async function until(page, what, seconds, done) {
  for (let i = 0; i < seconds; i++) {
    if (done()) {
      return;
    }
    await page.waitForTimeout(1000);
  }
  assert.fail(`${ what }: not after ${ seconds } s`);
}

// Rancher reads the catalog before its pod is ready, and tries again only minutes later. A
// refresh in the same second as that first try has no effect, so it may take another one.
async function refresh(page, read) {
  await page.goto(`${ BASE }/dashboard/c/local/apps/catalog.cattle.io.clusterrepo`);
  const row = page.getByRole('row').filter({ hasText: 'triagem-rancher-charts' });

  for (let i = 0; i < 3 && !read(); i++) {
    await row.getByRole('button').last().click();
    await shot(page, 'admin-refresh', {});
    await page.getByText('Refresh', { exact: true }).last().click();
    for (let s = 0; s < 8 && !read(); s++) {
      await page.waitForTimeout(1000);
    }
  }
  assert.ok(read(), `Rancher did not read the catalog: ${ catalog('conditions') }`);
}

// loaded checks that the page runs the installed version: Rancher then stops asking to reload.
async function loaded(page) {
  await page.waitForTimeout(2000); // it only compares the versions after the list
  assert.equal(await page.getByTestId('extension-reload-banner').isVisible(), false, 'Rancher still asks to reload the page');
}

test('import the catalog and install the extension', async(t) => {
  assert.ok(IMAGE, 'needs IMAGE');
  resolve(); // forgets the address of a previous import
  // The pod of a previous import answers for 5 seconds more, also to the new Service.
  server('kubectl', '-n', NS, 'wait', '--for=delete', 'pod', '-l', 'catalog.cattle.io/ui-extensions-catalog-image=triagem-rancher', '--timeout=30s');
  const { page } = await open(t, 'admin', 'en-US');

  page.setDefaultTimeout(60000);
  await catalogs(page);
  await page.getByTestId('extensions-catalog-load-dialog').click();
  await page.locator('.labeled-input').filter({ hasText: 'Catalog Image Reference' }).locator('input').fill(IMAGE);
  await shot(page, 'admin-import', {});
  await page.getByTestId('image-load-ext-modal-install-btn').click();
  await page.getByTestId('image-load-ext-modal-install-btn').waitFor({ state: 'detached' });

  server('kubectl', '-n', NS, 'rollout', 'status', 'deployment/triagem-rancher', '--timeout=60s');
  resolve(server('kubectl', '-n', NS, 'get', 'service', 'triagem-rancher-svc', '-o', 'jsonpath={.spec.clusterIP}'));

  await refresh(page, () => catalog('indexConfigMapName'));

  await page.goto(`${ BASE }/dashboard/c/local/uiplugins#available`);
  await choose(page, 'Install', 'install', 'admin-available');
  await page.getByTestId('install-ext-modal-install-btn').waitFor();
  await shot(page, 'admin-install', {});
  await page.getByTestId('install-ext-modal-install-btn').click();
  await until(page, `version ${ tagOf(IMAGE) }`, 40, () => plugin() === `${ tagOf(IMAGE) } cached`);
  await page.goto(`${ BASE }/dashboard/c/local/uiplugins#installed`);
  await page.reload();
  await cardOf(page).waitFor();
  await loaded(page);
  await shot(page, 'admin-installed', {});

});

test('update to the next version', { skip: !NEXT && 'needs NEXT' }, async(t) => {
  const { page } = await open(t, 'admin', 'en-US');
  const before = catalog('downloadTime');

  // By hand: Deployment triagem-rancher of the local cluster, Edit Config, Container Image.
  server('kubectl', '-n', NS, 'set', 'image', 'deployment/triagem-rancher', `container-0=${ NEXT }`);
  server('kubectl', '-n', NS, 'rollout', 'status', 'deployment/triagem-rancher', '--timeout=60s');
  await refresh(page, () => catalog('downloadTime') !== before);

  await page.goto(`${ BASE }/dashboard/c/local/uiplugins#installed`);
  await choose(page, 'Upgrade', 'update', 'admin-upgrade');
  await page.getByTestId('install-ext-modal-install-btn').click();
  await until(page, `version ${ tagOf(NEXT) }`, 40, () => plugin() === `${ tagOf(NEXT) } cached`);
  await page.goto(`${ BASE }/dashboard/c/local/uiplugins#installed`);
  await page.reload();
  await cardOf(page).waitFor();
  await loaded(page);
});

test('remove the extension and then the catalog', async(t) => {
  const { page } = await open(t, 'admin', 'en-US');

  await page.goto(`${ BASE }/dashboard/c/local/uiplugins#installed`);
  await choose(page, 'Uninstall', 'uninstall', 'admin-uninstall');
  await page.locator('#modals').getByRole('button', { name: 'Uninstall' }).click();
  await until(page, 'extension removed', 40, () => plugin() === '');

  await catalogs(page);
  await page.getByRole('row').filter({ hasText: 'triagem-rancher' }).getByRole('button').last().click();
  await page.getByText(/Uninstall/).last().click();
  await page.locator('#modals').getByRole('button', { name: 'Uninstall' }).click();
  const left = () => server('kubectl', '-n', NS, 'get', 'deployment,service,uiplugin,app,clusterrepo', '-o', 'name').split('\n').filter((name) => name.includes('triagem')).join(' ');

  await until(page, `nothing left (${ left() })`, 20, () => left() === '');
});
