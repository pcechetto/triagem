<script lang="ts">
import { defineComponent } from 'vue';
import { collect, Failure, Result } from './collector';
import { Parts } from './parts';
import { fromQuery, Target, written } from './target';
import { language, texts } from './text';
import { Evidence, findingView, parts, sentence, title } from './view';

export default defineComponent({
  name: 'Triagem',

  components: { Parts },

  data() {
    return {
      t:       texts(navigator.language),
      input:   '',
      stage:   '' as '' | 'downloading' | 'reading',
      percent: 0,
      result:  null as Result | null,
      failure: null as Failure | null,
      copied:  '' as '' | 'copied' | 'copyFailed',
      run:     0, // the last collection asked for: the answer of an older one is dropped
    };
  },

  computed: {
    evidence(): Evidence | null {
      return this.result ? JSON.parse(this.result.evidence) : null;
    },

    title(): string {
      return this.evidence ? title(this.evidence) : '';
    },

    observed(): ReturnType<typeof parts>[] {
      return (this.result?.observed || []).map(parts);
    },

    findings(): ReturnType<typeof findingView>[] {
      return (this.result ? JSON.parse(this.result.hypotheses) : []).map(findingView);
    },

    collectedAt(): string {
      return this.evidence ? new Date(this.evidence.collectedAt).toLocaleString(navigator.language) : '';
    },

    loginAddress(): string {
      return this.$router.resolve({ name: 'auth-login' }).href;
    },
  },

  watch: {
    // The action of a pod, the button of this page and the Back button all change the address.
    '$route.query': {
      immediate: true,
      handler(query: Record<string, unknown>) {
        const target = fromQuery(query);

        if (target) {
          this.input = written(target);
          this.collect(target);
        } else {
          this.run++;
          this.input = '';
          this.stage = '';
          this.clear();
        }
      },
    },
  },

  methods: {
    sentence,

    submit() {
      const target = this.input.trim();

      if (!target || this.stage) {
        return;
      }
      const current = fromQuery(this.$route.query);

      // The same target again does not change the address, which also has its kind.
      if (current && written(current) === target) {
        this.collect(current);
      } else {
        this.$router.push({ query: { target } });
      }
    },

    clear() {
      this.result = null;
      this.failure = null;
      this.copied = '';
    },

    async collect(target: Target) {
      const run = ++this.run;
      const id = this.$route.params.cluster as string;
      const name = this.$store.getters['currentCluster']?.nameDisplay || id;

      this.clear();
      this.percent = 0;
      this.stage = 'reading';
      try {
        const result = await collect({ id, name }, target, language(navigator.language), (percent) => {
          if (run === this.run) {
            this.percent = percent;
            this.stage = percent < 100 ? 'downloading' : 'reading';
          }
        });

        if (run === this.run) {
          this.result = result;
        }
      } catch (e) {
        if (run === this.run) {
          this.failure = e as Failure;
        }
      } finally {
        if (run === this.run) {
          this.stage = '';
        }
      }
    },

    explain(failure: Failure): string {
      return failure.text || (failure.code === 'load' ? this.t.loadFailed : this.t.failedOther);
    },

    download() {
      const link = document.createElement('a');

      link.href = URL.createObjectURL(new Blob([this.result!.zip as any], { type: 'application/zip' }));
      link.download = `${ this.result!.name }.zip`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 1000);
    },

    async copy() {
      try {
        await navigator.clipboard.writeText(this.result!.summary);
        this.copied = 'copied';
      } catch {
        this.copied = 'copyFailed';
      }
    },
  },
});
</script>

