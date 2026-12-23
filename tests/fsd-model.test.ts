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
import type { Account, Reading, Receipt } from '../src/shared/lib/domain.ts';
import {
  analyzeMonthlyReceipts,
  buildReceiptFeed,
  formatFeedDate,
  formatSom,
} from '../src/shared/lib/receipt-summary.ts';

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

test('analyzeMonthlyReceipts deduplicates overlapping unified/provider bills and computes internet forecast', () => {
  const unified: Receipt = {
    id: 'r-mydom',
    period: '2026-12',
    category: 'mydom',
    title: 'Единая квитанция · Мэрия г. Бишкек',
    account: '0000101',
    amount: '716.46',
    paidAmount: '716.46',
    status: 'paid',
    dueDate: '2026-12-25',
    paidDate: '2026-12-20',
    items: [
      { id: 'i1', name: 'МП «Бишкектеплосеть» — Отопление и ГВС', amount: '632.00' },
      { id: 'i2', name: 'МП «Тазалык» — Вывоз ТБО', amount: '84.46' },
    ],
    fileName: '',
    fileData: '',
    notes: '',
  };
  const dupHeat: Receipt = {
    id: 'r-heat-dup',
    period: '2026-12',
    category: 'heat',
    title: 'Бишкектеплосеть · Отопление и ГВС',
    account: '000002-0',
    amount: '632.00',
    paidAmount: '0.00',
    status: 'unpaid',
    dueDate: '2026-12-25',
    paidDate: '',
    items: [],
    fileName: '',
    fileData: '',
    notes: '',
  };
  const elec: Receipt = {
    id: 'r-elec',
    period: '2026-12',
    category: 'electricity',
    title: 'ОАО «НЭСК» · Счёт за электроэнергию',
    account: '000000004',
    amount: '492.00',
    paidAmount: '0.00',
    status: 'unpaid',
    dueDate: '2026-12-30',
    paidDate: '',
    items: [],
    fileName: '',
    fileData: '',
    notes: '',
  };
  const prevInternetPaid: Receipt = {
    id: 'r-isp-nov',
    period: '2026-11',
    category: 'internet',
    title: 'Интернет Homeline · Стандарт',
    account: 'FOO-10001',
    amount: '1800.00',
    paidAmount: '1800.00',
    status: 'paid',
    dueDate: '2026-11-01',
    paidDate: '2026-11-26',
    items: [],
    fileName: '',
    fileData: '',
    notes: '',
  };

  const res = analyzeMonthlyReceipts(
    [unified, dupHeat, elec],
    [unified, dupHeat, elec, prevInternetPaid],
    {
      providerId: 'homeline',
      providerName: 'Homeline (Хоумлайн)',
      account: 'FOO-10001',
      plan: 'Стандарт',
      tariff: '1800.00',
      billingDay: 1,
    },
    '2026-12',
    '2026-12-23',
  );

  // Standalone heat card is flagged as duplicate covered by unified receipt, not double-counted
  assert.equal(res.duplicateIds.has('r-heat-dup'), true);
  assert.equal(res.dueNow.length, 1);
  assert.equal(res.dueNow[0].id, 'r-elec');
  assert.equal(res.factualDueNow, 492);
  assert.equal(res.paid.length, 1);

  // Internet paid Nov 26 -> 30-day cycle ends Dec 26 (3 days in the future from Dec 23) -> upcoming
  assert.equal(res.internetStatus.state, 'upcoming');
  assert.equal(res.internetStatus.nextDueDate, '2026-12-26');
  assert.equal(res.internetStatus.daysUntil, 3);
});

test('buildReceiptFeed groups receipts chronologically with Moy Dom date formatting', () => {
  const r1: Receipt = {
    id: 'f-1',
    period: '2026-12',
    category: 'electricity',
    title: 'ОАО «НЭСК» · Счёт за электроэнергию',
    account: 'FOO-1',
    amount: '492.50',
    paidAmount: '0.00',
    status: 'unpaid',
    dueDate: '2026-12-30',
    paidDate: '',
    created: '2026-12-21T08:00:00Z',
    items: [],
    fileName: '',
    fileData: '',
    notes: '',
  };
  const r2: Receipt = {
    id: 'f-2',
    period: '2026-12',
    category: 'mydom',
    title: 'Единая квитанция · Мой дом',
    account: 'FOO-2',
    amount: '1248.59',
    paidAmount: '1248.59',
    status: 'paid',
    dueDate: '2026-12-25',
    paidDate: '2026-12-08',
    paymentMethod: 'О!Деньги',
    items: [],
    fileName: '',
    fileData: '',
    notes: '',
  };
  const feed = buildReceiptFeed([r2, r1], '2026-12-23');
  assert.equal(feed.length, 2);
  assert.equal(feed[0].dateLabel, '21 Дек 2026');
  assert.equal(feed[0].entries[0].tone, 'due');
  assert.equal(feed[1].dateLabel, '08 Дек 2026');
  assert.equal(feed[1].entries[0].tone, 'paid');
  assert.equal(formatFeedDate('2026-11-30'), '30 Ноя 2026');
  assert.ok(formatSom(1248.59).includes('248,59'));
});
