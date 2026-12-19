import { DatePipe, isPlatformBrowser } from '@angular/common';
import { ChangeDetectionStrategy, Component, PLATFORM_ID, computed, effect, inject, input, output, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideBadgeCheck, LucideCheck, LucideCopy, LucideDownload, LucideFlag, LucideShare2, LucideTrash2, LucideX } from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { SocialService, XPost, XRecipient, XStage, XTracker } from '../../core/social/social.service';
import { X_LIMIT, X_LINK_WEIGHT, X_ROLE_LABELS, insertMention, removeMention, xWeightedLength } from '../../core/social/x-text';
import { ShareCardAccountability, ShareCardData, ShareCardService } from '../../core/share/share-card.service';
import { UploadService } from '../../core/upload/upload.service';
import { HlmButton } from '@spartan-ng/helm/button';
import { ButtonComponent } from '../../ui/button.component';
import { DialogComponent } from '../../ui/dialog.component';
import { InputDirective } from '../../ui/input.directive';
import { ReportContentButtonComponent } from '../moderation/report-content-button.component';
import { SelectDirective } from '../../ui/select.directive';

const STAGE_LABELS: Record<string, string> = {
  initial: 'Reported',
  followup: '7-day follow-up',
  escalation_minister: 'Minister',
  escalation_cm: "CM's Office",
  resolution: 'Resolved',
  supporter: 'Supporter',
  response: 'Official response',
};
/** Stable API error codes → English i18n keys (Tamil via translations). */
const ERROR_TEXT: Record<string, string> = {
  x_post_not_found: 'This X post is not public or does not exist.',
  x_bad_link: 'Paste the link of a single post on x.com (x.com/handle/status/…).',
  x_unavailable: 'X could not confirm this post right now. Try again shortly.',
  x_duplicate: 'This X post is already linked to a report.',
  x_ineligible: 'Only public, non-confidential reports without open flags or disputes can be shared on X.',
  x_forbidden: 'Only the person who added this, or an administrator, can remove it.',
  x_unrelated: 'This post does not link to this report. Post it with the report link so people can follow it.',
  x_not_official: 'Only replies from a known official X account can be recorded as a response.',
  x_no_thread: 'Post this report on X first; official responses attach to its posts.',
  x_wrong_author: 'The link’s account does not match the post’s author.',
  x_stage_unavailable: 'That step is not open for this report yet.',
  x_bad_handle: 'An X handle has 1–15 letters, numbers or underscores.',
  x_bad_suggestion: 'Choose whose account this is.',
  x_unknown_tag: 'That account is not one of the tags suggested for this report.',
  x_duplicate_report: 'You have already sent this suggestion.',
  x_too_many_reports: 'You have sent many suggestions today. Please try again tomorrow.',
};

interface Tag { handle: string; role: string; label: string; sourceUrl?: string; custom: boolean }

/**
 * Public accountability on X. Citizens post from their OWN X account through
 * X's composer (a web intent) with the responsible officials pre-tagged, then
 * paste the link back so the thread is tracked here. NammaTN never posts.
 */
