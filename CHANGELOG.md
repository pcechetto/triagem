# Changelog

Changes to the evidence package format (`evidence.json`, file names) and other user-visible changes. The package format is a contract: it only breaks with a new `schemaVersion`.

## Unreleased (planned v0.3.0)

### Breaking: evidence package schemaVersion 3

The machine contract is now in English. Human-readable text (`text`, `summary.md`, CLI messages) is still in Portuguese; localization comes in a later release.

**Files**

| v0.2.x (schema 2) | schema 3 |
|---|---|
| `resumo.md` | `summary.md` |
| `evidencias.json` | `evidence.json` |
| `bruto/` | `raw/` |
| `bruto/no.yaml` | `raw/node.yaml` |

`pods/<pod>/` and `raw/logs/` keep their names. The package directory name (`<UTC>_<kind>_<target>`) is unchanged.

**Stable codes.** Every item in `keyFacts[]`, `notes[]` and `gaps[]` has a `code` from a closed set (listed in `docs/evidencias.md`). Automation should match on `code` and the structured fields, never on `text`.

- `keyFacts[]` items: `code`, `category`, `object` (`Kind/name`), `container`, `condition`, `reason`, `text`, `at`.
- `notes[]` and `gaps[]` changed from strings to objects `{code, text}`.

**Enum values:** fact category `no` → `node`, `evento` → `event`; container state type `sem-status` → `unknown`.

**Keys**

| Schema 2 | Schema 3 |
|---|---|
| `tipo` (package) | `kind` |
| `alvo` | `target` |
| `coletadoEm` | `collectedAt` |
| `contexto` | `context` |
| `versaoCluster` | `clusterVersion` |
| `versaoCli` | `cliVersion` |
| `resolucao` {`entrada`, `resolvido`, `caminho`} | `resolution` {`input`, `resolved`, `steps`} |
| `parametros` {`tailLinhas`, `limiteBytesLog`, `linhasTrecho`, `maxPods`, `acesso`} | `parameters` {`tailLines`, `logByteLimit`, `excerptLines`, `maxPods`, `access`} |
| `notas` | `notes` |
| `fatosPrincipais` {`categoria`, `texto`, `quando`} | `keyFacts` {`code`, `category`, ..., `text`, `at`} |
| `no` (package) | `node` |
| `eventos` | `events` |
| `lacunas` | `gaps` |
| `arquivosBrutos` | `rawFiles` |
| `subpacotes` | `subpackages` |
| `nome` | `name` |
| `criadoEm` | `createdAt` |
| `condicoes` | `conditions` |
| `revisao` | `revision` |
| `imagens` | `images` |
| `desejadas` | `desired` |
| `prontas`, `prontos` | `ready` |
| `metricas` | `metrics` |
| `janela` | `window` |
| deployment: `estrategia`, `atualizadas`, `disponiveis`, `indisponiveis`, `criterioPods`, `podsSelecionados` | `strategy`, `updated`, `available`, `unavailable`, `podSelection`, `selectedPods` |
| replicaSet: `atual` | `current` |
| pod: `fase`, `no` | `phase`, `nodeName` |
| owner: `tipo`, `detalhe` | `kind`, `detail` |
| condition: `tipo`, `ultimaTransicao` | `type`, `lastTransition` |
| container: `imagem`, `imagemId`, `estado`, `ultimoTermino`, `obsLogs` | `image`, `imageId`, `state`, `lastTermination`, `logNote` |
| probe: `tipo`, `acao` | `type`, `action` |
| env: `nome`, `fonte` | `name`, `source` |
| state: `tipo`, `iniciadoEm`, `termino` | `type`, `startedAt`, `termination` |
| termination: `iniciadoEm`, `finalizadoEm` | `startedAt`, `finishedAt` |
| event: `objeto`, `tipo`, `origem`, `contagem`, `primeiro`, `ultimo` | `object`, `type`, `source`, `count`, `firstSeen`, `lastSeen` |
| log: `arquivo`, `linhas`, `trecho`, `erros`, `igualAoAnterior` | `file`, `lines`, `excerpt`, `errorLines`, `sameAsPrevious` |
| node: `capacidade`, `alocavel`, `alocacao`, `criterioPods`, `podsOmitidos`, `metricas` | `capacity`, `allocatable`, `allocation`, `podSelection`, `podsOmitted`, `metrics` |
| node info: `arquitetura` | `architecture` |
| allocation: `recurso`, `alocavel` | `resource`, `allocatable` |
| node pod: `fase`, `prontos`, `reasonRecente`, `requestMemoria` | `phase`, `ready`, `lastReason`, `memoryRequest` |
| node metrics: `uso` | `usage` |

Keys not listed (`schemaVersion`, `pod`, `deployment`, `logs`, `namespace`, `uid`, `reason`, `message`, `status`, `exitCode`, `restartCount`, `requests`, `limits`, `probes`, `env`, `owners`, `taints`, `qos`, ...) are unchanged.
