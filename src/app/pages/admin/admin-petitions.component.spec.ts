import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Petition, PetitionLink, PetitionPage } from '../../core/api/generated/models';
import { LINK_LABEL_KEYS, mentionsMoney, officialSourceUrl } from '../makkal-arangam/petition-links';
import { PETITIONS_TA } from '../makkal-arangam/petitions.i18n';
import { ADMIN_TA } from './admin.i18n';
import { ConfirmService, type ConfirmOptions } from '../../ui/confirm.service';
import { ToastService } from '../../ui/toast.service';
import { AdminPetitionsComponent, validSourceUrl } from './admin-petitions.component';

const petition = (over: Partial<Petition> = {}): Petition => ({
  id: 9,
  title: 'Repair the bus stand roof',
  body: 'The roof leaks.',
  statewide: false,
  districtId: 4,
  districtName: 'Villupuram',
  departmentSlug: 'highways',
  departmentName: 'Highways',
  area: 'Old town',
  authorFirstName: 'Kavitha',
  authorName: 'Kavitha · Villupuram',
  signatureCount: 3,
  signed: false,
  mine: false,
  displayStatus: 'gathering',
  indexable: false,
  createdAt: '2026-12-01T05:00:00Z',
  updatedAt: '2026-12-01T05:00:00Z',
  openFlags: 0,
  ...over,
});

const page = (items: Petition[], total = items.length, n = 1): PetitionPage => ({
  items, total, page: n, pageSize: 12, summary: { petitions: total, signatures: 0, responseRequested: 0, replied: 0 },
});

