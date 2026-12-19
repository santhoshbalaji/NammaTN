import { Injectable, inject } from '@angular/core';
import { I18nService } from '../i18n/i18n.service';

/** The data drawn onto a shareable public issue record. */
export interface ShareCardData {
  issueId?: number | string;
  title: string;
  description?: string;
  photoUrl?: string;
  categoryName?: string;
  statusLabel?: string;
  /** A CSS colour or design-token var(), resolved before it reaches canvas. */
  statusColor?: string;
  district?: string;
  constituency?: string;
  /** Public classification only; this must never be presented as proof of routing. */
  department?: string;
  url: string;
  /** X accountability context: makes each escalation's image distinct. */
  accountability?: ShareCardAccountability;
}

export interface ShareCardAccountability {
  /** e.g. "Day 15 · Escalated to the Minister" (already translated). */
  headline: string;
  steps: { label: string; state: 'done' | 'now' | 'next' }[];
  /** X handles tagged in the post, without '@'. */
  tagged: string[];
}

/**
 * Builds a consistent 1080 × 1350 social image in the browser. The card is a
 * citizen-facing public record: it deliberately separates issue evidence from
 * contextual department/area data and states that no official referral or
 * acknowledgement has happened through NammaTN.
 */
@Injectable({ providedIn: 'root' })
export class ShareCardService {
  private readonly i18n = inject(I18nService);

  async generate(d: ShareCardData): Promise<Blob | null> {
    const W = 1080;
    const H = 1350; // 4:5 — consistent in social feeds with or without a photo.
    const canvas = document.createElement('canvas');
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    if (!ctx) return null;

    await this.readyFonts();

    const ink = this.cssColor('var(--stone-950)');
    const frame = this.cssColor('var(--text-primary)');
    const paper = this.cssColor('var(--surface-card)');
    const surface = this.cssColor('var(--surface-muted)');
    const textPrimary = this.cssColor('var(--text-primary)');
    const textSecondary = this.cssColor('var(--text-secondary)');
    const textMuted = this.cssColor('var(--text-muted)');
    const inverse = this.cssColor('var(--text-inverse)');
    const border = this.cssColor('var(--border-default)');
    const brand = this.cssColor('var(--brand-fill)');
    const brandStrong = this.cssColor('var(--brand-fill-hover)');
    const accent = this.cssColor('var(--civic-mid)');
    const accentSoft = this.cssColor('var(--civic-soft)');
    const status = this.cssColor(d.statusColor || 'var(--status-pending-fg)', brand);

    const cardX = 28;
    const cardY = 28;
    const cardW = W - cardX * 2;
    const cardH = H - cardY * 2;
    const x = 76;
    const right = W - x;
    const contentW = right - x;

    // A dark outer frame keeps the exported image legible against any feed.
    ctx.fillStyle = frame;
    ctx.fillRect(0, 0, W, H);
    this.fillRoundRect(ctx, cardX, cardY, cardW, cardH, 38, paper);

    const logo = await this.loadImage('/assets/logo/logo-mark.svg?v=cs1').catch(() => null);

    // Compact registry header.
    if (logo) ctx.drawImage(logo, x, 61, 46, 46);
    const brandX = logo ? x + 60 : x;
    ctx.fillStyle = textPrimary;
    ctx.font = '800 27px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText('NammaTN', brandX, 82);
    ctx.fillStyle = textMuted;
    ctx.font = '700 16px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.i18n.t('PUBLIC ISSUE RECORD'), brandX, 106);

    const recordId = this.recordId(d);
    if (recordId) {
      ctx.textAlign = 'right';
      ctx.fillStyle = textSecondary;
      ctx.font = '800 22px "Plus Jakarta Sans", system-ui, sans-serif';
      ctx.fillText(`#${recordId}`, right, 88);
      ctx.textAlign = 'left';
    }
    ctx.fillStyle = accent;
    ctx.fillRect(x, 126, contentW, 5);

    // Evidence hero: a photo when available, otherwise a distinct civic-record
    // graphic rather than an empty square or generic gradient.
    const heroX = 56;
    const heroY = 153;
    const heroW = W - heroX * 2;
    const heroH = 310;
    const photo = d.photoUrl ? await this.loadImage(d.photoUrl).catch(() => null) : null;

    ctx.save();
    this.roundRect(ctx, heroX, heroY, heroW, heroH, 25);
    ctx.clip();

    if (photo) {
      this.drawCover(ctx, photo, heroX, heroY, heroW, heroH);
      const shade = ctx.createLinearGradient(heroX, heroY, heroX + heroW, heroY + heroH);
      shade.addColorStop(0, 'rgba(12, 14, 18, 0.84)');
      shade.addColorStop(0.58, 'rgba(12, 14, 18, 0.28)');
      shade.addColorStop(1, 'rgba(12, 14, 18, 0.08)');
      ctx.fillStyle = shade;
      ctx.fillRect(heroX, heroY, heroW, heroH);
    } else {
      const wash = ctx.createLinearGradient(heroX, heroY, heroX + heroW, heroY + heroH);
      wash.addColorStop(0, brandStrong);
      wash.addColorStop(0.64, brand);
      wash.addColorStop(1, ink);
      ctx.fillStyle = wash;
      ctx.fillRect(heroX, heroY, heroW, heroH);
      this.drawRegistryPattern(ctx, heroX, heroY, heroW, heroH, accent, inverse);
    }

    const heroTextX = heroX + 42;
    ctx.fillStyle = inverse;
    ctx.font = '800 19px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.i18n.t('CITIZEN REPORT · COMMUNITY TRACKED'), heroTextX, heroY + 61);

    ctx.fillStyle = inverse;
    ctx.font = '750 43px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    this.drawWrappedText(
      ctx,
      d.categoryName || this.i18n.t('Civic issue'),
      heroTextX,
      heroY + 120,
      photo ? heroW - 180 : heroW - 390,
      53,
      2
    );

