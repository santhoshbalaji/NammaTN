import { Component, EventEmitter, Input, Output, inject, ChangeDetectionStrategy } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { LucideMapPin, LucidePencil, LucideUserPlus, LucidePlus, LucideTrash2, LucideLandmark } from '@lucide/angular';
import { OrgMember } from '../../core/departments/department.models';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { LiveContactSet, OFFICIAL_CONTACT_PAGES } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../live-contacts/live-contacts.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';

/** Emitted when an admin asks to map/change the AIS officer on a post. */
export interface MapOfficerRequest {
  memberId: number;
  label: string;
  currentOfficerId: number | null;
}

/** Emitted when an editor asks to add a new post — parentId null means a new top-level root. */
export interface AddPostRequest {
  parentId: number | null;
  parentLabel: string;
}

/**
 * Read-only organisation tree. Renders a department's leadership hierarchy —
 * the Minister at the top, then the Secretary, HODs and field posts — with the
 * incumbent's name and an IAS/IPS/IFS cadre badge. Where an AIS officer has been
 * mapped to a post, that mapping wins over the scraped name. This is the people
 * view shared by the Departments list and the consolidated Department page, so a
 * department's minister + officers live in one place. Admin editing of the
 * officer mapping stays on the Departments list page.
 */
@Component({
  selector: 'app-org-tree',
  standalone: true,
  imports: [NgTemplateOutlet, HlmBadge, HlmButton, LucideMapPin, LucidePencil, LucideUserPlus, LucidePlus, LucideTrash2, LucideLandmark, LiveContactComponent, LiveSourceComponent],
  template: `
    <div class="org-tree">
      @if (editable) {
        <div class="struct-toolbar">
          <button hlmBtn variant="outline" size="sm" type="button" class="struct-root" (click)="addPost.emit({ parentId: null, parentLabel: '' })">
            <svg lucidePlus class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Add top-level post') }}
          </button>
        </div>
      }
      @if (contacts) {
        <app-live-source class="org-source" [set]="contacts" />
      }
      @for (root of org; track root.id) {
        <ng-container *ngTemplateOutlet="nodeTpl; context: { $implicit: root }"></ng-container>
      }
    </div>

    <ng-template #nodeTpl let-node>
      <div class="org-node">
        <div class="org-member" [class.is-vacant]="!node.name && !assignedOfficer(node.id)">
          @if (node.level === 'Minister' && photoFor(node.name); as photo) {
            <img class="member-photo" [src]="photo" [alt]="node.name" loading="lazy" decoding="async" width="40" height="40" />
          } @else {
            <span class="member-avatar" [attr.data-level]="node.level">{{ initials(node.name || node.designation) }}</span>
          }
          <div class="member-body">
            <div class="member-line">
              @if (assignedOfficer(node.id); as asg) {
                <span class="member-name">{{ asg.officerName }}</span>
                <span hlmBadge variant="outline" class="cadre-badge" [attr.data-cadre]="asg.officerService" [title]="cadreTitle(asg.officerService)">{{ asg.officerService }}</span>
              } @else {
                <span class="member-name">{{ node.name ? nameWithoutCadre(node.name) : node.designation }}</span>
                @if (cadre(node.name); as tag) {
                  <span hlmBadge variant="outline" class="cadre-badge" [attr.data-cadre]="tag" [title]="cadreTitle(tag)">{{ tag }}</span>
                }
              }
              <span hlmBadge variant="secondary" class="member-level">{{ node.level }}</span>
            </div>
            @if (node.name || assignedOfficer(node.id)) {
              <div class="member-designation">{{ node.designation }}</div>
            } @else {
              <div class="member-designation member-vacant">{{ i18n.t('Incumbent not yet published') }}</div>
            }
            @if (node.level === 'Minister' && constituencyFor(node.name); as ac) {
              <div hlmBadge variant="brand" class="member-mla"><svg lucideLandmark class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('MLA') }} · {{ ac }}</div>
            }

            @if (editable && node.level !== 'Minister') {
              @if (assignedOfficer(node.id); as asg) {
                <button hlmBtn variant="ghost" size="xs" type="button" class="map-action" (click)="mapOfficer.emit({ memberId: node.id, label: node.designation, currentOfficerId: asg.officerId })" [title]="i18n.t('Change the mapped AIS officer')">
                  <svg lucidePencil class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Change AIS officer') }}
                </button>
              } @else {
                <button hlmBtn variant="ghost" size="xs" type="button" class="map-action" (click)="mapOfficer.emit({ memberId: node.id, label: node.designation, currentOfficerId: null })" [title]="i18n.t('Map an AIS officer to this post')">
                  <svg lucideUserPlus class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Map AIS officer') }}
                </button>
              }
            }

            @if (editable) {
              <div class="struct-actions">
                <button hlmBtn variant="outline" size="xs" type="button" (click)="addPost.emit({ parentId: node.id, parentLabel: node.designation })" [title]="i18n.t('Add a sub-post under this position')">
                  <svg lucidePlus class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Add sub-post') }}
                </button>
                <button hlmBtn variant="outline" size="xs" type="button" (click)="editPost.emit(node)" [title]="i18n.t('Edit this post')">
                  <svg lucidePencil class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Edit post') }}
                </button>
                <button hlmBtn variant="outline" size="xs" type="button" class="struct-danger" (click)="deletePost.emit(node)" [title]="i18n.t('Delete this post')">
                  <svg lucideTrash2 class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Delete post') }}
                </button>
              </div>
            }

            @if (hasContact(node)) {
              <div class="member-contact">
                @if (node.office) {
                  <span class="contact-item"><svg lucideMapPin class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ node.office }}</span>
                }
                <!-- Phone / email come live from the official source; never stored. -->
                @if (node.level === 'Minister') {
                  <app-live-source [href]="ministersPage" />
                } @else if (contacts && node.name) {
                  <app-live-contact [set]="contacts" [name]="node.name" [designation]="node.designation" />
                }
              </div>
            }
          </div>
        </div>

        @if (node.reports?.length) {
          <div class="org-children">
            @for (child of node.reports; track child.id) {
              <ng-container *ngTemplateOutlet="nodeTpl; context: { $implicit: child }"></ng-container>
            }
          </div>
        }
      </div>
    </ng-template>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; }
    .org-tree { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .org-node { position: relative; }
    .org-children {
      display: flex; flex-direction: column; gap: var(--ds-space-sm);
      margin: var(--ds-space-sm) 0 0 var(--ds-space-lg); padding-left: var(--ds-space-md);
      border-left: 2px solid var(--border-soft);
    }
    @media (max-width: 560px) { .org-children { margin-left: var(--ds-space-xs); padding-left: var(--ds-space-sm); } }
    .org-children > .org-node::before {
      content: ''; position: absolute; top: 1.4rem; left: calc(-1 * var(--ds-space-md)); width: calc(var(--ds-space-md) - 2px); height: 2px;
      background: var(--border-soft);
    }
    @media (max-width: 560px) { .org-children > .org-node::before { left: calc(-1 * var(--ds-space-sm)); width: calc(var(--ds-space-sm) - 2px); } }
    /* A post: the /issues list-card surface. */
    .org-member {
      display: flex; align-items: flex-start; gap: var(--ds-space-sm); padding: var(--ds-space-sm) var(--ds-space-md);
      background: var(--surface-card); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
      box-shadow: var(--ds-shadow-xs); transition: border-color 0.12s, box-shadow 0.12s;
    }
    .org-member:hover { border-color: var(--border-strong); box-shadow: var(--ds-shadow-md); }
    .org-member.is-vacant { border-style: dashed; }
    .member-avatar, .member-photo {
      display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0;
      width: 2.5rem; height: 2.5rem; border-radius: var(--ds-radius-md);
    }
    .member-avatar { background: var(--surface-sand); color: var(--stone-700); font-size: var(--ds-text-label); font-weight: 700; }
    .member-photo { object-fit: cover; object-position: top center; background: var(--surface-muted); border: 1px solid var(--border-soft); }
    .member-body { min-width: 0; flex: 1; }
    .member-line { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .member-name { color: var(--text-primary); font-size: var(--ds-text-body); font-weight: 700; }
    .member-level { text-transform: uppercase; letter-spacing: 0.04em; }
    .member-designation { margin-top: 0.15rem; color: var(--text-secondary); font-size: var(--ds-text-label); }
    .member-vacant { font-style: italic; color: var(--text-muted); font-size: var(--ds-text-meta); }
    .member-mla { margin-top: var(--ds-space-2xs); gap: var(--ds-space-2xs); }
    .member-contact { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-md); margin-top: var(--ds-space-xs); }
    .contact-item { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-muted); font-size: var(--ds-text-meta); }
    .map-action { margin-top: var(--ds-space-2xs); color: var(--text-brand); }
    .struct-toolbar { display: flex; justify-content: flex-end; }
    .struct-root { color: var(--text-brand); }
    .struct-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); margin-top: var(--ds-space-xs); }
    .struct-danger { color: var(--status-critical-fg); }
    .struct-danger:hover { background: var(--status-critical-bg); border-color: var(--status-critical-border); }
  `]
})
export class OrgTreeComponent {
  readonly i18n = inject(I18nService);