@Component({
  selector: 'app-issue-x-tracker',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [FormsModule, RouterLink, DatePipe, HlmButton, ButtonComponent, DialogComponent, InputDirective,
    LucideArrowUpRight, LucideBadgeCheck, LucideCheck, LucideCopy, LucideDownload, LucideFlag, LucideShare2, LucideTrash2, LucideX, SelectDirective, ReportContentButtonComponent],
  template: `
    @if (state(); as t) {
      @if (t.eligible || timeline().length) {
        <button hlmBtn variant="outline" type="button" class="x-btn" id="x" (click)="openComposer()" aria-haspopup="dialog"
          [attr.aria-label]="(t.draft ? i18n.t('Post on X') : i18n.t('On X')) + (timeline().length ? ' · ' + timeline().length + ' ' + i18n.t('posts') : '')">
          <span class="xm" aria-hidden="true">𝕏</span>
          <span>{{ t.draft ? i18n.t('Post on X') : i18n.t('On X') }}</span>
          @if (timeline().length) { <span class="cnt" aria-hidden="true">{{ timeline().length }}</span> }
          @if (t.isReporter && t.draft) { <span class="due" aria-hidden="true" [title]="i18n.t('Due now')"></span> }
        </button>
      }

      <ui-dialog [(open)]="dialogOpen" [title]="i18n.t('Hold officials accountable on X')" [description]="statusText(t)"
        [closeLabel]="i18n.t('Close')" size="lg" (closed)="onDialogClosed()">
        <p class="xt-sub">{{ i18n.t('Post from your own X account with the responsible officials tagged. The thread is tracked here and escalates if the issue stays unresolved.') }}</p>
        <ol class="ladder" [attr.aria-label]="i18n.t('Escalation steps')">
          @for (st of t.stages; track st.stage) {
            <li [class.done]="st.posted" [class.due]="t.dueStage === st.stage" [class.skipped]="skipped(t, st)">
              <span class="dot" aria-hidden="true">@if (st.posted) { <svg lucideCheck class="h-2.5 w-2.5"></svg> }</span>
              <span class="lbl">{{ i18n.t(stageLabel(st.stage)) }}</span>
              <span class="when">
                @if (st.posted) { {{ i18n.t('Posted') }} }
                @else if (t.dueStage === st.stage) { {{ i18n.t('Due now') }} }
                @else if (skipped(t, st)) { {{ i18n.t('Skipped') }} }
                @else if (st.days === 0) { {{ i18n.t('Day 0') }} }
                @else { {{ st.dueAt | date: 'd MMM' }} }
              </span>
            </li>
          }
          @if (t.resolved) {
            <li [class.done]="posted('resolution')" [class.due]="t.dueStage === 'resolution'">
              <span class="dot" aria-hidden="true"><svg lucideCheck class="h-2.5 w-2.5"></svg></span>
              <span class="lbl">{{ i18n.t('Resolved') }}</span>
              <span class="when">{{ posted('resolution') ? i18n.t('Posted') : i18n.t('Due now') }}</span>
            </li>
          }
        </ol>

        @if (t.draft; as d) {
          <div class="compose">
            <ul class="tags" [attr.aria-label]="i18n.t('Officials tagged in this post')">
              @for (r of tags(); track r.handle) {
                <li [class.custom]="r.custom">
                  <span class="role">{{ r.custom ? i18n.t('Added by you') : i18n.t(roleLabel(r.role)) }}</span>
                  <a [href]="'https://x.com/' + r.handle" target="_blank" rel="noopener noreferrer">{{ '@' + r.handle }}</a>
                  @if (r.sourceUrl) {
                    <a class="src" [href]="r.sourceUrl" target="_blank" rel="noopener noreferrer" [attr.aria-label]="i18n.t('Where this account is verified')" [title]="i18n.t('Where this account is verified')"><svg lucideBadgeCheck class="h-3.5 w-3.5"></svg></a>
                  }
                  @if (!r.custom && signedIn()) {
                    <button hlmBtn variant="ghost" size="icon-xs" type="button" class="chip-btn" (click)="openFeedback('wrong', r)" [title]="i18n.t('Wrong account?')" [attr.aria-label]="i18n.t('Report a wrong account:') + ' @' + r.handle"><svg lucideFlag class="h-3 w-3"></svg></button>
                  }
                  <button hlmBtn variant="ghost" size="icon-xs" type="button" class="chip-btn" (click)="removeTag(r.handle)" [attr.aria-label]="i18n.t('Remove from this post:') + ' @' + r.handle" [title]="i18n.t('Remove from this post')"><svg lucideX class="h-3 w-3"></svg></button>
                </li>
              }
            </ul>
            <form class="add-tag" (ngSubmit)="addTag()">
              <label class="sr-only" for="xt-add">{{ i18n.t('Add an official’s X handle') }}</label>
              <span class="at" aria-hidden="true">@</span>
              <input id="xt-add" hlmInput name="add" [(ngModel)]="newTag" [placeholder]="i18n.t('Add an official’s X handle')" autocomplete="off" maxlength="16" />
              <ui-button type="submit" variant="outline" [disabled]="!newTag.trim()">{{ i18n.t('Add') }}</ui-button>
            </form>
            @if (tagError()) { <p class="err small" role="alert">{{ tagError() }}</p> }
            @if (lastCustom() && signedIn()) {
              <p class="hint">{{ i18n.t('Is') }} <strong>{{ '@' + lastCustom() }}</strong> {{ i18n.t('an official’s account?') }}
                <button hlmBtn variant="link" type="button" class="link-btn" (click)="openFeedback('missing', null, lastCustom())">{{ i18n.t('Tell us whose, so we can tag it for everyone') }}</button></p>
            }
            @if (t.missing.length) {
              <div class="missing">
                <span>{{ i18n.t('No verified X account on record yet for:') }}</span>
                @for (m of t.missing; track m.role + m.label) {
                  <span class="miss">{{ m.label }}
                    @if (signedIn()) { <button hlmBtn variant="link" type="button" class="link-btn" (click)="openFeedback('missing', m)">{{ i18n.t('Suggest their handle') }}</button> }
                  </span>
                }
              </div>
            }
            @if (feedback(); as fb) {
              <form class="feedback" (ngSubmit)="sendFeedback()" [attr.aria-label]="i18n.t('Suggest an X handle')">
                <p class="fb-title">{{ fb.kind === 'wrong' ? i18n.t('Report a wrong account:') + ' @' + fb.currentHandle : i18n.t('Suggest an official’s X handle') }}</p>
                @if (fb.kind === 'missing') {
                  <label>{{ i18n.t('Whose account is it?') }}
                    <select hlmSelect name="fbOffice" [(ngModel)]="fbOffice">
                      @for (m of t.missing; track m.role + m.label) { <option [value]="m.role + '|' + m.label">{{ m.label }}</option> }
                      <option value="other|">{{ i18n.t('Someone else') }}</option>
                    </select>
                  </label>
                  @if (fbOffice.startsWith('other|')) {
                    <label>{{ i18n.t('Office or official') }}<input hlmInput name="fbOther" [(ngModel)]="fbOther" maxlength="120" [placeholder]="i18n.t('e.g. Zone 6 Assistant Engineer, GCC')" /></label>
                  }
                }
                <label>{{ fb.kind === 'wrong' ? i18n.t('Correct handle (if you know it)') : i18n.t('X handle') }}<input hlmInput name="fbHandle" [(ngModel)]="fbHandle" maxlength="16" placeholder="@handle" autocomplete="off" /></label>
                <label>{{ i18n.t('Where did you see it? (optional link)') }}<input hlmInput name="fbSource" type="url" [(ngModel)]="fbSource" placeholder="https://" /></label>
                <label>{{ i18n.t('Note (optional)') }}<input hlmInput name="fbNote" [(ngModel)]="fbNote" maxlength="500" /></label>
                <div class="actions">
                  <ui-button type="submit" variant="secondary" [loading]="busy()">{{ i18n.t('Send to NammaTN') }}</ui-button>
                  <ui-button variant="ghost" (click)="feedback.set(null)">{{ i18n.t('Cancel') }}</ui-button>
                </div>
                <p class="fine">{{ i18n.t('Our team checks every suggestion against official sources before anyone is tagged automatically.') }}</p>
              </form>
            }

            <div class="compose-grid" [class.no-image]="!imageUrl()">
              <div class="compose-text">
                <label class="sr-only" for="xt-text">{{ i18n.t('Post text') }}</label>
                <textarea id="xt-text" hlmInput rows="5" [ngModel]="text()" (ngModelChange)="text.set($event)" aria-describedby="xt-count"></textarea>
                <div class="compose-meta">
                  <span id="xt-count" [class.over]="weight() > limit">{{ weight() }}/{{ limit }}</span>
                  <span class="link">+ {{ d.url }}</span>
                </div>
              </div>
              @if (imageUrl(); as img) {
                <figure class="card-preview">
                  <img [src]="img" [alt]="i18n.t('NammaTN image for this post')" width="1080" height="1350" />
                  <figcaption>{{ canShareFiles() ? i18n.t('This image is attached when you share to the X app.') : i18n.t('Download this image and add it to your post on X.') }}</figcaption>
                </figure>
              }
            </div>
            <p class="fine">{{ i18n.t('You post from your own account and are responsible for what you say. Keep it factual and leave out personal details. A post on X is not an official complaint or receipt.') }}</p>

            @if (signedIn()) {
              <form class="link-back" [class.highlight]="opened()" (ngSubmit)="record()">
                <label for="xt-url">{{ opened() ? i18n.t('Posted? Paste the link to your post so it is tracked here') : i18n.t('Already posted? Paste the link to your post') }}</label>
                <div class="row">
                  <input id="xt-url" hlmInput type="url" inputmode="url" name="url" [(ngModel)]="postUrl" placeholder="https://x.com/you/status/…" autocomplete="off" />
                  <ui-button type="submit" variant="secondary" [loading]="busy()" [disabled]="!postUrl.trim()">{{ i18n.t('Save link') }}</ui-button>
                </div>
              </form>
            } @else {
              <p class="fine"><a [routerLink]="['/login']" [queryParams]="{ returnUrl: '/issues/' + t.issueId }">{{ i18n.t('Sign in') }}</a> {{ i18n.t('to link your post so it is tracked on this page.') }}</p>
            }
          </div>
        }

        @if (error()) { <p class="err" role="alert">{{ error() }}</p> }
        @if (notice()) { <p class="ok" role="status">{{ notice() }}</p> }

        @if (timeline().length) {
          <h3 class="tl-title">{{ i18n.t('On X') }} <span class="count">{{ t.posts.length }} {{ i18n.t('posts') }} · {{ t.responses.length }} {{ i18n.t('official responses') }}</span></h3>
          <ol class="timeline">
            @for (p of shownTimeline(); track p.stage + p.id) {
              <li class="post" [class.official]="p.official">
                <div class="post-head">
                  <span class="badge" [class.badge-official]="p.official">{{ p.official ? (p.officialLabel || i18n.t('Official response')) : i18n.t(stageLabel(p.stage)) }}</span>
                  <span class="who">{{ p.authorName || p.authorHandle }} <span class="h">{{ '@' + p.authorHandle }}</span></span>
                  @if (p.byReporter) { <span class="rep">{{ i18n.t('Reporter') }}</span> }
                  <time [attr.datetime]="p.recordedAt">{{ p.recordedAt | date: 'd MMM y' }}</time>
                </div>
                @if (p.text) { <p class="post-text" [attr.lang]="null">{{ p.text }}</p> }
                <div class="post-foot">
                  <a [href]="p.url" target="_blank" rel="noopener noreferrer">{{ i18n.t('View on X') }} <svg lucideArrowUpRight class="h-3.5 w-3.5"></svg></a>
                  @if (p.canRemove) {
                    <button hlmBtn variant="ghost" size="xs" type="button" class="rm" (click)="remove(p)" [disabled]="busy()"><svg lucideTrash2 class="h-3.5 w-3.5"></svg> {{ i18n.t('Remove link') }}</button>
                  } @else {
                    <!-- App Store 1.2 / Play UGC: third-party X text shown in-app must be reportable. -->
                    <app-report-content-button [targetType]="p.stage === 'response' ? 'x_response' : 'x_post'" [targetId]="p.id" [returnUrl]="'/issues/' + t.issueId" />
                  }
                </div>
              </li>
            }
          </ol>
          @if (timeline().length > collapsedCount) {
            <button hlmBtn variant="link" type="button" class="link-btn more" (click)="showAll.set(!showAll())" [attr.aria-expanded]="showAll()">
              {{ showAll() ? i18n.t('Show fewer') : i18n.t('Show all') + ' (' + timeline().length + ')' }}
            </button>
          }
        }

        @if (t.eligible && t.posts.length && signedIn()) {
          @if (!showReply()) {
            <p class="xt-links"><button hlmBtn variant="link" type="button" class="link-btn" (click)="openReply()">{{ i18n.t('Did an official reply on X? Add their reply') }}</button></p>
          } @else {
            <form class="link-back resp" (ngSubmit)="recordResponse()">
              <label for="xt-resp">{{ i18n.t('Did an official reply on X? Paste the link to their reply') }}</label>
              <div class="row">
                <input id="xt-resp" hlmInput type="url" inputmode="url" name="resp" [(ngModel)]="responseUrl" placeholder="https://x.com/official/status/…" autocomplete="off" />
                <ui-button type="submit" variant="secondary" [loading]="busy()" [disabled]="!responseUrl.trim()">{{ i18n.t('Record reply') }}</ui-button>
              </div>
              <p class="fine">{{ i18n.t('Only replies from a known official X account can be recorded as a response.') }}</p>
            </form>
          }
        }
        @if (t.draft) {
          <div uiDialogFooter>
            <ui-button variant="ghost" (click)="copy()">
              @if (copied()) { <svg lucideCheck class="h-4 w-4"></svg> {{ i18n.t('Copied') }} } @else { <svg lucideCopy class="h-4 w-4"></svg> {{ i18n.t('Copy text') }} }
            </ui-button>
            @if (canShareFiles() && imageFile()) {
              <ui-button variant="outline" (click)="openX()" [disabled]="weight() > limit || !cardReady()">{{ i18n.t('Text only') }} <svg lucideArrowUpRight class="h-4 w-4"></svg></ui-button>
              <ui-button (click)="shareWithImage()" [disabled]="weight() > limit || !cardReady()" [loading]="!cardReady()">
                <svg lucideShare2 class="h-4 w-4"></svg> {{ i18n.t('Post on X with image') }}
              </ui-button>
            } @else {
              @if (imageUrl(); as img) {
                <a class="dl" [href]="img" [attr.download]="'nammatn-issue-' + t.issueId + '.png'"><svg lucideDownload class="h-4 w-4"></svg> {{ i18n.t('Download image') }}</a>
              }
              <ui-button (click)="openX()" [disabled]="weight() > limit || !cardReady()" [loading]="!cardReady()">{{ i18n.t('Post on X') }} <svg lucideArrowUpRight class="h-4 w-4"></svg></ui-button>
            }
          </div>
        }
      </ui-dialog>
    }
  `,
  styles: [`
    :host { display: contents; }
    /* Trigger: matches the Follow/Share buttons in the issue's action row. */
    /* hlmBtn outline; unlayered CSS only adds the trigger's badge anchoring. */
    .x-btn { position: relative; }
    .x-btn .xm { font-size: 0.9rem; font-weight: 800; color: var(--text-primary); }
    .x-btn .cnt { min-width: 1.2rem; padding: 0 0.35rem; border-radius: 999px; background: var(--surface-muted); color: var(--text-primary); font-size: 0.72rem; text-align: center; }
    .x-btn .due { position: absolute; top: -0.2rem; right: -0.2rem; width: 0.6rem; height: 0.6rem; border-radius: 999px; background: var(--brand); border: 2px solid var(--surface-card); }
    .xt-sub { margin: 0; font-size: 0.78rem; line-height: 1.5; color: var(--text-muted); }
    .ladder { display: flex; flex-wrap: wrap; gap: 0.35rem; list-style: none; margin: 0.6rem 0 1rem; padding: 0; }
    .ladder li { display: inline-flex; align-items: center; gap: 0.3rem; padding: 0.2rem 0.55rem 0.2rem 0.3rem; border: 1px solid var(--border-soft); border-radius: 999px; background: var(--surface-muted); font-size: 0.72rem; }
    .ladder .dot { display: grid; place-items: center; width: 0.95rem; height: 0.95rem; border-radius: 999px; border: 1.5px solid var(--border-strong); color: var(--text-inverse); }
    .ladder .lbl { font-weight: 650; color: var(--text-primary); }
    .ladder .when { color: var(--text-muted); }
    .ladder li.done .dot { background: var(--status-resolved-fg); border-color: var(--status-resolved-fg); }
    .ladder li.due { border-color: var(--brand); background: var(--brand-soft); }
    .ladder li.due .dot { border-color: var(--brand); }
    .ladder li.due .when { color: var(--text-brand); font-weight: 650; }
    .ladder li.skipped { opacity: 0.6; }
    .xt-links { display: flex; flex-wrap: wrap; gap: 0.3rem 1rem; margin: 0.8rem 0 0; font-size: 0.8rem; }
    .compose { display: grid; gap: 0.65rem; }
    .tags { display: flex; flex-wrap: wrap; gap: 0.4rem; list-style: none; margin: 0; padding: 0; }
    .tags li { display: inline-flex; align-items: center; gap: 0.35rem; padding: 0.25rem 0.55rem; border: 1px solid var(--border-default); border-radius: 999px; font-size: 0.78rem; background: var(--surface-page); }
    .tags .role { color: var(--text-muted); }
    .tags a { color: var(--text-brand); text-decoration: none; font-weight: 600; }
    .tags a.src { color: var(--status-verified-fg); display: inline-flex; }
    .tags li.custom { border-style: dashed; }
    .chip-btn { width: 1.2rem; height: 1.2rem; border-radius: 999px; color: var(--text-muted); }
    .add-tag { display: flex; gap: 0.4rem; align-items: center; }
    .add-tag .at { color: var(--text-muted); font-weight: 700; }
    .add-tag input { flex: 1; min-width: 0; max-width: 18rem; }
    .hint { margin: 0; font-size: 0.78rem; color: var(--text-secondary); }
    /* hlmBtn link, flowed inline in a sentence. */
    .link-btn { display: inline; height: auto; padding: 0; font: inherit; white-space: normal; text-align: left; text-decoration: underline; }
    .missing { display: flex; flex-wrap: wrap; gap: 0.3rem 0.8rem; margin: 0; font-size: 0.76rem; color: var(--text-muted); }
    .missing .miss { display: inline-flex; gap: 0.35rem; color: var(--text-secondary); }
    .feedback { display: grid; gap: 0.5rem; padding: 0.8rem; border: 1px solid var(--border-default); border-radius: 0.6rem; background: var(--surface-muted); }
    .feedback label { display: grid; gap: 0.25rem; font-size: 0.78rem; font-weight: 600; color: var(--text-secondary); }
    .fb-title { margin: 0; font-weight: 700; font-size: 0.85rem; }
    .err.small { margin: 0; font-size: 0.76rem; }
    .compose-grid { display: grid; grid-template-columns: minmax(0, 1fr) 8.5rem; gap: 0.75rem; align-items: start; }
    .compose-grid.no-image { grid-template-columns: minmax(0, 1fr); }
    .compose-text { display: grid; gap: 0.3rem; }
    textarea { resize: vertical; min-height: 7rem; line-height: 1.5; }
    .compose-meta { display: flex; justify-content: space-between; gap: 0.5rem; font-size: 0.75rem; color: var(--text-muted); }
    .compose-meta .over { color: var(--status-critical-fg); font-weight: 700; }
    .compose-meta .link { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .actions { display: flex; flex-wrap: wrap; gap: 0.5rem; align-items: center; }
    .dl { display: inline-flex; align-items: center; gap: 0.4rem; padding: 0.5rem 0.9rem; border: 1px solid var(--border-strong); border-radius: 0.5rem; font-size: 0.875rem; font-weight: 600; color: var(--text-secondary); text-decoration: none; background: var(--surface-card); }
    .dl:hover { background: var(--surface-hover); color: var(--text-primary); }
    .card-preview { margin: 0; display: grid; gap: 0.35rem; }
    .card-preview img { width: 100%; height: auto; border-radius: 0.45rem; border: 1px solid var(--border-default); box-shadow: 0 1px 3px rgb(0 0 0 / 0.08); }
    .card-preview figcaption { font-size: 0.7rem; color: var(--text-muted); line-height: 1.4; }
    .fine { margin: 0; font-size: 0.75rem; line-height: 1.5; color: var(--text-muted); }
    .fine a { color: var(--text-brand); }
    .link-back { display: grid; gap: 0.35rem; padding-top: 0.65rem; border-top: 1px solid var(--border-soft); }
    .link-back.resp { margin-top: 0.9rem; }
    .link-back.highlight { padding: 0.65rem 0.75rem; border: 1px solid var(--brand); border-radius: 0.6rem; background: var(--brand-soft); }
    .link-back label { font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); }
    .link-back .row { display: flex; gap: 0.5rem; align-items: center; }
    .link-back .row input { flex: 1; min-width: 0; }
    .err { margin: 0.7rem 0 0; font-size: 0.82rem; color: var(--status-critical-fg); }
    .ok { margin: 0.7rem 0 0; font-size: 0.82rem; color: var(--status-resolved-fg); }
    .tl-title { margin: 1.1rem 0 0.45rem; padding-top: 0.9rem; border-top: 1px solid var(--border-soft); font-size: 0.85rem; font-weight: 700; display: flex; align-items: baseline; gap: 0.5rem; flex-wrap: wrap; }
    .tl-title .count { font-weight: 500; font-size: 0.74rem; color: var(--text-muted); }
    .timeline { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.45rem; }
    .post { padding: 0.6rem 0.75rem; border: 1px solid var(--border-soft); border-radius: 0.7rem; background: var(--surface-page); }
    .post.official { border-color: var(--status-verified-border); background: var(--status-verified-bg); }
    .post-head { display: flex; flex-wrap: wrap; align-items: center; gap: 0.4rem; font-size: 0.74rem; color: var(--text-muted); }
    .badge { padding: 0.05rem 0.45rem; border-radius: 999px; background: var(--surface-muted); color: var(--text-secondary); font-weight: 650; }
    .badge-official { background: var(--status-verified-fg); color: var(--text-inverse); }
    .who { color: var(--text-primary); font-weight: 600; }
    .who .h { color: var(--text-muted); font-weight: 400; }
    .rep { color: var(--text-brand); font-weight: 600; }
    time { margin-left: auto; }
    .post-text { margin: 0.35rem 0; font-size: 0.83rem; line-height: 1.5; white-space: pre-wrap; overflow-wrap: anywhere; display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
    .post-foot { display: flex; gap: 0.8rem; align-items: center; font-size: 0.74rem; }
    .post-foot a { display: inline-flex; align-items: center; gap: 0.2rem; color: var(--text-brand); text-decoration: none; }
    .rm { color: var(--text-muted); }
    .rm:hover { color: var(--status-critical-fg); }
    .more { margin-top: 0.45rem; font-size: 0.78rem; }
    @media (max-width: 560px) {
      .compose-grid { grid-template-columns: minmax(0, 1fr) 6rem; }
      .link-back .row { flex-direction: column; align-items: stretch; }
    }
  `],
})
export class IssueXTrackerComponent {
  readonly issueId = input.required<number>();
  /** Issue facts for the branded image (title, photo, place, status…). */
  readonly card = input<ShareCardData | null>(null);
  /** Officials' verified X accounts for this report, for the page's authority card. */
  readonly authorities = output<XRecipient[]>();
  readonly i18n = inject(I18nService);
  private readonly api = inject(SocialService);
  private readonly auth = inject(AuthService);
  private readonly cards = inject(ShareCardService);
  private readonly uploads = inject(UploadService);
  private readonly browser = isPlatformBrowser(inject(PLATFORM_ID));