    if (recordId) {
      ctx.textAlign = 'right';
      ctx.globalAlpha = photo ? 0.78 : 0.2;
      ctx.fillStyle = inverse;
      ctx.font = '800 102px "Plus Jakarta Sans", system-ui, sans-serif';
      ctx.fillText(`#${recordId}`, heroX + heroW - 38, heroY + 116);
      ctx.textAlign = 'left';
      ctx.globalAlpha = 1;
    }

    if (d.statusLabel) {
      const label = this.i18n.t(d.statusLabel).toUpperCase();
      ctx.font = '800 20px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
      const chipW = Math.min(ctx.measureText(label).width + 72, 360);
      this.fillRoundRect(ctx, heroTextX, heroY + heroH - 70, chipW, 43, 22, paper);
      ctx.fillStyle = status;
      ctx.beginPath();
      ctx.arc(heroTextX + 23, heroY + heroH - 48.5, 7, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = ink;
      ctx.fillText(this.ellipsize(ctx, label, chipW - 58), heroTextX + 42, heroY + heroH - 41);
    }
    ctx.restore();

    // The issue itself is the strongest element; supporting metadata stays quiet.
    let y = 529;
    ctx.fillStyle = textPrimary;
    ctx.font = '800 57px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    y = this.drawWrappedText(ctx, d.title, x, y, contentW, 68, 2) + 46;

    const place = [d.constituency, d.district].filter(Boolean).join(' · ');
    if (place) {
      ctx.fillStyle = accent;
      ctx.beginPath();
      ctx.arc(x + 8, y - 9, 8, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = textSecondary;
      ctx.font = '600 27px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
      ctx.fillText(this.ellipsize(ctx, place, contentW - 30), x + 28, y);
      y += 48;
    }

    if (d.description?.trim() && y < 806) {
      ctx.fillStyle = textSecondary;
      ctx.font = '450 28px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
      this.drawWrappedText(ctx, d.description.trim(), x, y, contentW, 40, y < 756 ? 2 : 1);
    }

    const contextY = 815;
    if (d.accountability) {
      this.drawAccountability(ctx, d.accountability, x, contextY, contentW, 250, { brand, accent, surface, border, textPrimary, textSecondary, textMuted, inverse, status });
    } else {
    // A docket-like context panel keeps the classification useful without
    // turning it into an implied service or routing state.
    const contextH = 250;
    this.fillRoundRect(ctx, x, contextY, contentW, contextH, 22, surface);
    ctx.strokeStyle = border;
    ctx.lineWidth = 2;
    this.roundRect(ctx, x, contextY, contentW, contextH, 22);
    ctx.stroke();
    this.fillRoundRect(ctx, x, contextY, 7, contextH, 4, brand);

    ctx.fillStyle = textPrimary;
    ctx.font = '800 21px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.i18n.t('ISSUE CONTEXT'), x + 32, contextY + 45);
    ctx.textAlign = 'right';
    ctx.fillStyle = brand;
    ctx.font = '800 16px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.ellipsize(ctx, this.i18n.t('NAMMATN CLASSIFICATION'), 360, false), right - 24, contextY + 45);
    ctx.textAlign = 'left';

    const colGap = 52;
    const colW = (contentW - 64 - colGap) / 2;
    const col1 = x + 32;
    const col2 = col1 + colW + colGap;
    const valueY = contextY + 132;
    this.drawContextItem(
      ctx,
      this.i18n.t('Service area'),
      d.department || d.categoryName || this.i18n.t('Not listed'),
      col1,
      contextY + 96,
      valueY,
      colW,
      brand,
      textPrimary
    );
    this.drawContextItem(
      ctx,
      this.i18n.t('Reported area'),
      place || this.i18n.t('Not listed'),
      col2,
      contextY + 96,
      valueY,
      colW,
      brand,
      textPrimary
    );
    }

    // This disclosure travels with the image when it leaves the product UI.
    const noticeY = 1085;
    const noticeH = 132;
    this.fillRoundRect(ctx, x, noticeY, contentW, noticeH, 18, accentSoft);
    this.fillRoundRect(ctx, x, noticeY, 7, noticeH, 4, accent);
    ctx.fillStyle = brand;
    ctx.font = '800 17px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.i18n.t(d.accountability ? 'POSTED BY A CITIZEN ON X' : 'NOT SENT TO AN OFFICIAL OFFICE'), x + 32, noticeY + 39);
    ctx.fillStyle = textPrimary;
    ctx.font = '600 18px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    this.drawWrappedText(
      ctx,
      this.i18n.t(d.accountability
        ? 'Officials are tagged publicly by a citizen. A post on X is not an official complaint; the community verifies progress on NammaTN.'
        : 'Published for public awareness. No department, Minister, MLA or their office has received or acknowledged this issue through NammaTN.'),
      x + 32,
      noticeY + 76,
      contentW - 64,
      26,
      3
    );

    // Quiet footer: brand/action on the left, durable public URL on the right.
    ctx.strokeStyle = border;
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(x, 1240);
    ctx.lineTo(right, 1240);
    ctx.stroke();

    if (logo) ctx.drawImage(logo, x, 1261, 42, 42);
    const footerBrandX = logo ? x + 55 : x;
    ctx.fillStyle = textPrimary;
    ctx.font = '800 23px "Plus Jakarta Sans", system-ui, sans-serif';
    ctx.fillText('NammaTN', footerBrandX, 1281);
    ctx.fillStyle = textMuted;
    ctx.font = '600 17px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.i18n.t('Open to verify or follow'), footerBrandX, 1305);

    ctx.textAlign = 'right';
    ctx.fillStyle = textSecondary;
    ctx.font = '700 20px "Plus Jakarta Sans", system-ui, sans-serif';
    ctx.fillText(this.ellipsize(ctx, this.displayUrl(d.url), 480), right, 1293);
    ctx.textAlign = 'left';

    try {
      return await new Promise((resolve) => canvas.toBlob((blob) => resolve(blob), 'image/png'));
    } catch {
      return null; // Tainted canvas (for example, a photo without CORS).
    }
  }

