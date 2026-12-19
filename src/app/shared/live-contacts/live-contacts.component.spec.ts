import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { LiveContactSet, OFFICIAL_CONTACT_PAGES } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent } from './live-contacts.component';

function render(set: LiveContactSet, name: string, designation: string) {
  const fixture = TestBed.createComponent(LiveContactComponent);
  fixture.componentRef.setInput('set', set);
  fixture.componentRef.setInput('name', name);
  fixture.componentRef.setInput('designation', designation);
  fixture.detectChanges();
  return fixture;
}

function liveSet(): LiveContactSet {
  const set = new LiveContactSet(OFFICIAL_CONTACT_PAGES.police, true);
  set.setResult({
    sourceName: 'Tamil Nadu Police',
    sourceUrl: 'https://www.police.tn.gov.in/citizenportal/contact-us/dist',
    fetchedAt: '2026-11-25T05:00:00Z',
    stale: false,
    contacts: [
      { name: 'N. Devanathan', designation: 'SUPERINTENDENT OF POLICE', phone: '0452-2562277', key: 'devanathann|superintendentofpolice' },
      {
        name: 'K. Selvi',
        designation: 'Director',
        phone: '044-1234567',
        key: 'kselvi|director',
        sourceUrl: 'https://www.tn.gov.in/dept/hod/12',
      },
    ],
  });
  return set;
}

describe('LiveContactComponent source ⓘ', () => {
  it('shows an info button citing the set’s official page', () => {
    const fixture = render(liveSet(), 'N. Devanathan', 'SUPERINTENDENT OF POLICE');
    const el: HTMLElement = fixture.nativeElement;
    expect(el.textContent).toContain('0452-2562277');
    expect(el.querySelector('button[aria-label="Source of this contact"]')).not.toBeNull();
    expect(fixture.componentInstance.sourceUrl()).toBe('https://www.police.tn.gov.in/citizenportal/contact-us/dist');
    expect(fixture.componentInstance.sourceLabel()).toBe('www.police.tn.gov.in/citizenportal/contact-us/dist');
  });

  it('prefers the row’s own source page', () => {
    const fixture = render(liveSet(), 'K. Selvi', 'Director');
    expect(fixture.componentInstance.sourceUrl()).toBe('https://www.tn.gov.in/dept/hod/12');
  });

  it('renders nothing (no button) when the source has no contact', () => {
    const fixture = render(liveSet(), 'Someone Else', 'Inspector');
    expect(fixture.nativeElement.querySelector('button')).toBeNull();
  });
});