  readonly state = signal<XTracker | null>(null);
  readonly text = signal('');
  readonly busy = signal(false);
  readonly error = signal('');
  readonly notice = signal('');
  readonly copied = signal(false);
  readonly opened = signal(false);
  readonly signedIn = computed(() => !!this.auth.user());
  /** Portrait image attached to the post (blob URL for preview/download). */
  readonly imageFile = signal<File | null>(null);
  readonly imageUrl = signal<string | null>(null);
  /** False while the reporter's link-preview card is uploading (so X fetches the new card). */
  readonly cardReady = signal(true);
  readonly canShareFiles = signal(false);
  private renderKey = '';
  readonly limit = X_LIMIT;
  readonly weight = computed(() => xWeightedLength(this.text().trim()) + 1 + X_LINK_WEIGHT);
  readonly timeline = computed<XPost[]>(() => {
    const t = this.state();
    if (!t) return [];
    return [...t.posts, ...t.responses].sort((a, b) => a.recordedAt.localeCompare(b.recordedAt));
  });
  postUrl = '';
  responseUrl = '';
  /** The composer lives in a dialog so the issue stays the focus of the page. */
  readonly dialogOpen = signal(false);
  /** The "record an official reply" form inside the dialog. */
  readonly showReply = signal(false);
  /** Long threads show the latest posts until expanded. */
  readonly collapsedCount = 2;
  readonly showAll = signal(false);
  readonly shownTimeline = computed(() => (this.showAll() ? this.timeline() : this.timeline().slice(-this.collapsedCount)));
  /** Editable tag chips: researched recipients plus handles the citizen adds. */
  readonly tags = signal<Tag[]>([]);
  readonly tagError = signal('');
  readonly lastCustom = signal('');
  newTag = '';
  /** Inline "suggest / report a handle" form. */
  readonly feedback = signal<{ kind: 'missing' | 'wrong'; currentHandle?: string } | null>(null);
  fbOffice = '';
  fbOther = '';
  fbHandle = '';
  fbSource = '';
  fbNote = '';

