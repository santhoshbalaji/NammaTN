import { DatePipe } from '@angular/common';
import { Component, input, inject, ChangeDetectionStrategy } from '@angular/core';
import { LucideExternalLink } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { injectAdminI18n } from './admin.i18n';
import { CONTACT_KINDS, CONTACT_PURPOSES, contactFresh, contactHref, httpsContactURL } from '../../core/social/official-contacts';
import { OfficialContactChannel } from '../../core/social/social.service';

type ContactBadge = 'resolved' | 'pending' | 'critical' | 'outline';

/** Read-only list of an agency's published contact channels (the directory editor preview). */
@Component({
  selector: 'app-official-contact-links',
  imports: [DatePipe, HlmBadge, LucideExternalLink],
  template: `
    <ul class="ocl">
      @for (c of contacts(); track c.id) {
        <li class="ocl-item">
          <div class="ocl-head">
            <strong class="ocl-label">{{ c.label }}</strong>
            <span hlmBadge variant="outline">{{ i18n.t(purposeLabel(c.purpose)) }}</span>
          </div>
          <p class="ocl-dest">
            <span class="ocl-kind">{{ i18n.t(kindLabel(c.kind)) }} · </span>
            @if (href(c); as url) {
              <a [href]="url" target="_blank" rel="noopener noreferrer">{{ c.value }}<svg lucideExternalLink class="ocl-ico" aria-hidden="true"></svg></a>
            } @else { <span>{{ c.value }}</span> }
          </p>
          @if (c.instructions) { <p class="ocl-text">{{ c.instructions }}</p> }
          <div class="ocl-foot">
            <span hlmBadge [variant]="badge(c)">{{ i18n.t(stateLabel(c)) }}</span>
            @if (c.verifiedAt) { <span class="ocl-meta">{{ c.verifiedAt | date: 'mediumDate' }}</span> }
            @if (source(c.sourceUrl); as url) {
              <a class="ocl-meta" [href]="url" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official source') }}<svg lucideExternalLink class="ocl-ico" aria-hidden="true"></svg></a>
            }
          </div>
        </li>
      }
    </ul>
  `,
  // Eager: the directory editor mutates channel objects in place while editing.
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; }
    .ocl { list-style: none; padding: 0; margin: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ocl-item {
      display: flex; flex-direction: column; gap: var(--ds-space-2xs); padding: var(--ds-space-sm);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card);
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); overflow-wrap: anywhere;
    }
    .ocl-head, .ocl-foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); }
    .ocl-head { justify-content: space-between; }
    .ocl-label { color: var(--text-primary); }
    .ocl-dest, .ocl-text { margin: 0; color: var(--text-secondary); }
    .ocl-dest { font-size: var(--ds-text-body); }
    .ocl-kind { color: var(--text-muted); }
    .ocl-meta { color: var(--text-secondary); }
    a { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); text-underline-offset: 3px; }
    a:focus-visible { outline: 2px solid var(--brand); outline-offset: 2px; }
    .ocl-ico { width: 0.75rem; height: 0.75rem; flex-shrink: 0; }
  `],
})
export class OfficialContactLinksComponent {
  readonly i18n = injectAdminI18n();
  readonly contacts = input.required<OfficialContactChannel[]>();
  readonly href = contactHref; readonly fresh = contactFresh; readonly source = httpsContactURL;
  kindLabel(kind: string): string { return CONTACT_KINDS.find(k => k[0] === kind)?.[1] || kind; }
  purposeLabel(purpose: string): string { return CONTACT_PURPOSES.find(p => p[0] === purpose)?.[1] || purpose; }
  stateLabel(c: OfficialContactChannel): string {
    return !c.active ? 'Inactive' : contactFresh(c) ? 'Source checked' : c.verificationStatus === 'candidate' ? 'Needs verification' : 'Recheck due';
  }
  badge(c: OfficialContactChannel): ContactBadge {
    return !c.active ? 'outline' : contactFresh(c) ? 'resolved' : c.verificationStatus === 'candidate' ? 'pending' : 'critical';
  }
}
