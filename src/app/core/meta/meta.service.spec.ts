import { DOCUMENT } from '@angular/common';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { MetaService } from './meta.service';

@Component({ template: '' })
class Blank {}

/**
 * nginx SSI-injects a per-URL head fragment into the client-render shell
 * (backend/internal/handler/seo_meta.go). After the app boots, MetaService must
 * UPDATE those very tags — never add a second canonical, description or
 * hreflang set next to them.
 */
const SERVER_FRAGMENT =
  '<title>Server title · NammaTN</title>' +
  '<meta name="description" content="Server description">' +
  '<link rel="canonical" href="https://nammatn.in/hospitals/1">' +
  '<link rel="alternate" hreflang="en" href="https://nammatn.in/hospitals/1">' +
  '<link rel="alternate" hreflang="ta" href="https://nammatn.in/hospitals/1?lang=ta">' +
  '<link rel="alternate" hreflang="x-default" href="https://nammatn.in/hospitals/1">' +
  '<meta property="og:title" content="Server title · NammaTN">' +
  '<meta property="og:description" content="Server description">' +
  '<meta property="og:url" content="https://nammatn.in/hospitals/1">' +
  '<meta name="twitter:title" content="Server title · NammaTN">' +
  '<meta name="twitter:description" content="Server description">';

const clearHead = (d: Document) =>
  d.head
    .querySelectorAll('title, meta[name], meta[property], link[rel="canonical"], link[rel="alternate"]')
    .forEach((el) => el.remove());

describe('MetaService over a server-injected head', () => {
  let doc: Document;
  let injected: Element[];

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    });
    doc = TestBed.inject(DOCUMENT);
    // The unit-test runner is non-isolated: an earlier spec file in the same
    // worker can leave a <title>/meta behind. Start from a clean head.
    clearHead(doc);
    const tpl = doc.createElement('template');
    tpl.innerHTML = SERVER_FRAGMENT;
    injected = [...tpl.content.children];
    doc.head.append(...injected);
  });

  afterEach(() => clearHead(doc));

  const count = (sel: string) => doc.head.querySelectorAll(sel).length;

  it('updates the injected tags in place instead of duplicating them', () => {
    const meta = TestBed.inject(MetaService);
    meta.set({ title: 'Client title', description: 'Client description', url: '/hospitals/2' });

    expect(count('title')).toBe(1);
    expect(doc.title).toBe('Client title · NammaTN');
    expect(count('meta[name="description"]')).toBe(1);
    expect(doc.head.querySelector('meta[name="description"]')?.getAttribute('content')).toBe('Client description');
    expect(count('link[rel="canonical"]')).toBe(1);
    expect(doc.head.querySelector('link[rel="canonical"]')?.getAttribute('href')).toBe('https://nammatn.in/hospitals/2');
    expect(count('link[rel="alternate"][hreflang]')).toBe(3);
    expect(doc.head.querySelector('link[hreflang="ta"]')?.getAttribute('href')).toBe('https://nammatn.in/hospitals/2?lang=ta');
    for (const sel of ['og:title', 'og:description', 'og:url']) expect(count(`meta[property="${sel}"]`)).toBe(1);
    for (const sel of ['twitter:title', 'twitter:description']) expect(count(`meta[name="${sel}"]`)).toBe(1);
  });

  it('a route\'s data.description becomes the page description on navigation', async () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([
          { path: 'water-resources', component: Blank, data: { description: 'Reservoirs and tanks.' } },
          { path: 'plain', component: Blank },
        ]),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    TestBed.inject(MetaService);
    const router = TestBed.inject(Router);
    const desc = () => doc.head.querySelector('meta[name="description"]')?.getAttribute('content');
    await router.navigateByUrl('/water-resources');
    expect(desc()).toBe('Reservoirs and tanks.');
    expect(doc.head.querySelector('meta[property="og:description"]')?.getAttribute('content')).toBe('Reservoirs and tanks.');
    await router.navigateByUrl('/plain');
    expect(desc()).toBe('NammaTN — report civic issues and track government progress across Tamil Nadu.');
  });

  it('noindex drops the injected hreflang set and keeps a single robots tag', () => {
    const meta = TestBed.inject(MetaService);
    meta.noindex();
    meta.noindex();
    expect(count('meta[name="robots"]')).toBe(1);
    expect(count('link[rel="alternate"][hreflang]')).toBe(0);
  });

  it('keeps server-written structured data for the first page only', async () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([{ path: 'a', component: Blank }, { path: 'b', component: Blank }]),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    const meta = TestBed.inject(MetaService);
    const router = TestBed.inject(Router);
    const scripts = () => [...doc.head.querySelectorAll('script#seo-ld')];
    const fromServer = doc.createElement('script');
    fromServer.id = 'seo-ld';
    fromServer.setAttribute('type', 'application/ld+json');
    fromServer.textContent = '{"a":1}';
    doc.head.appendChild(fromServer);

    await router.navigateByUrl('/a');
    expect(scripts()).toEqual([fromServer]);

    // The page sets its own into the same element.
    meta.setJsonLd({ headline: '</script><!--#' });
    expect(scripts()).toEqual([fromServer]);
    expect(fromServer.textContent).not.toContain('<');
    expect(JSON.parse(fromServer.textContent!)).toEqual({ headline: '</script><!--#' });

    await router.navigateByUrl('/b');
    expect(scripts()).toEqual([]);

    meta.setJsonLd({ b: 2 });
    expect(scripts().length).toBe(1);
    meta.noindex();
    expect(scripts()).toEqual([]);
  });
});
