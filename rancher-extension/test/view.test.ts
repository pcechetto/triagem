import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { test } from 'node:test';
import { type Evidence, findingView, parts, sentence, title } from '../pkg/triagem/view.ts';

const examples = path.join(import.meta.dirname, '../../examples');
const packages = ['en', 'pt-BR'].flatMap((lang) => fs.readdirSync(path.join(examples, lang), { recursive: true, encoding: 'utf8' })
  .filter((f) => path.basename(f) === 'evidence.json').map((f) => path.join(examples, lang, f)));

test('code pieces of a text', () => {
  assert.deepEqual(parts('see `kubectl get pods` now'), [{ code: false, text: 'see ' }, { code: true, text: 'kubectl get pods' }, { code: false, text: ' now' }]);
  assert.deepEqual(parts(''), []);
});

// The real packages of examples/ are the contract: the page shows every hypothesis, step
// and evidence of them, and a command never appears outside the part for the terminal.
test('every example package', () => {
  let findings = 0, terminal = 0, steps = 0;

  assert.ok(packages.length > 30, `${ packages.length } packages`);
  for (const file of packages) {
    const e: Evidence = JSON.parse(fs.readFileSync(file, 'utf8'));

    assert.ok(title(e).includes(e.target.split('/').pop()!) || e.resolution?.resolved, file);
    for (const f of e.findings) {
      const v = findingView(f);

      findings++;
      steps += v.steps.length;
      terminal += v.terminal.length;
      assert.equal(v.text.map((p) => p.text).join(''), sentence(f.text).replaceAll('`', ''), file);
      assert.equal(v.steps.length, f.nextSteps.length, file);
      assert.equal(v.terminal.length, f.nextSteps.filter((s) => /`(kubectl|docker|systemctl|ssh) /.test(s)).length, `${ file }: ${ JSON.stringify(f.nextSteps) }`);
      assert.equal(v.evidence.length, f.evidence.length, file);
      for (const c of v.evidence) {
        assert.ok(c.label && c.where, `${ file }: ${ JSON.stringify(c) }`);
      }
      for (const s of v.steps) {
        const text = s.map((p) => p.text).join('');

        assert.ok(!/kubectl|docker |systemctl/.test(text) && /^\p{Lu}.*[^:,]\.$/su.test(text), `${ file }: ${ text }`);
      }
    }
  }
  assert.ok(findings > 20 && terminal > 20 && steps > 0, `${ findings } hypotheses, ${ terminal } with a command, ${ steps } without`);
});

test('a step without its command', () => {
  const view = (step: string) => findingView({ code: 'X', object: 'Pod/a', text: 'a', nextSteps: [step], evidence: [] });
  const plain = (step: string) => view(step).steps[0].map((p) => p.text).join('');

  assert.equal(plain('compare the use with the limit: `kubectl top pod x`'), 'Compare the use with the limit.');
  assert.equal(plain('check the kubelet: `systemctl status kubelet`, `journalctl -u kubelet`'), 'Check the kubelet.');
  assert.equal(plain('confira se a tag existe, por exemplo: `docker manifest inspect x`'), 'Confira se a tag existe.');
  assert.equal(plain('check that the tag exists, e.g. `docker manifest inspect x`'), 'Check that the tag exists.');
  assert.equal(plain('see the classes and the volumes: `kubectl get sc` and `kubectl get pv`'), 'See the classes and the volumes.');
  assert.equal(plain('veja as classes: `kubectl get sc` e `kubectl get pv`'), 'Veja as classes.');
  assert.equal(plain('é preciso criá-lo de novo'), 'É preciso criá-lo de novo.');
  // Not a command: the place in the package stays.
  assert.equal(plain('see the names in `/pod/containers/0/env`'), 'See the names in /pod/containers/0/env.');
  assert.equal(view('see the names in `/pod/containers/0/env`').terminal.length, 0);
});

test('a hypothesis of many pods says whose evidence it has', () => {
  const one = { code: 'X', object: 'Pod/a', container: 'app', text: 'a', nextSteps: [], evidence: [] };
  const many = findingView({ ...one, pods: ['a', 'b', 'c'], note: 'the ones of pod a; see `pods/<pod>/summary.md`.' });

  assert.equal(many.title, '3 pods · app');
  assert.deepEqual(many.note, [{ code: false, text: 'the ones of pod a; see ' }, { code: true, text: 'pods/<pod>/summary.md' }, { code: false, text: '.' }]);
  assert.equal(findingView(one).title, 'Pod/a · app');
  assert.deepEqual(findingView(one).note, []);
});

test('short name of an evidence', () => {
  const label = (c: object) => findingView({ code: 'X', object: 'Pod/a', text: '', nextSteps: [], evidence: [{ file: 'evidence.json', value: 'v', ...c }] }).evidence[0].label;

  assert.equal(label({ path: '/pod/containers/0/lastTermination/reason' }), 'lastTermination.reason');
  assert.equal(label({ path: '/pod/containers/0/restartCount' }), 'containers.restartCount');
  assert.equal(label({ path: '/node/labels/kubernetes.io~1arch' }), 'labels.kubernetes.io/arch');
  assert.equal(label({ file: 'raw/logs/app.log', path: 'L12' }), 'app.log L12');
  assert.equal(label({ file: 'raw/pod.yaml' }), 'pod.yaml');
});
