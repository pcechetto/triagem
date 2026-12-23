import assert from 'node:assert/strict';
import { test } from 'node:test';
import { failure } from '../pkg/triagem/collector.ts';
import { language, texts } from '../pkg/triagem/text.ts';

test('language of the browser', () => {
  for (const [browser, want] of [['pt-BR', 'pt-BR'], ['pt', 'pt-BR'], ['pt-PT', 'pt-BR'], ['en-US', 'en'], ['es', 'en'], ['', 'en'], ['ptx', 'en']]) {
    assert.equal(language(browser), want, browser);
  }
});

test('every text has a translation of its own', () => {
  const en = texts('en'), pt = texts('pt-BR');

  for (const key of Object.keys(en) as (keyof typeof en)[]) {
    assert.ok(pt[key], key);
    if (key !== 'menu') {
      assert.notEqual(pt[key], en[key], key);
    }
  }
});

test('error of the collector', () => {
  assert.deepEqual(failure('{"code":"session","text":"Log in","detail":"403"}'), { code: 'session', text: 'Log in', detail: '403' });
  assert.deepEqual(failure('{"code":"other","text":"","detail":"x"}'), { code: 'other', text: '', detail: 'x' });
  assert.deepEqual(failure(new Error('boom')), { code: 'other', text: '', detail: 'Error: boom' });
  assert.deepEqual(failure('null'), { code: 'other', text: '', detail: 'null' });
});