  constructor() {
    effect((onCleanup) => {
      const id = this.issueId();
      const lang = this.i18n.lang();
      this.auth.user(); // reload when the session changes (personalised draft)
      if (!this.browser || !id) return;
      const sub = this.api.tracker(id, lang === 'ta' ? 'ta' : 'en').subscribe({
        next: (t) => this.apply(t),
        error: () => { this.state.set(null); this.authorities.emit([]); },
      });
      onCleanup(() => sub.unsubscribe());
    });
  }

  /** Escalation stage the share card shows (matches the server's link version). */
  private cardStage(t: XTracker): string {
    return t.dueStage || (t.resolved ? 'resolution' : 'initial');
  }

  private accountability(t: XTracker): ShareCardAccountability {
    const stage = this.cardStage(t);
    const day = `${this.i18n.t('Day')} ${t.ageDays}`;
    const headline: Record<string, string> = {
      initial: this.i18n.t('Reported · responsible officials tagged'),
      followup: `${day} · ${this.i18n.t('Still unresolved')}`,
      escalation_minister: `${day} · ${this.i18n.t('Escalated to the Minister')}`,
      escalation_cm: `${day} · ${this.i18n.t("Escalated to the CM's Office")}`,
      resolution: this.i18n.t('Resolved'),
    };
    const steps: ShareCardAccountability['steps'] = t.stages.map((st) => ({
      label: this.i18n.t(this.stageLabel(st.stage)),
      state: st.stage === stage ? 'now' : st.posted ? 'done' : 'next',
    }));
    if (t.resolved) steps.push({ label: this.i18n.t('Resolved'), state: 'now' });
    return { headline: headline[stage] ?? headline['initial'], steps, tagged: this.tags().length ? this.tags().map((x) => x.handle) : t.draft?.mentions ?? [] };
  }

