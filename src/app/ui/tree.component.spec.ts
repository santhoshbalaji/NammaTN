import { ChangeDetectionStrategy, Component, viewChild } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { TreeComponent, TreeRowDirective, type UiTreeNode } from './tree.component';

const NODES: UiTreeNode<string>[] = [
  { id: 'hq', label: 'HQ', data: 'HQ', children: [
    { id: 'z1', label: 'Zone 1', data: 'Zone 1', children: [{ id: 'r1', label: 'Range 1', data: 'Range 1' }] },
    { id: 'z2', label: 'Zone 2', data: 'Zone 2' },
  ] },
];

@Component({
  imports: [TreeComponent, TreeRowDirective],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<ui-tree [nodes]="nodes" [expanded]="['hq']" ariaLabel="Org"><ng-template uiTreeRow let-d><span class="row">{{ d }}</span></ng-template></ui-tree>`,
})
class Host {
  nodes = NODES;
  tree = viewChild.required(TreeComponent);
}

afterEach(() => TestBed.resetTestingModule());

const rows = (el: HTMLElement) => [...el.querySelectorAll('.row')].map((r) => r.textContent);

describe('ui-tree', () => {
  it('renders the seeded branches, toggles with aria-expanded and supports expand/collapse all', async () => {
    const f = TestBed.createComponent(Host);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(rows(el)).toEqual(['HQ', 'Zone 1', 'Zone 2']);
    const toggles = () => [...el.querySelectorAll<HTMLButtonElement>('.ui-tree-toggle')];
    // Leaves (Zone 2) get no toggle; branches do, labelled for screen readers.
    expect(toggles().length).toBe(2);
    expect(toggles()[0].getAttribute('aria-expanded')).toBe('true');
    expect(toggles()[1].getAttribute('aria-label')).toContain('Zone 1');

    toggles()[1].click();
    f.detectChanges();
    expect(rows(el)).toEqual(['HQ', 'Zone 1', 'Range 1', 'Zone 2']);
    expect(toggles()[1].getAttribute('aria-expanded')).toBe('true');

    // ArrowLeft closes an open branch.
    toggles()[1].dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }));
    f.detectChanges();
    expect(rows(el)).toEqual(['HQ', 'Zone 1', 'Zone 2']);

    f.componentInstance.tree().collapseAll();
    f.detectChanges();
    expect(rows(el)).toEqual(['HQ']);
    f.componentInstance.tree().expandAll();
    f.detectChanges();
    expect(rows(el)).toEqual(['HQ', 'Zone 1', 'Range 1', 'Zone 2']);
  });
});