  /** Escalation panel: headline, step ladder and the officials tagged on X. */
  private drawAccountability(
    ctx: CanvasRenderingContext2D,
    a: ShareCardAccountability,
    x: number,
    y: number,
    w: number,
    h: number,
    c: Record<'brand' | 'accent' | 'surface' | 'border' | 'textPrimary' | 'textSecondary' | 'textMuted' | 'inverse' | 'status', string>,
  ): void {
    const font = (weight: number, size: number) => `${weight} ${size}px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif`;
    this.fillRoundRect(ctx, x, y, w, h, 22, c.surface);
    ctx.strokeStyle = c.border;
    ctx.lineWidth = 2;
    this.roundRect(ctx, x, y, w, h, 22);
    ctx.stroke();
    this.fillRoundRect(ctx, x, y, 7, h, 4, c.brand);

    ctx.fillStyle = c.brand;
    ctx.font = font(800, 18);
    ctx.fillText(this.i18n.t('PUBLIC ACCOUNTABILITY ON X'), x + 32, y + 42);
    ctx.fillStyle = c.textPrimary;
    ctx.font = font(800, 31);
    ctx.fillText(this.ellipsize(ctx, a.headline, w - 64), x + 32, y + 86);

    // Step ladder.
    const steps = a.steps.slice(0, 5);
    const left = x + 52;
    const span = w - 104;
    const gap = steps.length > 1 ? span / (steps.length - 1) : 0;
    const lineY = y + 128;
    ctx.strokeStyle = c.border;
    ctx.lineWidth = 4;
    ctx.beginPath();
    ctx.moveTo(left, lineY);
    ctx.lineTo(left + span, lineY);
    ctx.stroke();
    steps.forEach((st, k) => {
      const cx = left + gap * k;
      if (k > 0 && st.state !== 'next') {
        ctx.strokeStyle = c.brand;
        ctx.beginPath();
        ctx.moveTo(left + gap * (k - 1), lineY);
        ctx.lineTo(cx, lineY);
        ctx.stroke();
      }
      ctx.beginPath();
      ctx.arc(cx, lineY, st.state === 'now' ? 15 : 11, 0, Math.PI * 2);
      ctx.fillStyle = st.state === 'next' ? c.surface : st.state === 'now' ? c.accent : c.brand;
      ctx.fill();
      ctx.lineWidth = 4;
      ctx.strokeStyle = st.state === 'next' ? c.border : c.brand;
      ctx.stroke();
      ctx.textAlign = k === 0 ? 'left' : k === steps.length - 1 ? 'right' : 'center';
      const tx = k === 0 ? cx - 11 : k === steps.length - 1 ? cx + 11 : cx;
      ctx.fillStyle = st.state === 'next' ? c.textMuted : c.textPrimary;
      ctx.font = font(st.state === 'now' ? 800 : 650, 17);
      ctx.fillText(this.ellipsize(ctx, st.label, Math.max(gap - 12, 140)), tx, lineY + 40);
      ctx.textAlign = 'left';
    });

    if (a.tagged.length) {
      ctx.fillStyle = c.textSecondary;
      ctx.font = font(700, 17);
      const label = this.i18n.t('Tagged on X') + ':  ';
      ctx.fillText(label, x + 32, y + h - 30);
      const lw = ctx.measureText(label).width;
      ctx.fillStyle = c.brand;
      ctx.font = font(800, 19);
      ctx.fillText(this.ellipsize(ctx, a.tagged.map((t) => '@' + t).join('  '), w - 64 - lw), x + 32 + lw, y + h - 30);
    }
  }

