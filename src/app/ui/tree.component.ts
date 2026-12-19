import {
  ChangeDetectionStrategy, Component, Directive, ElementRef, TemplateRef, computed, contentChild, inject, input, linkedSignal,
} from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { LucideChevronRight } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { I18nService } from '../core/i18n/i18n.service';

/** One node of a `ui-tree`. `label` names the toggle for screen readers. */
export interface UiTreeNode<T = unknown> {
  id: string;
  label: string;
  data: T;
  children?: readonly UiTreeNode<T>[];
}

/** The row template: `<ng-template uiTreeRow let-node let-depth="depth">…</ng-template>`. */
@Directive({ selector: 'ng-template[uiTreeRow]' })
export class TreeRowDirective {
  readonly tpl = inject(TemplateRef);
}

let nextId = 0;

/** The tree's own Tamil strings (registered lazily, like the page dictionaries). */
const TREE_TA: Readonly<Record<string, string>> = { 'Expand': 'விரி', 'Collapse': 'சுருக்கு' };

/**
 * `ui-tree` — a disclosure tree (WAI-ARIA disclosure pattern, nested lists):
 * each branch row starts with a 44px toggle button (`aria-expanded`,
 * `aria-controls`) and the projected row content; leaves keep the same
 * indent. Rows are real list items, so links inside them stay ordinary tab
 * stops. Keyboard: Tab between toggles and links, Enter / Space toggles,
 * ArrowRight opens, ArrowLeft closes (or moves to the parent's toggle),
 * ArrowDown / ArrowUp move between visible toggles, Home / End jump to the
 * first / last. Indent guides are token hairlines; the indent shrinks on
 * phones so four levels fit at 390px.
 *
 *   <ui-tree [nodes]="tree()" [expanded]="['root', 'zone-north']" [ariaLabel]="i18n.t('Territorial structure')">
 *     <ng-template uiTreeRow let-node>{{ node.data.name }}</ng-template>
 *   </ui-tree>
 *
 * `expanded` seeds the open branches (re-seeded when it changes); call
 * `expandAll()` / `collapseAll()` from the host (e.g. panel actions).
 */