describe('admin petitions', () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
    TestBed.resetTestingModule();
  });

  function setup(items: Petition[] = [petition()]) {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const asked: ConfirmOptions[] = [];
    vi.spyOn(TestBed.inject(ConfirmService), 'ask').mockImplementation((o) => {
      asked.push(o);
      return Promise.resolve(true);
    });
    const toast = vi.spyOn(TestBed.inject(ToastService), 'success');
    const f = TestBed.createComponent(AdminPetitionsComponent);
    const http = TestBed.inject(HttpTestingController);
    f.detectChanges();
    const listRequest = () => {
      TestBed.tick();
      return http.expectOne((r) => r.url.endsWith('/admin/petitions'));
    };
    const first = listRequest();
    first.flush(page(items));
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    return { f, http, c: f.componentInstance, el, asked, toast, first, listRequest, text: () => el.textContent ?? '' };
  }

  it('lists petitions newest first, server-paged', () => {
    const { first, el, text } = setup([petition({ openFlags: 2 })]);
    expect(first.request.params.get('page')).toBe('1');
    expect(first.request.params.get('pageSize')).toBe('12');
    expect(first.request.params.get('sort')).toBe('new');
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(text()).toContain('Repair the bus stand roof');
    expect(text()).toContain('Collecting signatures');
    expect(text()).toContain('2 flags');
    expect(text()).toContain('Highways');
    expect(el.querySelector('button[aria-label="Actions for petition #9"]')).not.toBeNull();
  });

  it('filters by the chosen view', () => {
    const { c, listRequest } = setup();
    for (const [view, key, value] of [
      ['held', 'held', 'true'],
      ['links', 'links', 'true'],
      ['needs', 'status', 'response_requested'],
      ['flagged', 'flagged', 'true'],
      ['hidden', 'status', 'hidden'],
      ['merged', 'status', 'merged'],
      ['unplaced', 'unplaced', 'true'],
    ]) {
      c.pickView(view);
      const req = listRequest();
      expect(req.request.params.get(key)).toBe(value);
      req.flush(page([]));
    }
  });

  it('keeps the rows when the current chip is picked again', () => {
    const { f, c, http, text } = setup();
    c.pickView('all');
    f.detectChanges();
    http.expectNone((r) => r.url.endsWith('/admin/petitions'));
    expect(text()).toContain('Repair the bus stand roof');
  });

  it('hides with the chosen reason, after telling the admin the author is told', async () => {
    const { c, http, asked, listRequest } = setup();
    c.open('hide', petition());
    c.reason.set('personal_request');
    await c.submitHide();
    expect(asked[0].message).toContain('Repair the bus stand roof');
    expect(asked[0].message).toContain('The author will be told');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9/visibility'));
    expect(req.request.method).toBe('PUT');
    expect(req.request.body).toEqual({ visibility: 'hidden', reason: 'personal_request' });
    req.flush(petition({ displayStatus: 'hidden' }));
    expect(c.dialog()).toBeNull();
    listRequest().flush(page([]));
  });

  it('publishes a hidden petition again without asking', async () => {
    const { c, http, asked, listRequest } = setup();
    await c.publishAgain(petition({ displayStatus: 'hidden' }));
    expect(asked.length).toBe(0);
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9/visibility'));
    expect(req.request.body).toEqual({ visibility: 'published' });
    req.flush(petition());
    listRequest().flush(page([petition()]));
  });

  it('undoes a merge and shows both restored counts', async () => {
    const merged = petition({ id: 34, displayStatus: 'merged', mergedIntoId: 9, signatureCount: 1 });
    const { f, c, http, asked, toast, listRequest, text } = setup([merged]);
    expect(text()).toContain('Merged into #9');
    await c.publishAgain(merged);
    expect(asked[0].message).toContain('Repair the bus stand roof');
    expect(asked[0].message).toContain('The author will be told');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/34/visibility'));
    expect(req.request.body).toEqual({ visibility: 'published' });
    req.flush(petition({ id: 34, signatureCount: 1 }));
    http.expectOne((r) => r.url.endsWith('/petitions/9')).flush(petition({ signatureCount: 2 }));
    expect(toast).toHaveBeenCalledWith('#34 is public again with 1 signatures. #9 now has 2 signatures.');
    listRequest().flush(page([petition({ id: 34, signatureCount: 1 }), petition({ signatureCount: 2 })]));
    f.detectChanges();
    expect(text()).toContain('1 signature ·');
    expect(text()).toContain('2 signatures ·');
  });

  it('searches public petitions and merges into the picked one', async () => {
    const target = petition({ id: 12, title: 'Fix the bus stand' });
    const { c, http, asked, listRequest } = setup();
    vi.useFakeTimers();
    c.open('merge', petition());
    vi.advanceTimersByTime(0);
    // The source itself is never offered.
    http.expectOne((r) => r.url.endsWith('/petitions') && !r.url.includes('/admin/')).flush(page([petition(), target]));
    expect(c.mergeOptions()).toEqual([{ value: '#12 · Fix the bus stand' }]);
    c.onMergeText('bus');
    vi.advanceTimersByTime(250);
    const search = http.expectOne((r) => r.url.endsWith('/petitions') && r.params.get('q') === 'bus');
    search.flush(page([target]));
    expect(c.mergeTarget()).toBeNull();
    c.onMergeText('#12 · Fix the bus stand');
    vi.advanceTimersByTime(250);
    http.expectNone((r) => r.url.endsWith('/petitions'));
    expect(c.mergeTarget()?.id).toBe(12);
    vi.useRealTimers();
    await c.submitMerge();
    expect(asked[0].message).toContain('Repair the bus stand roof');
    expect(asked[0].message).toContain('Fix the bus stand');
    expect(asked[0].message).toContain('will be told');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9/merge'));
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ intoId: 12 });
    req.flush(target);
    listRequest().flush(page([target]));
  });

  it('moves a place problem to a report, sending only what the admin changed', async () => {
    const { f, c, http, asked, toast, listRequest, text } = setup();
    c.open('move', petition());
    // Defaults come from the petition; a category must be chosen.
    expect(c.moveDistrict()).toBe('4');
    expect(c.moveLocation()).toBe('Old town');
    expect(c.moveTitle()).toBe('Repair the bus stand roof');
    expect(c.moveValid()).toBe(false);
    c.moveCategory.set('roads-potholes');
    expect(c.moveValid()).toBe(true);
    await c.submitMove();
    expect(asked[0].message).toContain('Repair the bus stand roof');
    expect(asked[0].message).toContain('The author will be told');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9/move-to-report'));
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ categorySlug: 'roads-potholes', districtId: 4 });
    req.flush({ petitionId: 9, issueId: 501 });
    expect(c.dialog()).toBeNull();
    expect(toast).toHaveBeenCalledWith('Moved. Report #501 was created and the author is being told.');
    listRequest().flush(page([petition({ displayStatus: 'hidden', hiddenReason: 'place_problem', movedIssueId: 501 })]));
    f.detectChanges();
    expect(text()).toContain('Moved to report #501');

    // Edited fields are sent; without a district or a place it cannot be sent.
    c.open('move', petition({ id: 10 }));
    c.moveCategory.set('streetlights');
    c.moveTitle.set('Streetlight out at the bus stand');
    c.moveLocation.set('Bus stand, east gate');
    await c.submitMove();
    const second = http.expectOne((r) => r.url.endsWith('/admin/petitions/10/move-to-report'));
    expect(second.request.body).toEqual({
      categorySlug: 'streetlights', districtId: 4, locationText: 'Bus stand, east gate', title: 'Streetlight out at the bus stand',
    });
    second.flush({ petitionId: 10, issueId: 502 });
    listRequest().flush(page([]));
    c.open('move', petition({ districtId: null, area: '' }));
    c.moveCategory.set('streetlights');
    expect(c.moveValid()).toBe(false);
  });

  it('sends only the place fields that changed', async () => {
    const { c, http, asked, listRequest } = setup();
    c.open('place', petition());
    expect(c.placeChanges()).toBeNull();
    c.placeValue.set('statewide');
    c.department.set('');
    await c.submitPlace();
    // A change of place names the signatures already given for the old one.
    expect(asked[0].title).toBe('Change where this petition applies?');
    expect(asked[0].message).toContain('#9 has 3 signatures, given for Old town, Villupuram. It will apply to Statewide.');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9'));
    expect(req.request.method).toBe('PATCH');
    expect(req.request.body).toEqual({ departmentSlug: '', statewide: true });
    req.flush(petition({ statewide: true }));
    listRequest().flush(page([petition()]));

    c.open('place', petition({ statewide: true, districtId: null }));
    c.placeValue.set('7');
    expect(c.placeChanges()).toEqual({ statewide: false, districtId: 7 });
    c.placeValue.set('');
    expect(c.placeChanges()).toEqual({ statewide: false, districtId: 0 });
  });

  it('sets a place across several districts, and back to statewide', async () => {
    const { c, http, asked, listRequest } = setup();
    c.open('place', petition());
    c.placeValue.set('several');
    expect(c.placeChanges()).toBeNull();
    const select = document.createElement('select');
    for (const id of ['', '30', '25']) select.add(new Option(id, id));
    for (const id of ['30', '25', '30']) {
      select.value = id;
      c.addDistrict(select);
      expect(select.value).toBe('');
    }
    expect(c.placeDistricts()).toEqual([30, 25]);
    expect(c.placeChanges()).toEqual({ districtIds: [25, 30] });
    c.removeDistrict(30);
    expect(c.placeChanges()).toBeNull();
    c.placeDistricts.set([37, 30, 25]);
    await c.submitPlace();
    expect(asked[0].message).toContain('#9 has 3 signatures');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9'));
    expect(req.request.body).toEqual({ districtIds: [25, 30, 37] });
    req.flush(petition());
    listRequest().flush(page([]));

    const several = petition({
      statewide: true, districtId: null, districtName: '', signatureCount: 41,
      districts: [{ id: 25, name: 'Thanjavur' }, { id: 30, name: 'Tiruchirappalli' }, { id: 37, name: 'Villupuram' }],
    });
    c.open('place', several);
    expect(c.placeValue()).toBe('several');
    expect(c.placeChanges()).toBeNull();
    expect(c.place(several)).toBe('3 districts');
    c.placeValue.set('statewide');
    expect(c.placeChanges()).toEqual({ statewide: true, districtIds: [] });
    await c.submitPlace();
    expect(asked[1].message).toContain('#9 has 41 signatures, given for Thanjavur, Tiruchirappalli, Villupuram. It will apply to Statewide.');
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9')).flush(petition());
  });

  it('sets a topic from the server list without asking', async () => {
    const { c, f, http, asked, el } = setup();
    http.expectOne((r) => r.url.endsWith('/petitions/topics')).flush({ items: [
      { slug: 'health', name: 'Health', nameLocal: 'சுகாதாரம்' }, { slug: 'water', name: 'Water', nameLocal: 'நீர்' },
    ] });
    c.open('place', petition());
    f.detectChanges();
    const options = [...el.ownerDocument.querySelectorAll<HTMLOptionElement>('#ap-topic option')].map((o) => o.textContent?.trim());
    expect(options).toEqual(['No topic set', 'Health', 'Water']);
    c.topic.set('health');
    expect(c.placeChanges()).toEqual({ topic: 'health' });
    await c.submitPlace();
    expect(asked.length).toBe(0);
    expect(http.expectOne((r) => r.url.endsWith('/admin/petitions/9')).request.body).toEqual({ topic: 'health' });
  });

  it('will not record a reply without an https source link', () => {
    const { c, http } = setup();
    c.open('reply', petition());
    c.response.set('The roof will be repaired this year.');
    for (const bad of ['', 'http://tn.gov.in/go', 'tn.gov.in/go', 'https://user@tn.gov.in/go']) {
      c.sourceUrl.set(bad);
      expect(c.replyValid()).toBe(false);
      c.submitReply();
    }
    http.expectNone((r) => r.url.endsWith('/petitions/9/reply'));
    expect(validSourceUrl('https://www.tn.gov.in/go')).toBe(true);
  });

  it('shows the public label and records the reply', async () => {
    const { f, c, http, listRequest } = setup();
    c.open('reply', petition());
    f.detectChanges();
    await f.whenStable();
    expect(document.body.textContent).toContain('Recorded by NammaTN');
    c.outcome.set('accepted');
    c.response.set('  The roof will be repaired this year.  ');
    c.sourceUrl.set('https://www.tn.gov.in/go');
    c.submitReply();
    const req = http.expectOne((r) => r.url.endsWith('/petitions/9/reply'));
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({
      outcome: 'accepted', response: 'The roof will be repaired this year.', sourceUrl: 'https://www.tn.gov.in/go',
    });
    req.flush(petition({ displayStatus: 'accepted' }));
    expect(c.dialog()).toBeNull();
    listRequest().flush(page([petition()]));
  });

  it('shows held posts with their reasons and the waiting count', () => {
    const held = petition({ id: 40, displayStatus: 'hidden', hiddenReason: 'review', reviewReasons: ['new_account', 'near_duplicate'] });
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(AdminPetitionsComponent);
    const http = TestBed.inject(HttpTestingController);
    f.detectChanges();
    TestBed.tick();
    http.expectOne((r) => r.url.endsWith('/admin/petitions')).flush({ ...page([held]), held: 3 });
    f.detectChanges();
    const text = (f.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('Held for review');
    expect(text).toContain('First post of a new account');
    expect(text).toContain('Close to a public petition');
    expect(text).not.toContain('review ·');
    expect(f.componentInstance.viewChips().find((c) => c.value === 'held')?.count).toBe(3);
    // review is never a reason an admin can pick.
    expect(f.componentInstance.reasons.map((r) => r.value)).not.toContain('review');
  });

  it('publishes a held post after asking, and names the duplicate on a 409', async () => {
    const held = petition({ id: 40, displayStatus: 'hidden', hiddenReason: 'review', reviewReasons: ['new_account'] });
    const { c, http, asked, toast, listRequest } = setup([held]);
    const failed = vi.spyOn(TestBed.inject(ToastService), 'error');
    await c.publishHeld(held);
    expect(asked[0].message).toContain('becomes public');
    expect(asked[0].message).toContain('The author will be told');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/40/visibility'));
    expect(req.request.body).toEqual({ visibility: 'published' });
    req.flush(petition({ id: 40 }));
    expect(toast).toHaveBeenCalledWith('#40 is now public.');
    listRequest().flush(page([]));

    await c.publishHeld(held);
    http.expectOne((r) => r.url.endsWith('/admin/petitions/40/visibility')).flush(
      { error: 'duplicate', code: 'petition_quality', problems: [{ code: 'duplicate', field: 'title', petitionId: 9 }] },
      { status: 409, statusText: 'Conflict' });
    expect(failed).toHaveBeenCalledWith('Petition #9 already asks this for the same place. Merge into it instead.');
    listRequest().flush(page([held]));
  });

  it('rejects a held post as not published, with a reason', async () => {
    const held = petition({ id: 40, displayStatus: 'hidden', hiddenReason: 'review', reviewReasons: ['personal'] });
    const { c, http, asked, listRequest } = setup([held]);
    c.open('hide', held);
    c.reason.set('personal_request');
    await c.submitHide();
    expect(asked[0].title).toBe('Do not publish this petition?');
    expect(asked[0].message).toContain('The author will be told why');
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/40/visibility'));
    expect(req.request.body).toEqual({ visibility: 'hidden', reason: 'personal_request' });
    req.flush(petition({ id: 40, displayStatus: 'hidden', hiddenReason: 'personal_request' }));
    listRequest().flush(page([]));
  });

  const link = (over: Partial<PetitionLink> = {}): PetitionLink => ({
    id: 5, petitionId: 9, targetType: 'hospital', targetId: '120', relation: 'serves_area',
    sourceUrl: 'https://tnhealth.tn.gov.in/', sourceTitle: 'Directorate of Public Health', status: 'proposed', origin: 'review',
    label: 'Government Hospital, Villupuram', createdAt: '2026-12-19T05:00:00Z', ...over,
  });

  it('counts links to review on the row and in the chip', () => {
    const { f, c, http, el } = setup();
    c.pickView('links');
    TestBed.tick();
    http.expectOne((r) => r.url.endsWith('/admin/petitions')).flush({ ...page([petition({ proposedLinks: 2 })]), linksToReview: 3 });
    f.detectChanges();
    expect(el.textContent).toContain('2 links to review');
    expect(c.viewChips().find((v) => v.value === 'links')?.count).toBe(3);
  });

  it('lists a petition’s links, approves one, and rejects one only after a destructive confirmation', async () => {
    const { f, c, http, asked, el, listRequest } = setup();
    c.open('links', petition());
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links')).flush({ items: [link(), link({ id: 6, status: 'approved', origin: 'admin', label: 'Karur PHC' })] });
    f.detectChanges();
    expect(document.body.textContent).toContain('Government Hospital, Villupuram');
    expect(document.body.textContent).toContain('Proposed by the daily review');

    await c.reviewLink(link(), 'approved');
    expect(asked.length).toBe(0);
    const approve = http.expectOne((r) => r.url.endsWith('/admin/petition-links/5'));
    expect(approve.request.method).toBe('PUT');
    expect(approve.request.body).toEqual({ status: 'approved' });
    approve.flush(link({ status: 'approved' }));
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links')).flush({ items: [link({ status: 'approved' })] });

    await c.reviewLink(link({ status: 'approved' }), 'rejected');
    expect(asked[0].destructive).toBe(true);
    expect(asked[0].title).toBe('Withdraw this link?');
    expect(asked[0].message).toContain('#9');
    http.expectOne((r) => r.url.endsWith('/admin/petition-links/5')).flush(link({ status: 'rejected' }));
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links')).flush({ items: [] });

    // Closing after a change refreshes the counts.
    c.close();
    listRequest().flush(page([petition()]));
    expect(el).toBeTruthy();
  });

  it('adds a link as an admin (approved at once), with the official-host and no-money rules', () => {
    const { c, http } = setup();
    c.open('links', petition());
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links')).flush({ items: [] });
    c.linkType.set('hospital');
    c.linkTargetId.set('120');
    c.linkUrl.set('https://gov.in.evil.com/x');
    expect(c.linkValid()).toBe(false);
    c.linkUrl.set('https://tnhealth.tn.gov.in/');
    c.linkTitle.set('Rs. 5 crore for the hospital');
    expect(c.linkValid()).toBe(false);
    c.linkTitle.set('Directorate of Public Health');
    expect(c.linkValid()).toBe(true);
    c.addLink();
    const req = http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links') && r.method === 'POST');
    expect(req.request.body).toEqual({
      targetType: 'hospital', targetId: '120', relation: 'serves_area', sourceUrl: 'https://tnhealth.tn.gov.in/',
      sourceTitle: 'Directorate of Public Health', sourceDate: '', sourcePage: '', origin: 'admin',
    });
    req.flush(link({ status: 'approved', origin: 'admin' }));
    http.expectOne((r) => r.url.endsWith('/admin/petitions/9/links') && r.method === 'GET').flush({ items: [link({ status: 'approved' })] });
    expect(c.linkTargetId()).toBe('');
  });

  it('checks source hosts and money like the server', () => {
    for (const ok of ['https://tnhealth.tn.gov.in/', 'https://x.nic.in/', 'https://www.tn.gov.in/a?b=c']) expect(officialSourceUrl(ok), ok).toBe(true);
    for (const bad of ['https://evil.com/', 'https://gov.in.evil.com/', 'http://tnhealth.tn.gov.in/', 'https://u:p@x.gov.in/', 'https://evilgov.in/']) {
      expect(officialSourceUrl(bad), bad).toBe(false);
    }
    for (const m of ['₹500', 'Rs. 2 crore', '10 lakh', 'ரூ.500', '100 கோடி', 'ரூபாய்']) expect(mentionsMoney(m), m).toBe(true);
    for (const m of ['கரூர் அரசு மருத்துவமனை', 'பேரூராட்சி', 'Officers should visit', 'Directorate of Public Health']) expect(mentionsMoney(m), m).toBe(false);
  });

  it('has a Tamil entry for every links string', () => {
    for (const key of [
      'Links to review', '{n} link to review', '{n} links to review', 'Official links…', 'Could not load the links.', 'No links yet.',
      'Cannot be shown: {why}', 'Added by an admin', 'Proposed by the daily review', 'Proposed', 'Approved', 'Rejected', 'Approve',
      'Reject', 'Withdraw', 'Add a link', 'Add link', 'Links to', 'Record id', 'Relation', 'Official source link', 'Source title',
      'Source title (optional)', 'Source date (optional)', 'Page (optional)', 'Withdraw this link?', 'Reject this link?',
      'Link approved. It is public while the petition is.', 'Link rejected.', 'Link added. It is public while the petition is.',
    ]) {
      expect(ADMIN_TA[key], key).toBeTruthy();
    }
    for (const key of LINK_LABEL_KEYS) expect(PETITIONS_TA[key], key).toBeTruthy();
  });

  it('steps back when an action empties the last page', () => {
    const { c, listRequest } = setup([petition()]);
    c.list.go(2);
    listRequest().flush(page([], 12, 2));
    expect(c.list.page()).toBe(1);
    listRequest().flush(page([petition()], 12));
  });
});