  /**
   * 1200 × 630 Open Graph card for link previews on X / WhatsApp. The same
   * public record, compressed: photo on the left, issue + escalation on the right.
   */
  async generateLandscape(d: ShareCardData): Promise<Blob | null> {
    const W = 1200;
    const H = 630;
    const canvas = document.createElement('canvas');
    canvas.width = W;
    canvas.height = H;
    const ctx = canvas.getContext('2d');
    if (!ctx) return null;
    await this.readyFonts();
    const font = (weight: number, size: number) => `${weight} ${size}px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif`;
    const ink = this.cssColor('var(--stone-950)');
    const paper = this.cssColor('var(--surface-card)');
    const textPrimary = this.cssColor('var(--text-primary)');
    const textSecondary = this.cssColor('var(--text-secondary)');
    const inverse = this.cssColor('var(--text-inverse)');
    const brand = this.cssColor('var(--brand-fill)');
    const brandStrong = this.cssColor('var(--brand-fill-hover)');
    const accent = this.cssColor('var(--civic-mid)');
    const accentSoft = this.cssColor('var(--civic-soft)');

    ctx.fillStyle = paper;
    ctx.fillRect(0, 0, W, H);

    // Left: evidence photo or the civic-record pattern.
    const pw = 470;
    const photo = d.photoUrl ? await this.loadImage(d.photoUrl).catch(() => null) : null;
    ctx.save();
    ctx.beginPath();
    ctx.rect(0, 0, pw, H);
    ctx.clip();
    if (photo) {
      this.drawCover(ctx, photo, 0, 0, pw, H);
    } else {
      const wash = ctx.createLinearGradient(0, 0, pw, H);
      wash.addColorStop(0, brandStrong);
      wash.addColorStop(0.64, brand);
      wash.addColorStop(1, ink);
      ctx.fillStyle = wash;
      ctx.fillRect(0, 0, pw, H);
      this.drawRegistryPattern(ctx, 0, 0, pw, H, accent, inverse);
    }
    const shade = ctx.createLinearGradient(0, H * 0.55, 0, H);
    shade.addColorStop(0, 'rgba(12, 14, 18, 0)');
    shade.addColorStop(1, 'rgba(12, 14, 18, 0.78)');
    ctx.fillStyle = shade;
    ctx.fillRect(0, 0, pw, H);
    ctx.restore();
    const recordId = this.recordId(d);
    if (recordId) {
      ctx.fillStyle = inverse;
      ctx.font = font(800, 64);
      ctx.fillText(`#${recordId}`, 34, H - 40);
    }
    ctx.fillStyle = accent;
    ctx.fillRect(pw, 0, 8, H);

    // Right: brand, issue, escalation.
    const x = pw + 56;
    const w = W - x - 52;
    const logo = await this.loadImage('/assets/logo/logo-mark.svg?v=cs1').catch(() => null);
    if (logo) ctx.drawImage(logo, x, 44, 42, 42);
    const bx = logo ? x + 54 : x;
    ctx.fillStyle = textPrimary;
    ctx.font = font(800, 26);
    ctx.fillText('NammaTN', bx, 68);
    ctx.fillStyle = textSecondary;
    ctx.font = font(700, 15);
    ctx.fillText(this.i18n.t('PUBLIC ISSUE RECORD'), bx, 88);

    let y = 150;
    ctx.fillStyle = brand;
    ctx.font = font(800, 18);
    ctx.fillText(this.ellipsize(ctx, (d.categoryName || this.i18n.t('Civic issue')).toUpperCase(), w), x, y);
    y += 50;
    ctx.fillStyle = textPrimary;
    ctx.font = font(800, 40);
    y = this.drawWrappedText(ctx, d.title, x, y, w, 50, 3) + 42;
    const place = [d.constituency, d.district].filter(Boolean).join(' · ');
    if (place) {
      ctx.fillStyle = textSecondary;
      ctx.font = font(600, 22);
      ctx.fillText(this.ellipsize(ctx, place, w), x, y);
    }

    const a = d.accountability;
    const panelY = H - 168;
    this.fillRoundRect(ctx, x, panelY, w, 116, 18, accentSoft);
    this.fillRoundRect(ctx, x, panelY, 7, 116, 4, accent);
    ctx.fillStyle = brand;
    ctx.font = font(800, 15);
    ctx.fillText(this.i18n.t(a ? 'PUBLIC ACCOUNTABILITY ON X' : 'COMMUNITY TRACKED'), x + 26, panelY + 34);
    ctx.fillStyle = textPrimary;
    ctx.font = font(800, 26);
    ctx.fillText(this.ellipsize(ctx, a?.headline || (d.statusLabel ? this.i18n.t(d.statusLabel) : ''), w - 52), x + 26, panelY + 70);
    ctx.fillStyle = textSecondary;
    ctx.font = font(700, 18);
    ctx.fillText(this.ellipsize(ctx, this.displayUrl(d.url), w - 52), x + 26, panelY + 100);

    try {
      return await new Promise((resolve) => canvas.toBlob((blob) => resolve(blob), 'image/png'));
    } catch {
      return null;
    }
  }

