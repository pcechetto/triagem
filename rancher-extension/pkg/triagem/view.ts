// Prepares evidence.json for the page. Everything here is text: the page never turns the
// names, events and logs of the cluster into HTML.

export interface Part { code: boolean; text: string }

export interface Finding {
  code: string;
  object: string;
  container?: string;
  text: string;
  evidence: { file: string; path?: string; value: string }[];
  nextSteps: string[];
  pods?: string[]; // the ones that share it, if more than one
  note?: string; // whose evidence and next steps these are
}

export interface Evidence {
  collectedAt: string;
  kind: string;
  target: string;
  resolution?: { resolved?: string; notCollected?: string[] };
  findings: Finding[];
}

// parts splits a text at the `code` marks of Markdown.
export function parts(text: string): Part[] {
  return text.split('`').map((t, i) => ({ code: i % 2 === 1, text: t })).filter((p) => p.text !== '');
}

export interface FindingView {
  code: string;
  title: string;
  text: Part[];
  note: Part[];
  evidence: { label: string; where: string; value: string }[];
  steps: Part[][]; // every step, in order, without its command
  terminal: Part[][]; // the steps that have a command, with it
}

// The rules write the command of a step at its end: "compare the use with the limit:
// `kubectl top pod x`", and sometimes more than one.
const COMMANDS = /(, e\.g\.|, por exemplo:|:)\s*`[^`]*`((,| and| e)\s*`[^`]*`)*$/;

// sentence starts the text with a capital letter and ends it with a period, as summary.md does.
export function sentence(text: string): string {
  if (!text) {
    return '';
  }

  return text[0].toUpperCase() + text.slice(1) + (text.endsWith('.') ? '' : '.');
}

export function findingView(f: Finding): FindingView {
  const object = f.pods?.length ? `${ f.pods.length } pods` : f.object; // the same word in both languages

  return {
    code:     f.code,
    title:    f.container ? `${ object } · ${ f.container }` : object,
    text:     parts(sentence(f.text)),
    note:     parts(f.note || ''),
    evidence: f.evidence.map((c) => ({
      label: label(c.file, c.path),
      where: [c.file, c.path].filter((x) => x).join(' '),
      value: c.value,
    })),
    steps:    f.nextSteps.map((s) => parts(sentence(s.replace(COMMANDS, '')))),
    terminal: f.nextSteps.filter((s) => COMMANDS.test(s)).map(parts),
  };
}

// label shortens a JSON pointer to its last names: /pod/containers/0/lastTermination/reason
// becomes lastTermination.reason. A line of a log has the name of the file: app.log L12.
function label(file: string, path = ''): string {
  if (!path.startsWith('/')) {
    return [file.split('/').pop(), path].filter((s) => s).join(' ');
  }

  return path.split('/').filter((s) => s && !/^\d+$/.test(s)).slice(-2).map((s) => s.replace(/~1/g, '/').replace(/~0/g, '~')).join('.');
}

export function title(e: Evidence): string {
  return e.resolution?.resolved || `${ e.kind } ${ e.target }`;
}
