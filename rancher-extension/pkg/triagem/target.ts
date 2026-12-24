// What an object of Rancher becomes for the collector, and how it goes in the address of
// the page. No import from Rancher here, so the tests run in plain Node.

export const ROUTE = 'c-cluster-explorer-triagem';

export interface Target {
  target: string;
  namespace: string;
  kind: 'auto' | 'pod' | 'deploy' | 'node';
}

// Types of Rancher that triagem collects.
const KINDS = new Map<string, Target['kind']>([
  ['pod', 'pod'],
  ['apps.deployment', 'deploy'],
  ['node', 'node'],
]);

// Pages of Rancher where a pod, a Deployment or a node has a row. An action is bound to the
// page, not to the type of the row: the page of a StatefulSet lists its pods.
export const PAGES = [
  ...KINDS.keys(), 'workload', 'apps.statefulset', 'apps.daemonset', 'apps.replicaset', 'batch.job', 'batch.cronjob', 'namespace',
];

export interface Resource {
  type?: string;
  metadata?: { name?: string; namespace?: string };
}

// targetOf returns null for a type that triagem does not collect.
export function targetOf(resource?: Resource): Target | null {
  const kind = KINDS.get(resource?.type || '');
  const target = resource?.metadata?.name;

  if (!kind || !target) {
    return null;
  }

  return { target, namespace: resource?.metadata?.namespace || '', kind };
}

// written is the target as the field of the page shows it.
export function written({ target, namespace }: Target): string {
  return namespace ? `${ namespace }/${ target }` : target;
}

type Query = Record<string, unknown>;

// fromQuery reads the address of the page. Anyone can write an address, so only the known
// values pass; the collector only reads the cluster in any case.
export function fromQuery(query: Query): Target | null {
  const text = (key: string) => typeof query[key] === 'string' ? (query[key] as string).trim() : '';
  const kind = text('kind');

  if (!text('target')) {
    return null;
  }

  return {
    target:    text('target'),
    namespace: text('namespace'),
    kind:      [...KINDS.values()].find((k) => k === kind) || 'auto',
  };
}
