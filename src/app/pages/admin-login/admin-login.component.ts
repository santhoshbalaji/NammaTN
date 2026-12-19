import { Component, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PasswordInputComponent } from '../../ui/password-input.component';
import { AuthService } from '../../core/auth/auth.service';
import { injectAdminI18n } from '../admin/admin.i18n';

@Component({
  selector: 'app-admin-login',
  imports: [
    FormsModule, RouterLink, HlmButton, HlmCard, HlmLabel, HlmSpinner, InputDirective, NoticeComponent,
    PageHeaderComponent, PasswordInputComponent,
  ],
  templateUrl: './admin-login.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './admin-login.component.css'
})
export class AdminLoginComponent {
  readonly i18n = injectAdminI18n();
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  email = '';
  password = '';
  error = signal('');
  loading = signal(false);

  submit(): void {
    this.error.set('');
    this.loading.set(true);
    this.auth.login({ email: this.email, password: this.password }).subscribe({
      next: () => {
        this.loading.set(false);
        const returnUrl = this.route.snapshot.queryParamMap.get('returnUrl');
        void this.router.navigateByUrl(returnUrl ?? this.auth.defaultLanding());
      },
      error: (err: { error?: { error?: string } }) => {
        this.loading.set(false);
        this.error.set(err?.error?.error ?? this.i18n.t('Login failed'));
      }
    });
  }
}
