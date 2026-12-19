import { ChangeDetectionStrategy, Component, type Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { TA } from '../core/i18n/translations';
import { DisclaimerComponent } from '../pages/legal/disclaimer.component';
import { PrivacyComponent } from '../pages/legal/privacy.component';
import { TermsComponent } from '../pages/legal/terms.component';
import { FormPageComponent } from './layout/form-page.component';
import { LAYOUT_TA } from './layout/layout.i18n';
import { ProsePageComponent } from './layout/prose-page.component';
import { TocComponent, type TocItem } from './layout/toc.component';
import { PageHeaderComponent } from './page-header.component';

// Full-width pages: the form page and prose page layouts, the "On this page"
// list (static, prerender-safe), and the legal documents' section ids.

const TOC: TocItem[] = [{ id: 'one', label: 'One' }, { id: 'two', label: 'Two' }];

@Component({
  imports: [FormPageComponent, ProsePageComponent, PageHeaderComponent, TocComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-form-page id="fp">
      <ui-page-header class="fp-head" title="Form" />
      <div class="fp-body">
        <div class="fp-main"><form class="fp-card"><div class="fp-field" id="field">x</div></form></div>
        <aside class="fp-rail" id="fp-rail"><p>Context</p></aside>
      </div>
    </ui-form-page>
    <ui-prose-page id="pp">
      <ui-page-header class="pp-head" title="Prose" [level]="2" />
      <div class="pp-body">
        <div class="pp-main">
          <ui-toc class="pp-toc-narrow" id="toc-narrow" collapsible [items]="toc" />
          <section id="one">One</section><section id="two">Two</section>
        </div>
        <aside class="pp-rail"><ui-toc class="pp-toc" id="toc" [items]="toc" /></aside>
      </div>
    </ui-prose-page>
  `,
})
class HostComponent { readonly toc = TOC; }

describe('Full-width page patterns', () => {
  afterEach(() => TestBed.resetTestingModule());

  let detect = () => {};
  function render<T>(cmp: Type<T>) {
    TestBed.configureTestingModule({ imports: [cmp], providers: [provideRouter([])] });
    const f = TestBed.createComponent(cmp);
    f.detectChanges();
    detect = () => f.detectChanges();
    return f.nativeElement as HTMLElement;
  }

  it('form and prose pages carry their slot hosts with no centred cap', () => {
    const el = render(HostComponent);
    const fp = el.querySelector('#fp') as HTMLElement;
    const pp = el.querySelector('#pp') as HTMLElement;
    expect(fp.classList).toContain('ui-form-page');
    expect(pp.classList).toContain('ui-prose-page');
    expect(getComputedStyle(fp).maxWidth).toMatch(/^(none|)$/);
    expect(getComputedStyle(pp).maxWidth).toMatch(/^(none|)$/);
    expect(el.querySelector('#fp-rail')?.textContent).toContain('Context');
  });

  it('the TOC lists real in-page links in order', () => {
    const el = render(HostComponent);
    const links = [...el.querySelectorAll<HTMLAnchorElement>('#toc a')];
    expect(links.map((a) => a.textContent?.trim())).toEqual(['One', 'Two']);
    expect(links.map((a) => a.getAttribute('href'))).toEqual(['/#one', '/#two']);
    expect(el.querySelector('#toc nav')?.getAttribute('aria-labelledby')).toBeTruthy();
  });

  it('the narrow TOC is a collapsed disclosure that opens on its trigger', () => {
    const el = render(HostComponent);
    const trigger = el.querySelector<HTMLButtonElement>('#toc-narrow button');
    expect(trigger?.textContent).toContain('On this page');
    expect(trigger?.getAttribute('aria-expanded')).toBe('false');
    trigger!.click();
    detect();
    expect(trigger?.getAttribute('aria-expanded')).toBe('true');
  });

  it.each([
    ['Privacy', PrivacyComponent],
    ['Terms', TermsComponent],
    ['Disclaimer', DisclaimerComponent],
  ] as const)('%s: one h1, and every "On this page" entry points at a section', (_name, cmp) => {
    const el = render(cmp as Type<unknown>);
    expect(el.querySelectorAll('h1')).toHaveLength(1);
    const links = [...el.querySelectorAll<HTMLAnchorElement>('ui-toc.pp-toc a')];
    const sections = [...el.querySelectorAll('section.legal-section')];
    expect(links.length).toBe(sections.length);
    for (const a of links) {
      const id = a.getAttribute('href')!.split('#')[1];
      const target = el.querySelector(`[id="${id}"]`);
      expect(target?.classList).toContain('legal-section');
      expect(target?.querySelector('h2')?.textContent?.trim()).toBe(a.textContent?.trim());
    }
    // Both the documents rail and the phone tab row link the three documents.
    expect(el.querySelectorAll('.legal-doc')).toHaveLength(3);
    expect(el.querySelectorAll('.legal-tab')).toHaveLength(3);
  });

  it('the layout dictionary has a Tamil entry for every key and none duplicated in the main one', () => {
    for (const [en, ta] of Object.entries(LAYOUT_TA)) {
      expect(ta.trim(), en).not.toBe('');
      expect(TA[en], en).toBeUndefined();
    }
  });
});