  private drawContextItem(
    ctx: CanvasRenderingContext2D,
    label: string,
    value: string,
    x: number,
    labelY: number,
    valueY: number,
    width: number,
    accent: string,
    text: string
  ): void {
    ctx.fillStyle = accent;
    ctx.font = '800 17px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    ctx.fillText(this.ellipsize(ctx, label.toUpperCase(), width), x, labelY);
    ctx.fillStyle = text;
    ctx.font = '700 26px "Plus Jakarta Sans", "Noto Sans Tamil", system-ui, sans-serif';
    this.drawWrappedText(ctx, value, x, valueY, width, 34, 2);
  }

  /** Draw a restrained registry/grid motif for reports without an image. */
  private drawRegistryPattern(
    ctx: CanvasRenderingContext2D,
    x: number,
    y: number,
    w: number,
    h: number,
    accent: string,
    inverse: string
  ): void {
    ctx.save();
    ctx.globalAlpha = 0.12;
    ctx.strokeStyle = inverse;
    ctx.lineWidth = 1;
    for (let gx = x + 32; gx < x + w; gx += 56) {
      ctx.beginPath();
      ctx.moveTo(gx, y);
      ctx.lineTo(gx, y + h);
      ctx.stroke();
    }
    for (let gy = y + 30; gy < y + h; gy += 56) {
      ctx.beginPath();
      ctx.moveTo(x, gy);
      ctx.lineTo(x + w, gy);
      ctx.stroke();
    }

    const cx = x + w - 152;
    const cy = y + h / 2 + 8;
    ctx.strokeStyle = accent;
    ctx.lineWidth = 4;
    ctx.globalAlpha = 0.42;
    for (const radius of [52, 88, 124]) {
      ctx.beginPath();
      ctx.arc(cx, cy, radius, 0, Math.PI * 2);
      ctx.stroke();
    }
    ctx.globalAlpha = 0.9;
    ctx.fillStyle = accent;
    ctx.beginPath();
    ctx.arc(cx, cy, 17, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
  }

  /** Draw an image scaled to cover a box (center-crop), like object-fit: cover. */
  private drawCover(ctx: CanvasRenderingContext2D, img: HTMLImageElement, x: number, y: number, w: number, h: number): void {
    const imageRatio = img.width / img.height;
    const boxRatio = w / h;
    let drawW = w;
    let drawH = h;
    let drawX = x;
    let drawY = y;
    if (imageRatio > boxRatio) {
      drawW = h * imageRatio;
      drawX = x - (drawW - w) / 2;
    } else {
      drawH = w / imageRatio;
      drawY = y - (drawH - h) / 2;
    }
    ctx.drawImage(img, drawX, drawY, drawW, drawH);
  }

  private fillRoundRect(
    ctx: CanvasRenderingContext2D,
    x: number,
    y: number,
    w: number,
    h: number,
    r: number,
    color: string
  ): void {
    this.roundRect(ctx, x, y, w, h, r);
    ctx.fillStyle = color;
    ctx.fill();
  }

  private roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number): void {
    const radius = Math.min(r, w / 2, h / 2);
    ctx.beginPath();
    ctx.moveTo(x + radius, y);
    ctx.arcTo(x + w, y, x + w, y + h, radius);
    ctx.arcTo(x + w, y + h, x, y + h, radius);
    ctx.arcTo(x, y + h, x, y, radius);
    ctx.arcTo(x, y, x + w, y, radius);
    ctx.closePath();
  }

