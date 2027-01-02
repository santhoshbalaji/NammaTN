import { holdServerBody } from './first-paint';

/** A page as nginx sends it: the server's text inside <app-root>. */
function page(inside: string): { root: HTMLElement; body: () => Element | null } {
  const root = document.createElement('app-root');
  root.innerHTML = inside;
  document.body.append(root);
  return { root, body: () => document.querySelector('.seo-body') };
}

describe('holdServerBody', () => {
  const scrollTo = window.scrollTo;
  afterEach(() => {
    document.querySelectorAll('app-root, .seo-body').forEach((e) => e.remove());
    vi.useRealTimers();
  });

  it('keeps the server text up until the app shows its own heading', async () => {
    const { root, body } = page('<div class="seo-body"><h1>Podanur</h1></div>');
    holdServerBody();
    expect(root.childElementCount).toBe(0); // Angular has nothing to empty
    expect(root.classList.contains('app-waiting')).toBe(true);

    root.innerHTML = '<h1 class="sr-only">Police station</h1>'; // still loading
    await Promise.resolve();
    expect(body()).not.toBeNull();

    root.innerHTML = '<h1>Podanur</h1>';
    await Promise.resolve();
    expect(body()).toBeNull();
    expect(root.classList.contains('app-waiting')).toBe(false);
  });

  it('waits for the figures when the page says so, not for the heading alone', async () => {
    const { root, body } = page('<div class="seo-body" data-until="app-tab ui-stat-tile">x</div>');
    holdServerBody();
    root.innerHTML = '<h1>Tamil Nadu budget</h1><app-tab></app-tab>';
    await Promise.resolve();
    expect(body()).not.toBeNull();

    root.querySelector('app-tab')!.innerHTML = '<ui-stat-tile></ui-stat-tile>';
    await Promise.resolve();
    expect(body()).toBeNull();
  });

  it('gives way to an error or "not found" box, and after the longest wait', async () => {
    for (const box of ['<div role="alert">Could not load</div>', '<div data-slot="empty">Not found</div>']) {
      const { root, body } = page('<div class="seo-body">x</div>');
      holdServerBody();
      root.innerHTML = box;
      await Promise.resolve();
      expect(body()).toBeNull();
      root.remove();
    }

    vi.useFakeTimers();
    const second = page('<div class="seo-body">x</div>');
    holdServerBody();
    vi.advanceTimersByTime(12_000);
    expect(second.body()).toBeNull();
  });

  it('keeps the reader’s place while it waits, and gives scrolling back', async () => {
    const { root } = page('<div class="seo-body">x</div>');
    holdServerBody();
    expect(window.scrollTo).not.toBe(scrollTo);
    root.innerHTML = '<h1>x</h1>';
    await Promise.resolve();
    expect(window.scrollTo).toBe(scrollTo);
  });

  it('does nothing on a page without server text', () => {
    const { root } = page('');
    holdServerBody();
    expect(root.classList.contains('app-waiting')).toBe(false);
  });
});