  /** Render the post image (and, for the reporter, upload the link-preview card). */
  private async render(t: XTracker): Promise<void> {
    const base = this.card();
    const d = t.draft;
    if (!this.browser || !base || !d || !t.eligible) return;
    const key = [t.issueId, this.cardStage(t), this.tags().map((x) => x.handle).join(','), this.i18n.lang(), base.photoUrl ?? ''].join('|');
    if (key === this.renderKey) return;
    this.renderKey = key;
    const data: ShareCardData = { ...base, url: d.url, accountability: this.accountability(t) };
    const blob = await this.cards.generate(data);
    if (key !== this.renderKey) return;
    const old = this.imageUrl();
    if (old) URL.revokeObjectURL(old);
    if (blob) {
      const file = new File([blob], `nammatn-issue-${t.issueId}.png`, { type: 'image/png' });
      this.imageFile.set(file);
      this.imageUrl.set(URL.createObjectURL(blob));
      const nav = navigator as Navigator & { canShare?: (d: ShareData) => boolean };
      try { this.canShareFiles.set(!!nav.canShare?.({ files: [file] })); } catch { this.canShareFiles.set(false); }
    } else {
      this.imageFile.set(null);
      this.imageUrl.set(null);
    }
    // The reporter refreshes the link-preview card when the stage moves on.
    if (t.isReporter && t.cardStage !== this.cardStage(t)) {
      this.cardReady.set(false);
      const stop = setTimeout(() => this.cardReady.set(true), 8000); // never block posting for long
      try {
        const og = await this.cards.generateLandscape(data);
        if (og) {
          const url = await this.uploads.uploadPhoto(new File([og], `nammatn-card-${t.issueId}.png`, { type: 'image/png' }));
          await new Promise<void>((resolve) => this.api.setCard(t.issueId, url, this.cardStage(t)).subscribe({ next: () => resolve(), error: () => resolve() }));
        }
      } catch { /* the photo/brand fallback card still works */ }
      clearTimeout(stop);
      this.cardReady.set(true);
    }
  }

