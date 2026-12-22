import type { Reading } from './domain';

export const STATUS_LABELS: Record<string, string> = {
  draft: 'Черновик',
  confirmed: 'Принято',
  unknown: 'Нужна проверка',
  sending: 'Ожидает ответа',
  rejected: 'Отклонено',
  blocked: 'Не отправлено',
};

export function isReadingEditable(reading?: Reading): boolean {
  return !reading || ['draft', 'blocked', 'rejected'].includes(reading.status);
}

export function monthLabel(period: string, locale: 'ru' | 'en' = 'ru'): string {
  return new Intl.DateTimeFormat(locale, {
    month: 'long',
    year: 'numeric',
    timeZone: 'Asia/Bishkek',
  })
    .format(new Date(period + '-15T12:00:00Z'))
    .replace(' г.', '');
}

export function shiftMonth(period: string, step: number): string {
  const d = new Date(period + '-15T12:00:00Z');
  d.setUTCMonth(d.getUTCMonth() + step);
  return d.toISOString().slice(0, 7);
}