<template>
  <div class="triagem">
    <h1>{{ t.action }}</h1>
    <p class="intro">
      {{ t.intro }}
    </p>

    <form
      class="ask"
      @submit.prevent="submit"
    >
      <label for="triagem-target">{{ t.field }}</label>
      <div class="line">
        <input
          id="triagem-target"
          v-model="input"
          type="text"
          autocomplete="off"
          spellcheck="false"
          aria-describedby="triagem-help"
          data-testid="triagem-target"
        >
        <button
          type="submit"
          class="btn role-primary"
          :disabled="!!stage || !input.trim()"
          data-testid="triagem-collect"
        >
          {{ t.collect }}
        </button>
      </div>
      <p
        id="triagem-help"
        class="text-muted"
      >
        {{ t.help }}
      </p>
    </form>

    <p
      v-if="stage"
      role="status"
      data-testid="triagem-progress"
    >
      <i class="icon icon-spinner icon-spin" />
      {{ stage === 'downloading' ? `${ t.downloading } ${ percent }%` : t.reading }}
    </p>

    <div
      v-if="failure"
      data-testid="triagem-failure"
      :data-code="failure.code"
    >
      <div
        class="note error"
        role="alert"
      >
        <strong>{{ t.failed }}</strong>
        <p>{{ explain(failure) }}</p>
        <a
          v-if="failure.code === 'session'"
          :href="loginAddress"
        >{{ t.login }}</a>
      </div>
      <details>
        <summary>{{ t.detail }}</summary>
        <pre>{{ failure.detail }}</pre>
      </details>
    </div>

    <div
      v-if="evidence && result"
      data-testid="triagem-result"
    >
      <div class="top">
        <h2>{{ title }}</h2>
        <div class="buttons">
          <button
            type="button"
            class="btn role-primary"
            data-testid="triagem-download"
            @click="download"
          >
            {{ t.download }}
          </button>
          <button
            type="button"
            class="btn role-secondary"
            data-testid="triagem-copy"
            @click="copy"
          >
            {{ copied === 'copied' ? t.copied : t.copy }}
          </button>
        </div>
        <p
          class="text-muted"
          role="status"
        >
          {{ copied === 'copyFailed' ? t.copyFailed : t.care }}
        </p>
      </div>

      <p
        v-for="other in evidence.resolution?.notCollected || []"
        :key="other"
        class="note"
      >
        {{ other }} {{ t.other }}
      </p>

      <section>
        <h3>{{ t.observed }} <small class="text-muted">({{ collectedAt }})</small></h3>
        <ul data-testid="triagem-observed">
          <li
            v-for="(line, i) in observed"
            :key="i"
          >
            <Parts :parts="line" />
          </li>
        </ul>
        <p
          v-if="!findings.length"
          class="no-rule"
          data-testid="triagem-no-rule"
        >
          {{ t.none }}
        </p>
      </section>

      <section v-if="findings.length">
        <h3>{{ t.hypotheses }}</h3>
        <p class="text-muted">
          {{ t.hypothesesIs }}
        </p>
        <article
          v-for="(f, i) in findings"
          :key="i"
          class="finding"
          data-testid="triagem-finding"
          :data-code="f.code"
        >
          <h4>{{ f.title }} <small class="text-muted">{{ f.code }}</small></h4>
          <p class="hypothesis">
            <Parts :parts="f.text" />
          </p>
          <p
            v-if="f.note.length"
            class="text-muted"
            data-testid="triagem-note"
          >
            <Parts :parts="f.note" />
          </p>

          <template v-if="f.steps.length">
            <h5>{{ t.steps }}</h5>
            <ul>
              <li
                v-for="(s, j) in f.steps"
                :key="j"
              >
                <Parts :parts="s" />
              </li>
            </ul>
          </template>

          <h5>{{ t.evidence }}</h5>
          <ul class="evidence">
            <li
              v-for="(c, j) in f.evidence"
              :key="j"
              :title="c.where"
            >
              {{ c.label }}: <code>{{ c.value }}</code>
            </li>
          </ul>

          <details v-if="f.terminal.length">
            <summary>{{ t.terminal }}</summary>
            <ul>
              <li
                v-for="(s, j) in f.terminal"
                :key="j"
              >
                <Parts :parts="s" />
              </li>
            </ul>
          </details>
        </article>
      </section>

      <section v-if="result.gaps.length">
        <h3>{{ t.gaps }}</h3>
        <ul data-testid="triagem-gaps">
          <li
            v-for="(g, i) in result.gaps"
            :key="i"
          >
            {{ sentence(g) }}
          </li>
        </ul>
      </section>

      <details data-testid="triagem-summary">
        <summary>{{ t.summary }}</summary>
        <pre>{{ result.summary }}</pre>
      </details>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.triagem {
  max-width: 1000px;

  .intro { margin: 5px 0 20px; }

  .ask {
    margin-bottom: 20px;

    label { font-weight: bold; }

    .line {
      display: flex;
      gap: 10px;
      margin: 5px 0;
    }

    input { flex: 1; }
  }

  .top { margin: 10px 0 20px; }

  .buttons {
    display: flex;
    gap: 10px;
    margin: 10px 0;
  }

  section { margin-bottom: 25px; }

  .note, .finding {
    border: 1px solid var(--border);
    border-left: 4px solid var(--info);
    border-radius: var(--border-radius);
    margin: 10px 0;
    padding: 15px;
  }

  .finding { border-left-color: var(--warning); }

  .error { border-left-color: var(--error); }

  .hypothesis { font-size: 16px; }

  .no-rule { margin-top: 10px; }

  h5 { margin: 12px 0 4px; }

  ul { margin: 0; padding-left: 20px; }

  li { margin: 4px 0; }

  code {
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }

  pre {
    max-height: 500px;
    overflow: auto;
    white-space: pre-wrap;
  }

  summary {
    cursor: pointer;
    margin: 10px 0;
  }
}
</style>
