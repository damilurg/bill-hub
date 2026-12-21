import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  generateReceiptSvg,
  generatePrintableReceiptHtml,
} from '../src/entities/receipt/lib/generator.ts';
import type { Receipt } from '../src/shared/lib/domain.ts';

const sampleReceipt: Receipt = {
  id: 'rec-test-1',
  category: 'mydom',
  title: 'Единая квитанция · Мэрия г. Бишкек',
  period: '2026-11',
  amount: '550.00',
  dueDate: '2026-11-25',
  status: 'unpaid',
  account: '1001',
  paidAmount: '0.00',
  paidDate: '',
  fileName: '',
  fileData: '',
  notes: '',
  items: [
    {
      id: '1',
      name: 'Бишкектеплосеть (отопление и ГВС)',
      amount: '300.00',
      tariff: '1248.00',
      volume: '0.24',
      unit: 'Гкал',
    },
    {
      id: '2',
      name: 'МП «Тазалык» (вывоз мусора)',
      amount: '100.00',
      tariff: '50.00',
      volume: '2',
      unit: 'чел.',
    },
    {
      id: '3',
      name: 'ПЭУ «Бишкекводоканал»',
      amount: '150.00',
      tariff: '10.00',
      volume: '15',
      unit: 'м³',
    },
  ],
};

const samplePaidReceipt: Receipt = {
  ...sampleReceipt,
  status: 'paid',
  paidAmount: '550.00',
  paidDate: '2026-11-20',
  paymentMethod: 'MBANK (ОАО КБ Кыргызстан) / ELQR',
  transactionId: 'TXN-1001-202611-8842',
};

test('generateReceiptSvg in bill mode generates vector SVG with ELQR and unpaid status', () => {
  const uri = generateReceiptSvg({
    receipt: sampleReceipt,
    mode: 'bill',
    address: 'ул. Foo, д. 1, кв. 2',
    subscriber: 'Foo Bar',
  });

  assert.ok(uri.startsWith('data:image/svg+xml;utf8,'));
  const svg = decodeURIComponent(uri);
  assert.ok(svg.includes('1001'));
  assert.ok(svg.includes('550.00'));
  assert.ok(svg.includes('Foo Bar'));
  assert.ok(svg.includes('ул. Foo, д. 1, кв. 2'));
  assert.ok(svg.includes('ELQR'));
  assert.ok(svg.includes('К ОПЛАТЕ'));
  assert.ok(svg.includes('Бишкектеплосеть'));
  assert.ok(svg.includes('Тазалык'));
  assert.ok(svg.includes('Бишкекводоканал'));
});

test('generateReceiptSvg in paid mode generates official receipt with fiscal stamp and seal', () => {
  const uri = generateReceiptSvg({
    receipt: samplePaidReceipt,
    mode: 'paid',
    address: 'ул. Foo, д. 1, кв. 2',
    subscriber: 'Foo Bar',
    paymentMethod: 'MBANK (ОАО КБ Кыргызстан) / ELQR',
    transactionId: 'TXN-1001-202611-8842',
  });

  assert.ok(uri.startsWith('data:image/svg+xml;utf8,'));
  const svg = decodeURIComponent(uri);
  assert.ok(svg.includes('ОПЛАЧЕНО · ТӨЛӨНДҮ'));
  assert.ok(svg.includes('БИШКЕК ШААРЫНЫН МЭРИЯСЫ'));
  assert.ok(svg.includes('TXN-1001-202611-8842'));
  assert.ok(svg.includes('MBANK'));
  assert.ok(svg.includes('550.00 с.'));
  assert.ok(svg.includes('0.00 с.'));
});

test('generatePrintableReceiptHtml outputs clean A4 printable document', () => {
  const billHtml = generatePrintableReceiptHtml({
    receipt: sampleReceipt,
    mode: 'bill',
  });
  assert.ok(billHtml.includes('<!DOCTYPE html>'));
  assert.ok(billHtml.includes('size: A4 portrait'));
  assert.ok(billHtml.includes('Счёт на оплату (Квитанция)'));
  assert.ok(billHtml.includes('window.print()'));
  assert.ok(billHtml.includes('550.00 сом'));

  const paidHtml = generatePrintableReceiptHtml({
    receipt: samplePaidReceipt,
    mode: 'paid',
  });
  assert.ok(paidHtml.includes('<!DOCTYPE html>'));
  assert.ok(paidHtml.includes('Официальная квитанция об оплате'));
  assert.ok(paidHtml.includes('★ ОПЛАЧЕНО · ТӨЛӨНДҮ ★'));
  assert.ok(paidHtml.includes('TXN-1001-202611-8842'));
  assert.ok(paidHtml.includes('MBANK'));
});
