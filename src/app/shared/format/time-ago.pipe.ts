import { Pipe, PipeTransform } from '@angular/core';

/**
 * Relative timestamps for issue cards/rows — one format everywhere.
 *
 * Replaces four per-component `timeAgo()` copies that had drifted ("45d ago"
 * forever on queues vs a date on home, different "just now" thresholds).
 * Under 30 days: "5m ago" / "3h ago" / "12d ago"; older items show a short
 * date ("12 May") because day-counts stop being meaningful.
 *
 * Pure pipe: evaluated once per value, so change detection stays cheap — the
 * label simply doesn't tick while the page is open, same as the snapshot
 * timestamps it replaces.
 */
@Pipe({ name: 'timeAgo' })
export class TimeAgoPipe implements PipeTransform {
  transform(iso: string | null | undefined): string {
    if (!iso) return '';
    const then = new Date(iso).getTime();
    if (!then) return '';
    const mins = Math.floor((Date.now() - then) / 60000);
    if (mins < 2) return 'just now';
    if (mins < 60) return `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}h ago`;
    const days = Math.floor(hrs / 24);
    if (days < 30) return `${days}d ago`;
    return new Date(iso).toLocaleDateString('en-IN', { month: 'short', day: 'numeric' });
  }
}
