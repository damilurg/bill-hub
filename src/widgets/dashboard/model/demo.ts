import { bishkekPeriod, shiftMonth, type Account, type Reading, type Receipt } from '@/shared/lib';
import type { ChannelsCheckData } from '@/features/channel-check';

export const DEMO_CHANNELS: ChannelsCheckData = {
  water: {
    ok: true,
    account: '0000001-0',
    address: 'ул. Foo, д. 1, кв. 2',
    meters: [
      { meterId: '1', serialNumber: 'foo-1001', kind: 'cold', previousReading: '128' },
      { meterId: '2', serialNumber: 'bar-1002', kind: 'hot', previousReading: '54' },
    ],
    detail: 'Бишкекводоканал: в базе зарегистрировано водомеров: 2 шт. Шлюз активен.',
  },
  gas: {
    ok: true,
    account: '000000001',
    status: 'active',
    detail:
      'Официальный публичный REST API Газпром Кыргызстан активен. Шлюз готов к приёму показаний.',
  },
  electricity: {
    ok: true,
    account: '000000004',
    status: 'active',
    detail: 'ОАО «НЭСК» (Бишкекский энергосбыт): умный счётчик АСКУЭ активен.',
  },
};

export function createDemoSnapshot(): {
  period: string;
  accounts: Account[];
  readings: Reading[];
  receipts: Receipt[];
} {
  const curPeriod = bishkekPeriod();
  const prevPeriod = shiftMonth(curPeriod, -1);

  const accounts: Account[] = [
    {
      provider: 'water',
      account: '0000001-0',
      meters: [
        { id: 'foo-cold', label: 'Foo ХВС', kind: 'cold', previous: '120' },
        { id: 'bar-hot', label: 'Bar ГВС (стоки)', kind: 'hot', previous: '48' },
      ],
    },
    {
      provider: 'heat',
      account: '0000002-0',
      meters: [{ id: 'foo-heat', label: 'Горячая вода', kind: 'hot', previous: '48' }],
    },
    {
      provider: 'gas',
      account: '000000001',
      meters: [{ id: 'foo-gas', label: 'Счётчик газа', kind: 'gas', previous: '410' }],
    },
    {
      provider: 'electricity',
      account: '000000004',
      meters: [{ id: 'bar-elec', label: 'Счётчик света', kind: 'electricity', previous: '3010' }],
    },
  ];

  const readings: Reading[] = [
    {
      id: 'demo_prev_water',
      provider: 'water',
      account: '0000001-0',
      period: prevPeriod,
      values: [
        { meterId: 'foo-cold', label: 'Foo ХВС', previous: '120', value: '128', unit: 'м³' },
        {
          meterId: 'bar-hot',
          label: 'Bar ГВС (стоки)',
          previous: '48',
          value: '54',
          unit: 'м³',
        },
      ],
      status: 'confirmed',
      detail: 'Демо: показания за прошлый месяц подтверждены (foo / bar).',
      created: `${prevPeriod}-23T06:00:00.000Z`,
    },
    {
      id: 'demo_prev_gas',
      provider: 'gas',
      account: '000000001',
      period: prevPeriod,
      values: [
        { meterId: 'foo-gas', label: 'Счётчик газа', previous: '410', value: '420', unit: 'м³' },
      ],
      status: 'confirmed',
      detail: 'Демо: расчёт 10 м³ подтверждён.',
      created: `${prevPeriod}-23T06:05:00.000Z`,
    },
    {
      id: 'demo_prev_elec',
      provider: 'electricity',
      account: '000000004',
      period: prevPeriod,
      values: [
        {
          meterId: 'bar-elec',
          label: 'Счётчик света',
          previous: '3010',
          value: '3082',
          unit: 'кВт·ч',
        },
      ],
      status: 'confirmed',
      detail: 'Демо: АСКУЭ зафиксировано в журнале.',
      created: `${prevPeriod}-23T06:10:00.000Z`,
    },
  ];

  const receipts: Receipt[] = [
    {
      id: 'demo_mydom_1',
      period: curPeriod,
      category: 'mydom',
      title: 'Единая квитанция · Мэрия г. Бишкек',
      account: '1001',
      amount: '550.00',
      paidAmount: '0.00',
      status: 'unpaid',
      dueDate: curPeriod + '-25',
      paidDate: '',
      fileName: 'foo_mydom_receipt.pdf',
      fileData: '',
      notes: 'Foo Bar · ул. Foo, д. 1, кв. 2 (демо-квитанция).',
      items: [
        {
          id: '1',
          name: 'МП «Бишкектеплосеть» — Отопление и ГВС',
          amount: '300.00',
          unit: 'мес.',
          volume: '1',
          tariff: '300.00',
        },
        {
          id: '2',
          name: 'МП «Тазалык» — Вывоз ТБО',
          amount: '100.00',
          unit: 'чел.',
          volume: '2',
          tariff: '50.00',
        },
        {
          id: '3',
          name: 'ПЭУ «Бишкекводоканал» — Холодная вода и стоки',
          amount: '150.00',
          unit: 'м³',
          volume: '15',
          tariff: '10.00',
        },
        {
          id: '4',
          name: 'ОсОО «Газпром Кыргызстан» — Природный газ',
          amount: '0.00',
          unit: 'м³',
          volume: '0',
          tariff: '0.00',
        },
      ],
    },
    {
      id: 'demo_nesk_1',
      period: curPeriod,
      category: 'electricity',
      title: 'Счёт за электроэнергию · ОАО «НЭСК»',
      account: '000000004',
      amount: '492.00',
      paidAmount: '0.00',
      status: 'unpaid',
      dueDate: curPeriod + '-30',
      paidDate: '',
      fileName: 'bar_nesk_receipt.pdf',
      fileData: '',
      notes: 'Foo Bar · демо-счёт ОАО «НЭСК» (АСКУЭ, расход 300 кВт·ч).',
      items: [
        {
          id: 'n1',
          name: 'Электроэнергия ОАО «НЭСК» (расход 300 кВт·ч)',
          amount: '492.00',
          unit: 'кВт·ч',
          volume: '300',
          tariff: '1.64',
        },
      ],
    },
    {
      id: 'demo_homeline_1',
      period: curPeriod,
      category: 'internet',
      title: 'Интернет Homeline · Стандарт 100 Мбит/с',
      account: 'FOO-10001',
      amount: '850.00',
      paidAmount: '0.00',
      status: 'unpaid',
      dueDate: curPeriod + '-01',
      paidDate: '',
      fileName: 'homeline_receipt.pdf',
      fileData: '',
      notes: 'Официальный интернет-партнёр «Мой дом». Безлимитный GPON интернет.',
      items: [
        {
          id: 'hl1',
          name: 'Абонентская плата (Безлимитный GPON 100 Мбит/с)',
          amount: '850.00',
          unit: 'мес.',
          volume: '1',
          tariff: '850.00',
        },
      ],
    },
    {
      id: 'demo_gas_1',
      period: curPeriod,
      category: 'gas',
      title: 'Газпром Кыргызстан',
      account: '000000001',
      amount: '443.30',
      paidAmount: '443.30',
      status: 'paid',
      dueDate: curPeriod + '-30',
      paidDate: curPeriod + '-18',
      fileName: 'gazprom_receipt.pdf',
      fileData: '',
      notes: 'Оплачено через MBANK QR.',
      items: [
        {
          id: 'g1',
          name: 'Природный газ (счётчик)',
          amount: '443.30',
          unit: 'м³',
          volume: '22',
          tariff: '20.15',
        },
      ],
    },
  ];

  return { period: curPeriod, accounts, readings, receipts };
}
