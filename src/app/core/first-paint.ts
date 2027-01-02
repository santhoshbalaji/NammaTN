/**
 * The first seconds of a record page on a slow phone.
 *
 * The server writes the record's text inside `<app-root>` (backend
 * seo_body.go), so it is on the screen before any script runs. Angular would
 * empty it as soon as it starts, seconds before the page's own content is
 * there. `holdServerBody` moves it in front of `<app-root>` and takes it away
 * in the same frame the app's page appears, so the reader never sees a blank
 * screen in between.
 */

/** The app's page is there: its visible `<h1>`, or a "not found" / "could not load" box. */
const NOT_FOUND = '[role="alert"], [data-slot="empty"]';
const READY = `h1:not(.sr-only), ${NOT_FOUND}`;
/** Never keep the server's text longer than this, whatever happened to the app. */
const MAX_WAIT_MS = 12_000;

export function holdServerBody(doc: Document = document): void {
  const win = doc.defaultView;
  const root = doc.querySelector('app-root');
  const body = root?.querySelector(':scope > .seo-body');
  if (!win || !root || !body) return;

  root.before(body);
  root.classList.add('app-waiting');
  // The router scrolls to the top after its first navigation. The reader may
  // already be halfway down the officers, so that one call is skipped.
  const scrollTo = win.scrollTo;
  if (!win.location.hash) win.scrollTo = () => undefined;

  const done = () => {
    watcher.disconnect();
    win.clearTimeout(timer);
    win.scrollTo = scrollTo;
    body.remove();
    root.classList.remove('app-waiting');
  };
  // A hub's heading is there before its figures: such a page says what to wait for.
  const until = body.getAttribute('data-until');
  const ready = () => root.querySelector(until ? NOT_FOUND : READY) || (until && root.querySelector(until));
  const watcher = new MutationObserver(() => {
    if (ready()) done();
  });
  watcher.observe(root, { childList: true, subtree: true });
  const timer = win.setTimeout(done, MAX_WAIT_MS);
}

/**
 * The pages most visitors land on from a search, fetched while the app is still
 * starting instead of after it. Same `import()` as the route's own, so nothing
 * is downloaded twice.
 */
const budgetHub = () => import('../pages/budget/budget-hub.component');
const LANDING: readonly (readonly [RegExp, () => Promise<unknown>])[] = [
  [/^\/police\/stations\/\d+/, () => import('../pages/police/police-station-detail.component')],
  [/^\/police\/offices\/\d+/, () => import('../pages/police/police-office-detail.component')],
  [/^\/police\/structure\/./, () => import('../pages/police/police-structure-node.component')],
  [/^\/police\/stations$/, () => import('../pages/police/police-stations-list.component')],
  [/^\/energy\/substations\/\d+/, () => import('../pages/energy/substation-detail.component')],
  [/^\/hospitals$/, () => import('../pages/hospitals/hospitals-list.component')],
  [/^\/hospitals\/\d+/, () => import('../pages/hospitals/hospital-detail.component')],
  [/^\/budget\/demands\/\d+/, () => import('../pages/budget/budget-demand-detail.component')],
  [/^\/budget\/overview/, () => Promise.all([budgetHub(), import('../pages/budget/budget-overview.component')])],
  [/^\/budget\/spending/, () => Promise.all([budgetHub(), import('../pages/budget/budget-spending.component')])],
  [/^\/budget\/departments/, () => Promise.all([budgetHub(), import('../pages/budget/budget-departments.component')])],
  [/^\/budget\//, budgetHub],
];

export function warmLandingPage(path: string): void {
  // A failed download is the router's to handle when it asks for the page.
  LANDING.find(([re]) => re.test(path))?.[1]().catch(() => undefined);
}