  /** Draw wrapped text and return the baseline of the last rendered line. */
  private drawWrappedText(
    ctx: CanvasRenderingContext2D,
    text: string,
    x: number,
    y: number,
    maxW: number,
    lineH: number,
    maxLines: number
  ): number {
    const lines = this.wrapLines(ctx, text, maxW, maxLines);
    lines.forEach((line, index) => ctx.fillText(line, x, y + index * lineH));
    return y + Math.max(0, lines.length - 1) * lineH;
  }

  private wrapLines(ctx: CanvasRenderingContext2D, text: string, maxW: number, maxLines: number): string[] {
    const words = text.trim().replace(/\s+/g, ' ').split(' ').filter(Boolean);
    if (!words.length) return [''];
    const lines: string[] = [];
    let line = '';
    for (let index = 0; index < words.length; index++) {
      const test = line ? `${line} ${words[index]}` : words[index];
      if (ctx.measureText(test).width <= maxW || !line) {
        line = test;
        continue;
      }
      if (lines.length === maxLines - 1) {
        lines.push(this.ellipsize(ctx, [line, ...words.slice(index)].join(' '), maxW));
        return lines;
      }
      lines.push(this.ellipsize(ctx, line, maxW, false));
      line = words[index];
    }
    if (lines.length < maxLines) lines.push(this.ellipsize(ctx, line, maxW, false));
    return lines;
  }

