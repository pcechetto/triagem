import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fromQuery, targetOf } from '../pkg/triagem/target.ts';

test('the row of a pod, a Deployment and a node', () => {
  assert.deepEqual(targetOf({ type: 'pod', metadata: { name: 'api-1', namespace: 'shop' } }), { target: 'api-1', namespace: 'shop', kind: 'pod' });
  assert.deepEqual(targetOf({ type: 'apps.deployment', metadata: { name: 'api', namespace: 'shop' } }), { target: 'api', namespace: 'shop', kind: 'deploy' });
  assert.deepEqual(targetOf({ type: 'node', metadata: { name: 'worker-1' } }), { target: 'worker-1', namespace: '', kind: 'node' });
});

test('other types have no action', () => {
  for (const r of [undefined, {}, { type: 'apps.statefulset', metadata: { name: 'db' } }, { type: 'pod' }, { type: 'constructor', metadata: { name: 'x' } }]) {
    assert.equal(targetOf(r), null);
  }
});

test('the address of the page', () => {
  assert.deepEqual(fromQuery({ target: ' api-1 ', namespace: 'shop', kind: 'pod' }), { target: 'api-1', namespace: 'shop', kind: 'pod' });
  assert.deepEqual(fromQuery({ target: 'shop/api' }), { target: 'shop/api', namespace: '', kind: 'auto' });
  // Written by hand: an unknown kind, or the same key twice.
  assert.deepEqual(fromQuery({ target: 'api', kind: 'secret', namespace: ['a', 'b'] }), { target: 'api', namespace: '', kind: 'auto' });
  assert.equal(fromQuery({}), null);
  assert.equal(fromQuery({ target: ' ' }), null);
  assert.equal(fromQuery({ target: ['a', 'b'] }), null);
});
