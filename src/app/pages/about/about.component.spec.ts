import { provideHttpClient, withXhr } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { I18nService } from '../../core/i18n/i18n.service';
import { ABOUT_CONTACT_EMAIL, ABOUT_SOURCE_URL, AboutComponent } from './about.component';

describe('About page', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render() {
    TestBed.configureTestingModule({ imports: [AboutComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(AboutComponent);
    f.detectChanges();
    return { f, el: f.nativeElement as HTMLElement };
  }

  it('names the sole developer, states independence and funding, and gives a contact', () => {
    const { el } = render();
    const text = el.textContent ?? '';
    expect(el.querySelector('h1')?.textContent).toContain('independent civic platform');
    expect(text).toContain('maintained solely by Santhosh Balaji S, an independent developer.');
    expect(text).toContain('There is no company, team or organisation behind it.');
    expect(text).toContain('Not a government website.');
    expect(text).toContain('Not aligned with any political party.');
    expect(text).toContain('self-funded by its developer');
    expect(text).toContain('the source will be disclosed on this page');
    const mail = el.querySelector(`a[href="mailto:${ABOUT_CONTACT_EMAIL}"]`);
    expect(mail?.textContent).toContain('contact@santhoshbalaji.cloud');
  });

  it('says the project is open source and links the public repository', () => {
    const { el } = render();
    expect(ABOUT_SOURCE_URL).toBe('https://github.com/santhoshbalaji/NammaTN');
    const section = el.querySelector('#about-source')?.closest('section');
    expect(section?.querySelector('h2')?.textContent).toContain('Open source project');
    expect(section?.textContent).toContain('AGPL-3.0');
    const links: [string, string][] = [
      ['https://github.com/santhoshbalaji/NammaTN', 'View the source code on GitHub'],
      ['https://github.com/santhoshbalaji/NammaTN/blob/main/CONTRIBUTING.md', 'How to contribute'],
      ['https://github.com/santhoshbalaji/NammaTN/security/advisories/new', 'Report a vulnerability'],
    ];
    for (const [href, text] of links) {
      const a = section?.querySelector(`a[href="${href}"]`);
      expect(a?.textContent).toContain(text);
      expect(a?.getAttribute('target')).toBe('_blank');
      expect(a?.getAttribute('rel')).toBe('noopener noreferrer');
    }
  });

  it('never mentions a party brand', () => {
    const { el } = render();
    const html = el.innerHTML.toLowerCase();
    expect(html).not.toContain('tvk');
  });

  it('keeps the name in place when shown in Tamil', async () => {
    TestBed.configureTestingModule({ imports: [AboutComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const i18n = TestBed.inject(I18nService);
    await i18n.loadTamil(); // the main Tamil dictionary is a lazy chunk
    if (i18n.lang() !== 'ta') i18n.toggle();
    const f = TestBed.createComponent(AboutComponent);
    f.detectChanges();
    const text = (f.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('சுயாதீன டெவலப்பரான Santhosh Balaji S மட்டுமே');
    expect(text).not.toContain('{name}');
    const sourceHeading = (f.nativeElement as HTMLElement).querySelector('#about-source')?.textContent ?? '';
    expect(sourceHeading).toContain('திறந்த மூலத் திட்டம்');
    expect(sourceHeading).not.toContain('ஆதாரத்தைத் திற');
    if (i18n.lang() !== 'en') i18n.toggle();
  });
});