  async shareWithImage(): Promise<void> {
    const d = this.state()?.draft;
    const file = this.imageFile();
    if (!d || !file || this.weight() > X_LIMIT) return;
    try {
      await navigator.share({ files: [file], text: `${this.text().trim()}\n${d.url}` });
      this.opened.set(true);
      this.logTagEdit();
    } catch { /* cancelled */ }
  }

  /** One line saying what the citizen can do now (inline card + dialog). */
  headline(t: XTracker): string {
    const d = t.draft;
    if (!t.isReporter) return this.i18n.t('Add your voice: post that this affects you too');
    if (!d || d.stage === 'initial') return this.i18n.t('Share this report on X');
    if (d.stage === 'resolution') return this.i18n.t('Close the loop: share that it was resolved');
    return `${this.i18n.t('Day')} ${t.ageDays} · ${this.i18n.t('still unresolved, time to escalate')}`;
  }

  /** Dialog subtitle: what the viewer can do now, or why they can't. */
  statusText(t: XTracker): string {
    if (!t.eligible) return this.i18n.t('Confidential, private or disputed reports are not prepared for X, to protect reporters.');
    if (t.draft) return this.headline(t);
    if (t.isReporter && t.nextStage) {
      const when = new Date(t.nextStage.dueAt).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short' });
      return `${this.i18n.t('Next:')} ${this.i18n.t(this.stageLabel(t.nextStage.stage))} · ${when}. ${this.i18n.t('We will remind you when it is time to post again.')}`;
    }
    return this.i18n.t('Posts about this report on X, with replies from officials.');
  }

