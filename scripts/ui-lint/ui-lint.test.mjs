// node --test scripts/ui-lint/ — unit tests for the strict ui-lint gate.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { scan, verdict } from './ui-lint.mjs';

const rules = (text) => scan(text).map((h) => h.rule).sort();

test('raw native widgets count; spartan-directive ones do not', () => {
  assert.deepEqual(rules('<button (click)="go()">Go</button>'), ['raw-button']);
  assert.deepEqual(rules('<button hlmBtn variant="outline">Go</button>'), []);
  assert.deepEqual(rules('<button hlmToggleGroupItem value="a">A</button>'), []);
  assert.deepEqual(rules('<button uiBtn variant="ghost" size="icon">x</button><a uiBtn href="/">x</a>'), []);
  assert.deepEqual(rules('<input [(ngModel)]="q" /><input hlmInput />'), ['raw-input']);
  assert.deepEqual(rules('<select hlmSelect></select><select></select>'), ['raw-select']);
  assert.deepEqual(rules('<textarea></textarea><table hlmTable></table><table></table>'), ['raw-table', 'raw-textarea']);
  // a '>' inside a quoted binding does not end the tag early
  assert.deepEqual(rules('<button (click)="a > b && go()" hlmBtn>x</button>'), []);
});

test('hex literals, native dialogs and inline styles', () => {
  assert.deepEqual(rules('color: #a00000; background: var(--x);'), ['hex']);
  assert.deepEqual(rules('<a href="#main">skip</a> &#123;'), []);
  assert.deepEqual(rules('if (!confirm(msg)) return; window.alert("x");'), ['native-dialog', 'native-dialog']);
  assert.deepEqual(rules('this.confirm.ask({}); confirmLabel(); dialog.prompt(1);'), []);
  assert.deepEqual(rules('  confirm(): void {'), []);
  assert.deepEqual(rules('<div style="color: red"></div><div [style.width]="w"></div>'), ['inline-style']);
});

test('strict: any violation fails, none passes', () => {
  assert.equal(verdict({}), 0);
  assert.equal(verdict({ 'a.ts': { hex: 1 } }), 1);
});
