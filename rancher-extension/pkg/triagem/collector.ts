// Loads the collector (Go, compiled to WebAssembly) and calls it. It is about 11 MB, so it
// is only downloaded on the first collection. It stays in memory while the tab is open.
import type { Target } from './target';

export interface Result { name: string; evidence: string; summary: string; hypotheses: string; observed: string[]; gaps: string[]; zip: Uint8Array }

export interface Failure { code: string; text: string; detail: string }

interface Collector { version: string; collect(request: string): Promise<Result> }

type Progress = (percent: number) => void;

// Rancher serves the files of the extension from the folder of this script.
const folder = typeof document === 'undefined' ? '' : ((document.currentScript as HTMLScriptElement | null)?.src || '').replace(/[^/]*$/, '');

let ready: Promise<Collector> | undefined;

function script(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const element = document.createElement('script');

    element.src = src;
    element.onload = () => resolve();
    element.onerror = () => reject(new Error(`cannot load ${ src }`));
    document.head.appendChild(element);
  });
}

async function start(progress: Progress): Promise<Collector> {
  const page = window as any;

  await script(`${ folder }wasm_exec.js`);

  const go = new page.Go();
  const response = await fetch(`${ folder }triagem.wasm.gz`);

  if (!response.ok || !response.body) {
    throw new Error(`triagem.wasm.gz: HTTP ${ response.status }`);
  }

  const total = Number(response.headers.get('Content-Length'));
  let got = 0;
  const count = new TransformStream<Uint8Array, Uint8Array>({
    transform(chunk, controller) {
      got += chunk.length;
      if (total > 0) {
        progress(Math.min(100, Math.round(got * 100 / total)));
      }
      controller.enqueue(chunk);
    }
  });
  const module = response.body.pipeThrough(count).pipeThrough(new DecompressionStream('gzip') as any);
  const { instance } = await WebAssembly.instantiateStreaming(new Response(module as any, { headers: { 'Content-Type': 'application/wasm' } }), go.importObject);

  // It only returns if the collector ends, which it does not do by itself. The next
  // collection then loads it again.
  go.run(instance).finally(() => {
    ready = undefined;
  });

  return page.triagemCollector;
}

export async function collect(cluster: { id: string; name: string }, target: Target, language: string, progress: Progress): Promise<Result> {
  if (!ready) {
    ready = start(progress);
    ready.catch(() => {
      ready = undefined; // the next click tries again
    });
  }

  let collector: Collector;

  try {
    collector = await ready;
  } catch (e) {
    throw { code: 'load', text: '', detail: String(e) } as Failure;
  }

  try {
    return await collector.collect(JSON.stringify({
      host:     `${ window.location.origin }/k8s/clusters/${ encodeURIComponent(cluster.id) }`,
      cluster:  cluster.name,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || '',
      language,
      ...target,
    }));
  } catch (e) {
    throw failure(e);
  }
}

// failure reads the error of the collector, a JSON text (web.Error in Go).
export function failure(e: unknown): Failure {
  try {
    const f = JSON.parse(String(e));

    if (typeof f.code === 'string') {
      return { code: f.code, text: f.text || '', detail: f.detail || '' };
    }
  } catch {}

  return { code: 'other', text: '', detail: String(e) };
}
