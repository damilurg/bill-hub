import type { Account, Meter, ProviderId, Reading } from '@/shared/lib';

export const METER_SPECS: Record<ProviderId, string> = {
  water: 'СВК-15 · КЛАСС B · Qn 1.5 m³/h',
  gas: 'G-4 · ТАХИОМЕТРИЧЕСКИЙ · PN 0.05',
  heat: 'ГВС-15 · ДО 90°C · ДУ 15',
  electricity: 'АСКУЭ · ОДНОФАЗНЫЙ · 220V 50Hz',
};

export function newMeter(provider: ProviderId): Meter {
  return {
    id: crypto.randomUUID(),
    label:
      provider === 'water'
        ? 'Холодная вода'
        : provider === 'heat'
          ? 'Горячая вода'
          : provider === 'gas'
            ? 'Счётчик газа'
            : 'Счётчик света',
    previous: '',
    kind: provider === 'water' ? 'cold' : provider === 'heat' ? 'hot' : provider,
  };
}

export function effectivePrevious(
  readings: Reading[],
  period: string,
  provider: ProviderId,
  acc: Account,
  meter: Meter,
): string {
  const prevConfirmed = readings
    .filter(
      (item) =>
        item.provider === provider &&
        item.account === acc.account &&
        item.status === 'confirmed' &&
        item.period < period,
    )
    .sort((x, y) => y.period.localeCompare(x.period))[0];
  const fromHistory = prevConfirmed?.values.find((v) => v.meterId === meter.id)?.value;
  if (fromHistory === undefined || fromHistory === '') return meter.previous;
  if (meter.previous === '') return fromHistory;
  const histNum = Number(fromHistory.replace(',', '.'));
  const baseNum = Number(meter.previous.replace(',', '.'));
  if (Number.isFinite(histNum) && Number.isFinite(baseNum) && histNum > baseNum) {
    return fromHistory;
  }
  return meter.previous;
}
