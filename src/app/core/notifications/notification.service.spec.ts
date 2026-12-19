import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { AppNotification } from './notification.models';
import { NotificationService } from './notification.service';

describe('notification destinations', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('opens the petition a notice is about, and keeps issue and fallback links', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const service = TestBed.inject(NotificationService);
    const to = (n: Partial<AppNotification>) =>
      service.destination({ id: 1, type: 'petition_reply', title: '', read: false, createdAt: '', ...n });
    expect(to({ entityType: 'petition', entityId: 12 })).toBe('/makkal-arangam/12');
    expect(to({ type: 'status_change', issueId: 7 })).toBe('/issues/7');
    expect(to({ type: 'other' })).toBe('/notifications');
    expect(to({ type: 'petition_cleanup_vague' })).toBe('/makkal-arangam');
    expect(to({ type: 'petition_cleanup_report' })).toBe('/report');
    expect(to({ type: 'petition_cleanup_helpline' })).toBe('/departments/mudhalvarin-mugavari');
    expect(to({ type: 'petition_merged' })).toBe('/makkal-arangam');
    expect(to({ type: 'petition_merged', entityType: 'petition', entityId: 3 })).toBe('/makkal-arangam/3');
  });
});
