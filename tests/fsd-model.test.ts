import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  STATUS_LABELS,
  isReadingEditable,
  monthLabel,
  shiftMonth,
} from '../src/shared/lib/period.ts';
import { effectivePrevious, newMeter, METER_SPECS } from '../src/entities/meter/model/meters.ts';
import { resolveLocale } from '../src/shared/config/i18n.ts';
import type { Account, Reading } from '../src/shared/lib/domain.ts';

test('shiftMonth handles year rollovers cleanly in both directions', () => {
  assert.equal(shiftMonth('2026-01', -1), '2025-12');
  assert.equal(shiftMonth('2026-12', 1), '2027-01');
  assert.equal(shiftMonth('2026-11', -1), '2026-10');
});

test('monthLabel formats Bishkek period in Russian without trailing г.', () => {
  const label = monthLabel('2026-11').toLowerCase();
  assert.ok(label.includes('ноябр'));
  assert.ok(label.includes('2026'));
  assert.ok(!label.includes('г.'));
});

test('isReadingEditable allows draft, blocked, rejected and locks confirmed, sending, unknown', () => {
  assert.equal(isReadingEditable(undefined), true);
  for (const status of ['draft', 'blocked', 'rejected']) {
    assert.equal(
      isReadingEditable({
        id: '1',
        provider: 'gas',
        account: '000000001',
        period: '2026-12',
        values: [],
        status,
        detail: '',
        created: '',
      }),
      true,
    );
  }
  for (const status of ['confirmed', 'sending', 'unknown']) {
    assert.equal(
      isReadingEditable({
        id: '1',
        provider: 'gas',
        account: '000000001',
        period: '2026-12',
        values: [],
        status,
        detail: '',
        created: '',
      }),
      false,
    );
  }
  assert.equal(STATUS_LABELS.confirmed, 'Принято');
});

test('newMeter assigns provider-specific defaults and specs exist for all providers', () => {
  assert.equal(newMeter('water').kind, 'cold');
  assert.equal(newMeter('heat').kind, 'hot');
  assert.equal(newMeter('gas').kind, 'gas');
  assert.equal(newMeter('electricity').kind, 'electricity');
  assert.ok(METER_SPECS.gas.includes('G-4'));
});

test('effectivePrevious picks latest confirmed reading strictly before target period', () => {
  const acc: Account = {
    provider: 'water',
    account: '0000001-0',
    meters: [{ id: 'foo-cold', label: 'Foo ХВС', kind: 'cold', previous: '120' }],
  };
  const readings: Reading[] = [
    {
      id: 'r-oct',
      provider: 'water',
      account: '0000001-0',
      period: '2026-10',
      values: [
        { meterId: 'foo-cold', label: 'Foo ХВС', previous: '120', value: '125', unit: 'м³' },
      ],
      status: 'confirmed',
      detail: '',
      created: '2026-10-23T06:00:00Z',
    },
    {
      id: 'r-nov',
      provider: 'water',
      account: '0000001-0',
      period: '2026-11',
      values: [
        { meterId: 'foo-cold', label: 'Foo ХВС', previous: '125', value: '132', unit: 'м³' },
      ],
      status: 'confirmed',
      detail: '',
      created: '2026-11-23T06:00:00Z',
    },
    {
      id: 'r-dec-draft',
      provider: 'water',
      account: '0000001-0',
      period: '2026-12',
      values: [
        { meterId: 'foo-cold', label: 'Foo ХВС', previous: '132', value: '140', unit: 'м³' },
      ],
      status: 'draft',
      detail: '',
      created: '2026-12-23T06:00:00Z',
    },
  ];

  // For December -> uses November confirmed (132)
  assert.equal(effectivePrevious(readings, '2026-12', 'water', acc, acc.meters[0]), '132');
  // For November -> uses October confirmed (125)
  assert.equal(effectivePrevious(readings, '2026-11', 'water', acc, acc.meters[0]), '125');
  // If meter.previous was manually raised (e.g., meter replacement) above history -> respects meter.previous
  const replaced = { ...acc.meters[0], previous: '500' };
  assert.equal(effectivePrevious(readings, '2026-12', 'water', acc, replaced), '500');
});

test('resolveLocale negotiates cookie over BCP 47 Accept-Language and defaults to ru', () => {
  assert.equal(resolveLocale(undefined, undefined), 'ru');
  assert.equal(resolveLocale(undefined, 'en-US,en;q=0.9,ru;q=0.5'), 'en');
  assert.equal(resolveLocale(undefined, 'de-DE,ru;q=0.8,en;q=0.4'), 'ru');
  assert.equal(resolveLocale('en', 'ru-RU,ru;q=0.9'), 'en');
  assert.equal(resolveLocale('ru', 'en-US'), 'ru');
  assert.equal(monthLabel('2026-11', 'en'), 'November 2026');
});