  @Input({ required: true }) org: OrgMember[] = [];

  /** When true (admin), each non-minister post shows a Map/Change AIS officer button. */
  @Input() editable = false;
  @Output() mapOfficer = new EventEmitter<MapOfficerRequest>();
  /** Org-structure editing outputs (docs/nrd-hrm-departmental-portals.md §6.2) — only emitted in editable mode. */
  @Output() addPost = new EventEmitter<AddPostRequest>();
  @Output() editPost = new EventEmitter<OrgMember>();
  @Output() deletePost = new EventEmitter<OrgMember>();

  /**
   * Live official contacts for this department (LiveContactsService.department);
   * posts are matched by name + designation. Omit to show no phone/email.
   */
  @Input() contacts: LiveContactSet | null = null;
  /** Ministers' contacts are not on tn.gov.in's minister list — link to it. */
  readonly ministersPage = OFFICIAL_CONTACT_PAGES.ministers;

  /** Optional name→photoUrl map; when a Minister node's name has an entry, its photo is shown. */
  @Input() photosByName: Record<string, string> = {};

  photoFor(name: string | undefined): string | undefined {
    if (!name) return undefined;
    return this.photosByName[name] ?? this.photosByName[this.stripName(name)];
  }

  /** Optional name→assembly-constituency map; shown on a Minister node (they sit
   *  as an elected MLA from that constituency). */
  @Input() constituenciesByName: Record<string, string> = {};

