import { h } from 'vue';
import type { Part } from './view';

// Parts shows a text with its `code` pieces. Vue writes each piece as text, never as HTML.
export function Parts(props: { parts: Part[] }) {
  return props.parts.map((p) => p.code ? h('code', p.text) : p.text);
}
Parts.props = ['parts'];
