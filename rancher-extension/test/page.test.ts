import assert from 'node:assert/strict';
import fs from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';
import path from 'node:path';
import { test } from 'node:test';
import * as target from '../pkg/triagem/target.ts';
import * as view from '../pkg/triagem/view.ts';

// The logic of Triagem.vue, without Vue and without Rancher: the script of the page with its
// imports replaced, and a router that only knows the query. What is on the screen is
// tested in e2e/.
const file = fs.readFileSync(path.join(import.meta.dirname, '../pkg/triagem/Triagem.vue'), 'utf8');
const script = stripTypeScriptTypes(file.split('<script lang="ts">')[1].split('</script>')[0].replace(/^import .*$/gm, '')).replace('export default', 'return');

function open(query: Record<string, string>) {
  const asked: target.Target[] = [];
  const answers: (() => void)[] = [];
  const names = { ...target, ...view, defineComponent: (c: any) => c, Parts: {}, texts: () => ({}), language: () => 'en', collect: (_: any, asks: target.Target) => {
    asked.push(asks);
    return new Promise((resolve) => answers.push(() => resolve({ name: asks.target })));
  } };
  const component = new Function(...Object.keys(names), script)(...Object.values(names));
  const page: any = { ...component.data(), ...component.methods, $route: { params: { cluster: 'local' }, query: {} }, $store: { getters: {} } };
  const go = (to: Record<string, string>) => {
    page.$route.query = to;
    component.watch['$route.query'].handler.call(page, to);
  };

  page.$router = { push: (to: any) => go(to.query) };
  page.$route.query = query;
  if (component.watch['$route.query'].immediate) {
    component.watch['$route.query'].handler.call(page, query);
  }

  return { component, page, asked, go, answer: async() => {
    answers.shift()!();
    await new Promise(setImmediate);
  } };
}

test('the form of the page calls submit, and does not reload the page', () => {
  assert.match(file, /<form[^>]*@submit\.prevent="submit"/);
});

test('the button repeats the target of the address, with its kind and namespace', async() => {
  for (const query of [{ target: 'n1', namespace: '', kind: 'node' }, { target: 'web', namespace: 'lab', kind: 'deploy' }, { target: 'lab/app', namespace: '', kind: 'auto' }]) {
    const { page, asked, answer } = open(query);

    page.submit(); // while the first one runs
    assert.deepEqual(asked, [query]);
    await answer();
    page.submit();
    assert.deepEqual(asked, [query, query]);
  }
});

test('another name in the field is another target', async() => {
  const { page, asked, answer } = open({ target: 'web', namespace: 'lab', kind: 'deploy' });

  await answer();
  page.input = ' web ';
  page.submit();
  assert.deepEqual(asked[1], { target: 'web', namespace: '', kind: 'auto' });
  assert.deepEqual(page.$route.query, { target: 'web' });
});

test('Back to the address without a target empties the page', async() => {
  const { page, asked, go, answer } = open({});
  const empty = { input: '', stage: '', result: null, failure: null, copied: '' };
  const shown = () => Object.fromEntries(Object.keys(empty).map((key) => [key, page[key]]));

  page.input = 'lab/app';
  page.submit();
  await answer();
  assert.equal(page.result.name, 'lab/app');
  page.copied = 'copied';
  go({});
  assert.deepEqual(shown(), empty);

  // Back before the answer: it is not shown when it comes.
  page.input = 'lab/app';
  page.submit();
  go({});
  assert.deepEqual(shown(), empty);
  await answer();
  assert.deepEqual(shown(), empty);
  assert.equal(asked.length, 2);
});

test('what was observed comes before the hypotheses, in every collection', () => {
  const observed = file.indexOf('data-testid="triagem-observed"');

  assert.ok(observed > 0 && observed < file.indexOf('{{ t.hypotheses }}'));
  assert.match(file, /<section v-if="findings\.length">\s*<h3>{{ t\.hypotheses }}/);

  const component = open({}).component;

  assert.deepEqual(component.computed.observed.call({ result: { observed: ['Log of `app`: empty'] } }), [view.parts('Log of `app`: empty')]);
  assert.deepEqual(component.computed.observed.call({ result: null }), []);
});

test('the hypotheses are the ones of summary.md, and not one for each pod', () => {
  const { component } = open({});
  const evidence = { findings: [1, 2, 3].map((n) => ({ code: 'X', object: `Pod/${ n }`, text: 'a', nextSteps: [], evidence: [] })) };
  const hypotheses = [{ ...evidence.findings[0], pods: ['1', '2', '3'], note: 'b' }];

  const cards = component.computed.findings.call({ evidence, result: { evidence: JSON.stringify(evidence), hypotheses: JSON.stringify(hypotheses) } });

  assert.deepEqual(cards.map((c: any) => c.title), ['3 pods']);
  assert.deepEqual(component.computed.findings.call({ evidence: null, result: null }), []);
});

// gaps of evidence.json has only the ones of the target: those of the pods of a Deployment are
// in podGaps. The collector joins both, as in summary.md.
test('what could not be read comes from the collector, with the gaps of the pods', () => {
  assert.match(file, /<section v-if="result\.gaps\.length">\s*<h3>{{ t\.gaps }}/);
  assert.match(file, /v-for="\(g, i\) in result\.gaps"/);
  assert.doesNotMatch(file, /evidence\??\.(gaps|podGaps)/);
});
