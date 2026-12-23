import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { SwPush } from '@angular/service-worker';
import { BehaviorSubject } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AreaService } from '../areas/area.service';
import { BrowserPushService } from './browser-push.service';
import { WebPushService } from './web-push.service';

const sub = { toJSON: () => ({ endpoint: 'https://push.example/1', keys: { p256dh: 'p', auth: 'a' } }) } as unknown as PushSubscription;
const tick = () => new Promise((done) => setTimeout(done));

describe('browser alerts', () => {
  let http: HttpTestingController;
  let push: WebPushService;
  const present = new BehaviorSubject<PushSubscription | null>(null);
  const permission = {
    permission: 'default' as NotificationPermission,
    requestPermission: vi.fn(async () => (permission.permission = 'granted')),
  };
  const sw = {
    isEnabled: true, subscription: present,
    requestSubscription: vi.fn(async () => { present.next(sub); return sub; }),
    unsubscribe: vi.fn(async () => { present.next(null); }),
  };
  const url = (end: string, method: string) => http.expectOne((r) => r.method === method && r.url.endsWith(end));

  beforeEach(() => {
    localStorage.clear();
    present.next(null);
    permission.permission = 'default';
    vi.clearAllMocks();
    vi.stubGlobal('Notification', permission);
    vi.stubGlobal('PushManager', class {});
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting(), { provide: SwPush, useValue: sw }] });
    http = TestBed.inject(HttpTestingController);
    push = TestBed.inject(WebPushService);
  });
  afterEach(() => { http.verify(); vi.unstubAllGlobals(); localStorage.clear(); });

  const turnOn = async (user = 'user-1') => {
    await push.sessionStarted(user);
    const done = push.enable();
    await tick();
    url('/area-alerts/key', 'GET').flush({ publicKey: 'k' });
    await tick();
    url('/web-push', 'PUT').flush(null);
    expect(await done).toBe(true);
  };

  it('is off until asked for, then sends the address once', async () => {
    await push.sessionStarted('user-1');
    expect(push.state()).toBe('off');
    await turnOn();
    expect(push.state()).toBe('on');
    await push.sessionStarted('user-1'); // the session is refreshed: nothing new to send
  });

  it('says which browser when signing out', async () => {
    await turnOn();
    const out = push.sessionEnded(true);
    await tick();
    const told = url('/web-push', 'DELETE');
    expect(told.request.body).toEqual({ subscription: { endpoint: 'https://push.example/1', p256dh: 'p', auth: 'a' } });
    told.flush(null);
    await out;
    expect(push.state()).toBe('none');
    expect(sw.unsubscribe).not.toHaveBeenCalled();
  });

  it('gives the address up when the server cannot be told on signing out', async () => {
    await turnOn();
    const out = push.sessionEnded(true);
    await tick();
    url('/web-push', 'DELETE').flush('', { status: 503, statusText: 'x' });
    await out;
    expect(sw.unsubscribe).toHaveBeenCalled();
  });

  it('is off for another person on the same computer, and on again for the first', async () => {
    await turnOn();
    const out = push.sessionEnded(true);
    await tick();
    url('/web-push', 'DELETE').flush(null);
    await out;
    await push.sessionStarted('user-2');
    expect(push.state()).toBe('off');
    const back = push.sessionStarted('user-1');
    await tick();
    url('/web-push', 'PUT').flush(null);
    await back;
    expect(push.state()).toBe('on');
  });

  it('asks for permission before anything that waits, as an iPhone wants', async () => {
    const area = TestBed.inject(AreaService);
    const done = area.alertsOn();
    expect(permission.requestPermission).toHaveBeenCalledTimes(1); // in the tap itself
    http.expectNone((r) => r.url.endsWith('/area-alerts/key'));
    expect(area.turningOn()).toBe(true);
    await tick();
    url('/area-alerts/key', 'GET').flush({ publicKey: 'k' });
    await tick();
    url('/area-alerts', 'PUT').flush(null);
    expect(await done).toBe(true);
    expect(area.alerts()).toBe('on');
    expect(area.turningOn()).toBe(false);
  });

  it('sends an iPhone tab to the Home Screen, and lets the Home Screen app ask', () => {
    const browser = TestBed.inject(BrowserPushService);
    permission.permission = 'denied'; // what an iPhone tab says without having asked
    vi.stubGlobal('navigator', { userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X)', platform: 'iPhone', maxTouchPoints: 5 });
    expect(browser.state(false)).toBe('install');
    vi.stubGlobal('navigator', { userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X)', platform: 'iPhone', maxTouchPoints: 5, standalone: true });
    expect(browser.state(false)).toBe('blocked');
    permission.permission = 'default';
    expect(browser.state(false)).toBe('off');
  });

  it('stays off when refused, and says so when the push service fails', async () => {
    const area = TestBed.inject(AreaService);
    permission.requestPermission.mockImplementationOnce(async () => (permission.permission = 'denied'));
    expect(await area.alertsOn()).toBe(false);
    expect(area.alerts()).toBe('blocked');

    permission.permission = 'granted';
    sw.requestSubscription.mockRejectedValueOnce(new Error('push service'));
    const failed = expect(area.alertsOn()).rejects.toThrow('push service');
    url('/area-alerts/key', 'GET').flush({ publicKey: 'k' });
    await failed;
    expect(area.alerts()).toBe('off');
    expect(area.turningOn()).toBe(false);
  });

  it('leaves district alerts alone', async () => {
    await turnOn();
    localStorage.setItem('tn_area_alerts', '1');
    const off = push.disable();
    await tick();
    url('/web-push', 'DELETE').flush(null);
    await off;
    expect(push.state()).toBe('off');
    expect(sw.unsubscribe).not.toHaveBeenCalled();

    const area = TestBed.inject(AreaService).alertsOff();
    url('/area-alerts', 'PUT').flush(null);
    await area;
    expect(sw.unsubscribe).toHaveBeenCalledTimes(1);
  });
});