  private ellipsize(ctx: CanvasRenderingContext2D, value: string, maxW: number, forceEllipsis = true): string {
    const clean = value.trim();
    if (!forceEllipsis && ctx.measureText(clean).width <= maxW) return clean;
    if (forceEllipsis && ctx.measureText(clean).width <= maxW) return clean;
    let text = clean;
    while (text.length > 1 && ctx.measureText(`${text.trimEnd()}…`).width > maxW) text = text.slice(0, -1);
    return `${text.trimEnd()}…`;
  }

  private recordId(d: ShareCardData): string {
    if (d.issueId != null && String(d.issueId).trim()) return String(d.issueId).trim();
    return d.url.match(/\/issues\/(\d+)/)?.[1] || '';
  }

  private displayUrl(value: string): string {
    try {
      const url = new URL(value, typeof location === 'undefined' ? 'https://nammatn.org' : location.origin);
      return `${url.host}${url.pathname}`.replace(/\/$/, '');
    } catch {
      return value.replace(/^https?:\/\//, '');
    }
  }

  /** Resolve CSS variables (including nested tokens) into a canvas-safe colour. */
  /**
   * Resolve a CSS colour / design-token `var()` to the concrete string canvas
   * needs, by letting the browser compute it on a hidden probe — so the card is
   * drawn from the live tokens (design-tokens/tokens.json → CSS variables) in
   * the current theme. No hex mirrors of the tokens are kept here: this only
   * runs in the browser (generate() has already created a <canvas>), where the
   * token stylesheet is loaded, so a per-colour literal fallback was dead code.
   * `fallback` (another resolved colour) covers an empty computation.
   */
  private cssColor(value: string, fallback = ''): string {
    if (typeof document === 'undefined' || typeof getComputedStyle === 'undefined') return fallback;
    const probe = document.createElement('span');
    probe.style.color = value;
    probe.style.position = 'fixed';
    probe.style.visibility = 'hidden';
    (document.body || document.documentElement).appendChild(probe);
    const resolved = getComputedStyle(probe).color;
    probe.remove();
    return resolved || fallback;
  }

  private async readyFonts(): Promise<void> {
    if (typeof document === 'undefined' || !document.fonts) return;
    await Promise.all([
      document.fonts.load('800 57px "Plus Jakarta Sans"'),
      document.fonts.load('700 28px "Noto Sans Tamil"')
    ]).catch(() => undefined);
  }

  private loadImage(src: string): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
      const image = new Image();
      image.crossOrigin = 'anonymous';
      image.onload = () => resolve(image);
      image.onerror = reject;
      image.src = src;
    });
  }
}
