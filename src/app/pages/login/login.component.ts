import { AfterViewInit, Component, NgZone, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { AuthService } from '../../core/auth/auth.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { loadGoogleIdentity } from '../../core/auth/gsi-loader';
import { loadAppleId } from '../../core/auth/apple-loader';
import { environment } from '../../../environments/environment';
import { I18nService } from '../../core/i18n/i18n.service';

// Google Identity Services global, available after loadGoogleIdentity() resolves.
declare const google: {
  accounts: {
    id: {
      initialize(config: { client_id: string; callback: (r: { credential: string }) => void }): void;
      renderButton(parent: HTMLElement, options: Record<string, unknown>): void;
    };
  };
};

// Apple "Sign in with Apple" JS global, available after loadAppleId() resolves.
interface AppleSignInResponse {
  authorization: { id_token: string; code: string; state?: string };
  user?: { name?: { firstName?: string; lastName?: string }; email?: string };
}
declare const AppleID: {
  auth: {
    init(config: Record<string, unknown>): void;
    signIn(config?: Record<string, unknown>): Promise<AppleSignInResponse>;
  };
};

/** A cryptographically-random URL-safe nonce (raw value sent to our backend). */
function randomNonce(length = 32): string {
  const charset = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._';
  const bytes = new Uint8Array(length);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => charset[b % charset.length]).join('');
}

/** Lowercase hex SHA-256 — the form Apple echoes in the token's nonce claim. */
async function sha256Hex(input: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(input));
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
}

@Component({
  selector: 'app-login',
  imports: [HlmButton, HlmCard, HlmSpinner, NoticeComponent, PageHeaderComponent, RouterLink],
  templateUrl: './login.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './login.component.css'
})
export class LoginComponent implements AfterViewInit {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly zone = inject(NgZone);
  // On a constituency portal, seed the new/unset user's home seat to this portal.
  private readonly tenant = inject(TenantService);
  readonly i18n = inject(I18nService);

  error = signal('');
  loading = signal(false);
  readonly missingClientId = !environment.googleClientId;
  readonly appleConfigured = !!environment.appleServicesId;

  ngAfterViewInit(): void {
    if (!this.missingClientId) {
      loadGoogleIdentity().then(
        () => this.zone.run(() => this.initGSI()),
        () => this.zone.run(() => this.error.set(this.i18n.t('Could not load Google Sign-In. Check your connection and reload.')))
      );
    }
    // Preload Apple's SDK so the first button click is instant.
    if (this.appleConfigured) {
      loadAppleId().catch(() => {});
    }
  }

  async signInWithApple(): Promise<void> {
    if (!this.appleConfigured) return;
    try {
      await loadAppleId();
      const rawNonce = randomNonce();
      const hashedNonce = await sha256Hex(rawNonce);
      AppleID.auth.init({
        clientId: environment.appleServicesId,
        scope: 'name email',
        redirectURI: environment.appleRedirectUri || `${location.origin}/login`,
        usePopup: true,
        nonce: hashedNonce
      });
      const res = await AppleID.auth.signIn();
      const idToken = res?.authorization?.id_token;
      if (!idToken) {
        this.zone.run(() => this.error.set(this.i18n.t('Apple did not return a token. Please try again.')));
        return;
      }
      const name = res.user?.name
        ? [res.user.name.firstName, res.user.name.lastName].filter(Boolean).join(' ')
        : undefined;
      this.zone.run(() => this.handleApple(idToken, rawNonce, name || undefined));
    } catch (e) {
      const err = e as { error?: string };
      // User dismissed the popup — not an error worth surfacing.
      if (err?.error === 'popup_closed_by_user' || err?.error === 'user_cancelled_authorize') return;
      this.zone.run(() => this.error.set(this.i18n.t('Apple sign-in failed. Please try again.')));
    }
  }

  private handleApple(idToken: string, rawNonce: string, fullName?: string): void {
    this.error.set('');
    this.loading.set(true);
    this.auth.appleSignIn(idToken, rawNonce, fullName, this.tenant.constituency()?.id).subscribe({
      next: () => {
        this.loading.set(false);
        const returnUrl = this.route.snapshot.queryParamMap.get('returnUrl');
        void this.router.navigateByUrl(returnUrl ?? this.auth.defaultLanding());
      },
      error: (err: { error?: { error?: string } }) => {
        this.loading.set(false);
        this.error.set(err?.error?.error ?? this.i18n.t('Sign in failed. Please try again.'));
      }
    });
  }

  private initGSI(): void {
    if (typeof google === 'undefined') return;
    google.accounts.id.initialize({
      client_id: environment.googleClientId,
      callback: (response) => this.zone.run(() => this.handleCredential(response.credential))
    });
    const btn = document.getElementById('g-signin-btn');
    if (btn) {
      google.accounts.id.renderButton(btn, {
        theme: 'outline',
        size: 'large',
        width: 300,
        text: 'sign_in_with',
        shape: 'rectangular'
      });
    }
  }

  private handleCredential(credential: string): void {
    this.error.set('');
    this.loading.set(true);
    this.auth.googleSignIn(credential, this.tenant.constituency()?.id).subscribe({
      next: () => {
        this.loading.set(false);
        const returnUrl = this.route.snapshot.queryParamMap.get('returnUrl');
        void this.router.navigateByUrl(returnUrl ?? this.auth.defaultLanding());
      },
      error: (err: { error?: { error?: string } }) => {
        this.loading.set(false);
        this.error.set(err?.error?.error ?? this.i18n.t('Sign in failed. Please try again.'));
      }
    });
  }
}