  openComposer(): void {
    this.error.set('');
    this.notice.set('');
    this.dialogOpen.set(true);
  }

  openReply(): void {
    this.error.set('');
    this.showReply.set(true);
    this.dialogOpen.set(true);
  }

  onDialogClosed(): void {
    this.feedback.set(null);
    this.showReply.set(false);
    this.error.set('');
    this.notice.set('');
  }

  /** A past step that was never posted because a later one came due. */
  skipped(t: XTracker, st: XStage): boolean {
    return !st.posted && t.dueStage !== st.stage && st.days > 0 && Date.parse(st.dueAt) < Date.now();
  }

  removeTag(handle: string): void {
    this.tags.update((ts) => ts.filter((x) => x.handle.toLowerCase() !== handle.toLowerCase()));
    this.text.update((txt) => removeMention(txt, handle));
    if (this.lastCustom().toLowerCase() === handle.toLowerCase()) this.lastCustom.set('');
    this.rerender();
  }

  addTag(): void {
    const h = this.newTag.trim().replace(/^@/, '');
    this.tagError.set('');
    if (!h) { this.newTag = ''; return; } // Enter on an empty field is a no-op
    if (!/^[A-Za-z0-9_]{1,15}$/.test(h)) { this.tagError.set(this.i18n.t(ERROR_TEXT['x_bad_handle'])); return; }
    if (this.tags().some((x) => x.handle.toLowerCase() === h.toLowerCase())) { this.newTag = ''; return; }
    const existing = this.tags().map((x) => x.handle);
    this.tags.update((ts) => [...ts, { handle: h, role: 'custom', label: '', custom: true }]);
    this.text.update((txt) => insertMention(txt, h, existing));
    this.newTag = '';
    this.lastCustom.set(h);
    this.rerender();
  }

  openFeedback(kind: 'missing' | 'wrong', r: XRecipient | Tag | null, handle = ''): void {
    const t = this.state();
    this.feedback.set({ kind, currentHandle: kind === 'wrong' ? r?.handle : undefined });
    const first = t?.missing[0];
    this.fbOffice = kind === 'missing' && r && 'role' in r && r.role !== 'custom' ? `${r.role}|${r.label}` : first && !handle ? `${first.role}|${first.label}` : 'other|';
    this.fbOther = '';
    this.fbHandle = handle;
    this.fbSource = '';
    this.fbNote = '';
  }

