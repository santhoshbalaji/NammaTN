import type { Exam } from '../../core/exams/exams.models';
import type { I18nService } from '../../core/i18n/i18n.service';
import { dayText } from '../../shared/area/dam-text';

/** The nearest date of an exam: until when one can apply, the exam, or the planned notice; '' when none is announced. */
export function nextDate(e: Exam, i18n: Pick<I18nService, 't' | 'tf' | 'lang' | 'pick'>): string {
  const open = e.open[0];
  if (open) return open.lastDate ? i18n.tf('You can apply until {day}', { day: dayText(open.lastDate, i18n, true) }) : i18n.t('You can apply now');
  const j = e.ahead[0];
  if (!j) return '';
  return j.planned ? i18n.tf('Notice planned for {day}', { day: dayText(j.posted ?? '', i18n, true) }) : i18n.tf('Exam on {day}; the last date to apply has passed', { day: dayText(j.exam ?? '', i18n, true) });
}
