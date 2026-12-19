import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { HlmButton } from '@spartan-ng/helm/button';
import { NoticeComponent } from './notice.component';

// Step 3b: a call to action in a notice goes in the [actions] slot — outside
// helm's alert description, which underlines/recolours every link inside it
// (the home "Go to portal" CTA rendered crimson-on-crimson).

@Component({
  imports: [NoticeComponent, HlmButton],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-notice id="cta" tone="brand">Copy <a id="txt" href="/x">text</a> <a id="btn" actions hlmBtn href="/y">Go</a></ui-notice>
    <ui-notice id="plain">Just copy</ui-notice>
  `,
})
class Host {}

afterEach(() => TestBed.resetTestingModule());

describe('ui-notice [actions]', () => {
  it('projects the CTA outside the alert description; text links stay inside', () => {
    const f = TestBed.createComponent(Host);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#cta .ui-nt-actions #btn')).not.toBeNull();
    expect(el.querySelector('#cta .ui-nt-text #btn')).toBeNull();
    expect(el.querySelector('#cta .ui-nt-text #txt')).not.toBeNull();
    expect(el.querySelector('#plain .ui-nt-actions')!.children.length).toBe(0);
  });
});