  sendFeedback(): void {
    const t = this.state();
    const fb = this.feedback();
    if (!t || !fb || this.busy()) return;
    const [role, ...rest] = this.fbOffice.split('|');
    const label = role === 'other' ? this.fbOther.trim() : rest.join('|');
    const body = fb.kind === 'wrong'
      ? { kind: 'wrong' as const, currentHandle: fb.currentHandle ?? '', handle: this.fbHandle, sourceUrl: this.fbSource.trim(), note: this.fbNote }
      : { kind: 'missing' as const, officeRole: role, officeLabel: label, handle: this.fbHandle, sourceUrl: this.fbSource.trim(), note: this.fbNote };
    this.busy.set(true);
    this.error.set('');
    this.notice.set('');
    this.api.suggestHandle(t.issueId, body).subscribe({
      next: () => { this.busy.set(false); this.feedback.set(null); this.lastCustom.set(''); this.notice.set(this.i18n.t('Thank you. Our team will check it against official sources.')); },
      error: (e) => { this.busy.set(false); this.error.set(this.errorText(e)); },
    });
  }

  /** Record which tags the citizen kept/added when they press Post (signed-in only). */
  private logTagEdit(): void {
    const t = this.state();
    if (!t?.draft || !this.signedIn()) return;
    this.api.tagEdit(t.issueId, t.draft.stage, this.tags().map((x) => x.handle)).subscribe({ error: () => undefined });
  }

  private errorText(e: { error?: { error?: string; code?: string } }): string {
    const key = e.error?.code ? ERROR_TEXT[e.error.code] : undefined;
    return key ? this.i18n.t(key) : e.error?.error || this.i18n.t('That did not work. Check the link and try again.');
  }

  private rerenderTimer: ReturnType<typeof setTimeout> | undefined;
  private rerender(): void {
    clearTimeout(this.rerenderTimer);
    this.rerenderTimer = setTimeout(() => { const t = this.state(); if (t) void this.render(t); }, 400);
  }

  stageLabel(stage: string): string { return STAGE_LABELS[stage] ?? stage; }
  roleLabel(role: string): string { return X_ROLE_LABELS[role] ?? role; }
  posted(stage: string): boolean { return !!this.state()?.posts.some((p) => p.stage === stage); }
  missingLabels(m: XRecipient[]): string { return m.map((r) => r.label).join(' · '); }

  openX(): void {
    const d = this.state()?.draft;
    if (!d || this.weight() > X_LIMIT) return;
    const q = new URLSearchParams({ text: this.text().trim(), url: d.url });
    if (d.inReplyTo) q.set('in_reply_to', d.inReplyTo);
    window.open('https://x.com/intent/post?' + q.toString(), '_blank', 'noopener,noreferrer');
    this.opened.set(true);
    this.logTagEdit();
  }

  copy(): void {
    const d = this.state()?.draft;
    if (!d) return;
    void navigator.clipboard?.writeText(`${this.text().trim()} ${d.url}`).then(() => {
      this.copied.set(true);
      setTimeout(() => this.copied.set(false), 2000);
    });
  }

  record(): void {
    const t = this.state();
    const url = this.postUrl.trim();
    if (!t || !url || this.busy()) return;
    this.run(this.api.recordPost(t.issueId, url, t.draft?.stage ?? 'initial'), this.i18n.t('Your post is linked. Thank you for keeping this visible.'), () => (this.postUrl = ''));
  }

  recordResponse(): void {
    const t = this.state();
    const url = this.responseUrl.trim();
    if (!t || !url || this.busy()) return;
    this.run(this.api.recordResponse(t.issueId, url), this.i18n.t('Official reply recorded.'), () => (this.responseUrl = ''));
  }

  remove(p: XPost): void {
    const t = this.state();
    if (!t || this.busy()) return;
    this.run(this.api.remove(t.issueId, p.stage === 'response' ? 'responses' : 'posts', p.id), this.i18n.t('Link removed.'));
  }

  private scrolled = false;

  private apply(raw: XTracker): void {
    // Older servers sent null for empty lists; one null here used to throw in
    // the template and stop the whole issue page from re-rendering.
    const t: XTracker = { ...raw, stages: raw.stages ?? [], missing: raw.missing ?? [], authorities: raw.authorities ?? [], posts: raw.posts ?? [], responses: raw.responses ?? [] };
    this.state.set(t);
    // Arriving from "Share on X" (/issues/{id}#x): bring the card into view
    // once it exists (the router's anchor scroll ran before it loaded).
    if (!this.scrolled && this.browser && location.hash === '#x') {
      this.scrolled = true;
      setTimeout(() => {
        if (t.eligible || t.posts.length) this.openComposer();
      }, 50);
    }
    this.authorities.emit(t.authorities ?? []);
    this.text.set(t.draft?.text ?? '');
    this.tags.set((t.draft?.recipients ?? []).filter((r) => !!r.handle).map((r) => ({ handle: r.handle!, role: r.role, label: r.label, sourceUrl: r.sourceUrl, custom: false })));
    this.lastCustom.set('');
    this.feedback.set(null);
    void this.render(t);
  }

  private run(action: import('rxjs').Observable<unknown>, ok: string, after?: () => void): void {
    this.busy.set(true);
    this.error.set('');
    this.notice.set('');
    action.subscribe({
      next: () => {
        after?.();
        this.opened.set(false);
        this.showReply.set(false);
        this.notice.set(ok);
        const t = this.state();
        if (!t) { this.busy.set(false); return; }
        this.api.tracker(t.issueId, this.i18n.lang() === 'ta' ? 'ta' : 'en').subscribe({
          next: (n) => { this.apply(n); this.busy.set(false); },
          error: () => this.busy.set(false),
        });
      },
      error: (e: { error?: { error?: string; code?: string } }) => {
        this.busy.set(false);
        this.error.set(this.errorText(e));
      },
    });
  }
}