@Component({
  selector: 'ui-tree',
  imports: [NgTemplateOutlet, HlmButton, LucideChevronRight],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ng-template #level let-nodes let-depth="depth" let-groupId="groupId">
      <ul class="ui-tree-list" [attr.id]="groupId" role="list" [class.ui-tree-nested]="depth > 0">
        @for (n of nodes; track n.id) {
          <li class="ui-tree-item">
            <div class="ui-tree-row">
              @if (n.children?.length) {
                <button hlmBtn variant="ghost" size="icon" type="button" class="ui-tree-toggle"
                  [attr.aria-expanded]="isOpen(n.id)" [attr.aria-controls]="uid + '-' + n.id"
                  [attr.aria-label]="(isOpen(n.id) ? i18n.t('Collapse') : i18n.t('Expand')) + ': ' + n.label"
                  [attr.data-tree-id]="n.id" [attr.data-tree-parent]="parentOf().get(n.id) ?? null"
                  (click)="toggle(n.id)" (keydown)="onKey($event, n.id)">
                  <svg lucideChevronRight class="ui-tree-chev" aria-hidden="true"></svg>
                </button>
              } @else {
                <span class="ui-tree-leaf" aria-hidden="true"></span>
              }
              <div class="ui-tree-content">
                @if (row(); as r) { <ng-container [ngTemplateOutlet]="r.tpl" [ngTemplateOutletContext]="{ $implicit: n.data, node: n, depth }" /> }
              </div>
            </div>
            @if (n.children?.length && isOpen(n.id)) {
              <ng-container [ngTemplateOutlet]="level" [ngTemplateOutletContext]="{ $implicit: n.children, depth: depth + 1, groupId: uid + '-' + n.id }" />
            }
          </li>
        }
      </ul>
    </ng-template>
    <div class="ui-tree" role="group" [attr.aria-label]="ariaLabel() || null">
      <ng-container [ngTemplateOutlet]="level" [ngTemplateOutletContext]="{ $implicit: nodes(), depth: 0, groupId: null }" />
    </div>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ui-tree-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 2px; min-width: 0; }
    .ui-tree-nested {
      margin-left: 1.35rem; padding-left: var(--ds-space-xs); border-left: 1px solid var(--border-soft);
    }
    @media (max-width: 30rem) { .ui-tree-nested { margin-left: 0.85rem; padding-left: 0.25rem; } }
    .ui-tree-row { display: flex; align-items: flex-start; gap: var(--ds-space-2xs); min-width: 0; }
    .ui-tree-toggle { flex: 0 0 auto; width: 2.75rem; height: 2.75rem; color: var(--text-secondary); }
    .ui-tree-toggle:hover { color: var(--text-primary); }
    .ui-tree-chev { width: 1.1rem; height: 1.1rem; transition: transform 120ms ease; }
    .ui-tree-toggle[aria-expanded='true'] .ui-tree-chev { transform: rotate(90deg); }
    @media (prefers-reduced-motion: reduce) { .ui-tree-chev { transition: none; } }
    .ui-tree-leaf { flex: 0 0 auto; width: 2.75rem; min-height: 2.75rem; }
    @media (max-width: 30rem) { .ui-tree-leaf { width: 0.5rem; } }
    .ui-tree-content { flex: 1 1 auto; min-width: 0; padding: var(--ds-space-2xs) 0; }
  `],
})
export class TreeComponent<T = unknown> {
  protected readonly i18n = inject(I18nService);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly uid = `ui-tree-${nextId++}`;

  readonly nodes = input.required<readonly UiTreeNode<T>[]>();
  /** Ids of the branches open at first render (re-applied when it changes). */
  readonly expanded = input<readonly string[]>([]);
  readonly ariaLabel = input('');
  protected readonly row = contentChild(TreeRowDirective);

  private readonly open = linkedSignal(() => new Set(this.expanded()));

  constructor() {
    this.i18n.extend(TREE_TA);
  }

  /** child id → parent id, for ArrowLeft to the parent toggle. */
  protected readonly parentOf = computed(() => {
    const m = new Map<string, string>();
    const walk = (ns: readonly UiTreeNode<T>[], parent: string | null) => {
      for (const n of ns) {
        if (parent) m.set(n.id, parent);
        if (n.children?.length) walk(n.children, n.id);
      }
    };
    walk(this.nodes(), null);
    return m;
  });

  isOpen(id: string): boolean {
    return this.open().has(id);
  }

  toggle(id: string, force?: boolean): void {
    this.open.update((s) => {
      const next = new Set(s);
      const want = force ?? !next.has(id);
      if (want) next.add(id);
      else next.delete(id);
      return next;
    });
  }

  expandAll(): void {
    const ids: string[] = [];
    const walk = (ns: readonly UiTreeNode<T>[]) => ns.forEach((n) => { if (n.children?.length) { ids.push(n.id); walk(n.children); } });
    walk(this.nodes());
    this.open.set(new Set(ids));
  }

  collapseAll(): void {
    this.open.set(new Set());
  }

  protected onKey(e: KeyboardEvent, id: string): void {
    const toggles = (): HTMLButtonElement[] => Array.from(this.host.nativeElement.querySelectorAll<HTMLButtonElement>('.ui-tree-toggle'));
    const focus = (el: HTMLElement | undefined) => { if (el) { e.preventDefault(); el.focus(); } };
    switch (e.key) {
      case 'ArrowRight':
        e.preventDefault();
        if (!this.isOpen(id)) this.toggle(id, true);
        break;
      case 'ArrowLeft':
        if (this.isOpen(id)) {
          e.preventDefault();
          this.toggle(id, false);
        } else {
          const parent = this.parentOf().get(id);
          focus(toggles().find((b) => b.dataset['treeId'] === parent));
        }
        break;
      case 'ArrowDown':
      case 'ArrowUp': {
        const all = toggles();
        const i = all.findIndex((b) => b.dataset['treeId'] === id);
        focus(all[e.key === 'ArrowDown' ? i + 1 : i - 1]);
        break;
      }
      case 'Home':
        focus(toggles()[0]);
        break;
      case 'End':
        focus(toggles().at(-1));
        break;
    }
  }
}