  constituencyFor(name: string | undefined): string | undefined {
    if (!name) return undefined;
    const c = this.constituenciesByName[name] ?? this.constituenciesByName[this.stripName(name)];
    return c && c.trim() ? c.trim() : undefined;
  }

  private stripName(n: string): string {
    return n.replace(/\b(Thiru\.?|Tmt\.?|Dr\.?|Prof\.?|Hon'?ble\.?)\s*/gi, '').replace(/[,\s]+\b(IAS|IPS|IFS)\b\.?/i, '').trim();
  }

  private map = new Map<number, OfficerAssignment>();

  /** Officer→post mappings; only `org_member` targets are relevant to this tree. */
  @Input() set assignments(value: OfficerAssignment[] | null | undefined) {
    this.map = new Map();
    for (const a of value ?? []) {
      if (a.targetType === 'org_member') {
        this.map.set(a.targetId, a);
      }
    }
  }

  assignedOfficer(memberId: number): OfficerAssignment | undefined {
    return this.map.get(memberId);
  }

  initials(text: string | undefined): string {
    const cleaned = (text ?? '').replace(/\b(IAS|IPS|IFS|Dr\.?|Thiru\.?|Hon'ble)\b/gi, '').trim();
    const parts = cleaned.split(/[\s.]+/).filter(Boolean);
    if (!parts.length) {
      return '?';
    }
    const letters = parts.length > 1 ? parts[0][0] + parts[parts.length - 1][0] : parts[0].slice(0, 2);
    return letters.toUpperCase();
  }

  hasContact(member: OrgMember): boolean {
    return !!(member.office || member.level === 'Minister' || (this.contacts && this.contacts.find(member.name, member.designation)));
  }

  /** Civil-service cadre tag embedded in an officer's name, e.g. 'IAS', 'IPS', 'IFS'. */
  cadre(name: string | undefined): string {
    const m = (name ?? '').match(/\b(IAS|IPS|IFS)\b/i);
    return m ? m[1].toUpperCase() : '';
  }

  /** Officer name without the trailing cadre tag (shown separately as a badge). */
  nameWithoutCadre(name: string | undefined): string {
    return (name ?? '').replace(/[,\s]+\b(IAS|IPS|IFS)\b\.?/i, '').trim();
  }

  cadreTitle(tag: string): string {
    return tag === 'IAS' ? this.i18n.t('Indian Administrative Service')
      : tag === 'IPS' ? this.i18n.t('Indian Police Service')
      : tag === 'IFS' ? this.i18n.t('Indian Forest Service')
      : tag;
  }
}
