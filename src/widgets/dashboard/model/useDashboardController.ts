'use client';

import { useEffect, useRef, useState } from 'react';
import { usePathname, useRouter } from 'next/navigation';
import { api, apiDelete } from '@/shared/api';
import type { Locale } from '@/shared/config';
import {
  isReadingEditable,
  manualMessage,
  monthLabel,
  providers,
  validateValues,
  type Account,
  type ProviderId,
  type Reading,
  type Receipt,
} from '@/shared/lib';
import type { ChannelsCheckData } from '@/features/channel-check';
import type { InternetSettings, MydomSettings } from '@/features/provider-settings';
import { createDemoSnapshot, DEMO_CHANNELS } from './demo';

export type DashboardView = 'readings' | 'receipts' | 'history' | 'connections' | 'profile';

export const VIEW_PATHS: Record<DashboardView, string> = {
  readings: '/',
  receipts: '/receipts',
  history: '/history',
  connections: '/connections',
  profile: '/profile',
};

const VIEW_ORDER: Record<DashboardView, number> = {
  readings: 0,
  receipts: 1,
  history: 2,
  connections: 3,
  profile: 4,
};

export function transitionTypesFor(from: DashboardView, to: DashboardView): string[] {
  if (from === to) return [];
  return VIEW_ORDER[to] > VIEW_ORDER[from] ? ['nav-forward'] : ['nav-backward'];
}

export type InitialDashboardState = {
  accounts: Account[];
  readings: Reading[];
  receipts: Receipt[];
  integrations?: {
    mydom?: Partial<MydomSettings>;
    internet?: Partial<InternetSettings>;
  };
};

const DEFAULT_MYDOM: MydomSettings = {
  account: '',
  phone: '',
  token: '',
  autoSync: true,
  hasToken: false,
  tokenFromEnv: false,
};

const DEFAULT_INTERNET: InternetSettings = {
  providerId: 'homeline',
  providerName: 'Homeline (Хоумлайн)',
  account: '',
  plan: 'Стандарт (100 Мбит/с)',
  tariff: '850.00',
  billingDay: 1,
  syncWithMydom: false,
  autoGenerate: true,
  liveMode: false,
  password: '',
  hasPassword: false,
  credsFromEnv: false,
};

function mergeMydom(raw?: Partial<MydomSettings>): MydomSettings {
  return { ...DEFAULT_MYDOM, ...(raw || {}), token: '', clearToken: false };
}

function mergeInternet(raw?: Partial<InternetSettings>): InternetSettings {
  return {
    ...DEFAULT_INTERNET,
    ...(raw || {}),
    billingDay: Number(raw?.billingDay) || 1,
    password: '',
    clearPassword: false,
  };
}

function extractSavedValues(
  readings: Reading[],
  period: string,
): Record<string, Record<string, string>> {
  return Object.fromEntries(
    readings
      .filter((r) => r.period === period)
      .map((r) => [r.provider, Object.fromEntries(r.values.map((v) => [v.meterId, v.value]))]),
  );
}

export function useDashboardController({
  activeView,
  authenticated,
  initialDemo,
  locale,
  initialPeriod,
  initialState,
}: {
  activeView: DashboardView;
  authenticated: boolean;
  initialDemo: boolean;
  locale: Locale;
  initialPeriod: string;
  initialState: InitialDashboardState | null;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const initialDemoSnap = initialDemo ? createDemoSnapshot() : null;

  const [period, setPeriod] = useState(initialDemoSnap?.period ?? initialPeriod);
  const [accounts, setAccounts] = useState<Account[]>(
    initialDemoSnap?.accounts ?? initialState?.accounts ?? [],
  );
  const [readings, setReadings] = useState<Reading[]>(
    initialDemoSnap?.readings ?? initialState?.readings ?? [],
  );
  const [receipts, setReceipts] = useState<Receipt[]>(
    initialDemoSnap?.receipts ?? initialState?.receipts ?? [],
  );
  const [editingReceipt, setEditingReceipt] = useState<Receipt | null | 'new'>(null);
  const [viewingReceipt, setViewingReceipt] = useState<Receipt | null>(null);
  const [paymentReceipt, setPaymentReceipt] = useState<Receipt | null>(null);
  const [receiptFilter, setReceiptFilter] = useState<'all' | 'unpaid' | 'paid'>('all');
  const [values, setValues] = useState<Record<string, Record<string, string>>>(() =>
    extractSavedValues(
      initialDemoSnap?.readings ?? initialState?.readings ?? [],
      initialDemoSnap?.period ?? initialPeriod,
    ),
  );
  const [editing, setEditing] = useState<ProviderId | null>(null);
  const [demo, setDemo] = useState(initialDemo);
  const [busy, setBusy] = useState('');
  const [notice, setNotice] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [review, setReview] = useState(false);
  const [checked, setChecked] = useState(false);
  const [filter, setFilter] = useState('all');
  const [syncingMydom, setSyncingMydom] = useState(false);
  const [mydomModalOpen, setMydomModalOpen] = useState(false);
  const [mydomSettings, setMydomSettings] = useState<MydomSettings>(() =>
    mergeMydom(initialState?.integrations?.mydom),
  );
  const [internetModalOpen, setInternetModalOpen] = useState(false);
  const [internetSettings, setInternetSettings] = useState<InternetSettings>(() =>
    mergeInternet(
      initialDemo
        ? { account: 'FOO-10001', plan: 'Стандарт (100 Мбит/с)', tariff: '850.00' }
        : initialState?.integrations?.internet,
    ),
  );
  const [channelsModalOpen, setChannelsModalOpen] = useState(false);
  const [checkingChannels, setCheckingChannels] = useState(false);
  const [reconciling, setReconciling] = useState(false);
  const [channelsData, setChannelsData] = useState<ChannelsCheckData | null>(null);

  const activeReadings = readings.filter((r) => r.period === period);
  const monthlyReceipts = receipts.filter((r) => r.period === period);
  const unpaidCount = receipts.filter((r) => r.status === 'unpaid').length;
  const filteredReceipts = monthlyReceipts.filter((r) => {
    if (receiptFilter === 'unpaid') return r.status === 'unpaid' || r.status === 'partial';
    if (receiptFilter === 'paid') return r.status === 'paid';
    return true;
  });

  async function reload() {
    if (!authenticated) return;
    const d = await api('state');
    setAccounts(d.accounts);
    setReadings(d.readings);
    setReceipts(d.receipts || []);
    if (d.integrations) {
      if (d.integrations.mydom) setMydomSettings(mergeMydom(d.integrations.mydom));
      if (d.integrations.internet) setInternetSettings(mergeInternet(d.integrations.internet));
    }
  }

  useEffect(() => {
    if (authenticated && !demo && initialState === null) {
      reload().catch((e) => setNotice(e.message));
    }
  }, [authenticated, demo, initialState]);

  const loadedPeriod = useRef(period);
  useEffect(() => {
    const savedValues = extractSavedValues(readings, period);
    const changed = loadedPeriod.current !== period;
    loadedPeriod.current = period;
    setValues((current) => (changed ? savedValues : { ...savedValues, ...current }));
  }, [period, readings]);

  useEffect(() => {
    if (!notice) return;
    const t = setTimeout(() => setNotice(''), 9000);
    return () => clearTimeout(t);
  }, [notice]);

  function enterDemo() {
    const snap = createDemoSnapshot();
    setDemo(true);
    setPeriod(snap.period);
    setErrors({});
    setValues({});
    setAccounts(snap.accounts);
    setReadings(snap.readings);
    setReceipts(snap.receipts);
    setNotice(
      locale === 'en'
        ? 'Demo mode: synthetic foo/bar data loaded, provider submissions disabled.'
        : 'Пример: данные вымышленные, запросы поставщикам отключены.',
    );
    router.replace(`${pathname}?demo=1`);
  }

  async function exitDemo() {
    setDemo(false);
    setAccounts(initialState?.accounts ?? []);
    setReadings(initialState?.readings ?? []);
    setReceipts(initialState?.receipts ?? []);
    setValues({});
    router.replace(pathname);
    if (authenticated) {
      try {
        await reload();
      } catch (e) {
        setNotice((e as Error).message);
      }
    }
  }

  async function saveReceipt(r: Receipt) {
    if (demo) {
      setReceipts((rs) => {
        const idx = rs.findIndex((x) => x.id === r.id);
        return idx >= 0 ? rs.map((x, i) => (i === idx ? r : x)) : [r, ...rs];
      });
      setNotice('Квитанция сохранена.');
      return;
    }
    await api('receipts', r);
    await reload();
    setNotice('Квитанция успешно сохранена в архиве.');
  }

  async function deleteReceipt(id: string) {
    if (demo) {
      setReceipts((rs) => rs.filter((x) => x.id !== id));
      setNotice('Квитанция удалена.');
      return;
    }
    await apiDelete('receipts', { id });
    await reload();
    setNotice('Квитанция удалена.');
  }

  async function saveReceiptPayment(updated: Receipt) {
    const msg =
      updated.status === 'paid'
        ? 'Квитанция подтверждена как оплаченная.'
        : updated.status === 'partial'
          ? 'Частичная оплата сохранена.'
          : 'Статус квитанции изменён на: к оплате.';
    if (demo) {
      setReceipts((rs) => rs.map((x) => (x.id === updated.id ? updated : x)));
      setNotice(msg);
      return;
    }
    await api('receipts', updated);
    await reload();
    setNotice(msg);
  }

  async function checkOpenChannels() {
    if (demo) {
      setCheckingChannels(true);
      setTimeout(() => {
        setCheckingChannels(false);
        setChannelsData(DEMO_CHANNELS);
        setChannelsModalOpen(true);
      }, 500);
      return;
    }
    setCheckingChannels(true);
    try {
      const res = await api('providers/check');
      if (res?.ok) {
        setChannelsData(res.channels);
        setChannelsModalOpen(true);
        setNotice('Сверка по открытым каналам поставщиков успешно выполнена.');
      } else {
        setNotice(res?.error || 'Не удалось выполнить сверку каналов.');
      }
    } catch (e) {
      setNotice((e as Error).message);
    } finally {
      setCheckingChannels(false);
    }
  }

  async function saveMydomSettings() {
    if (demo) {
      setNotice('Настройки «Мой дом» обновлены (демо-режим).');
      return;
    }
    if (!authenticated) {
      throw new Error('Войдите, чтобы сохранить настройки в базе данных.');
    }
    const res = await api('integrations', {
      kind: 'mydom',
      config: {
        account: mydomSettings.account,
        phone: mydomSettings.phone,
        token: mydomSettings.token,
        autoSync: mydomSettings.autoSync,
        clearToken: Boolean(mydomSettings.clearToken),
      },
    });
    if (res?.config) {
      setMydomSettings(mergeMydom(res.config));
    }
    setNotice('Настройки «Мой дом» сохранены в PostgreSQL.');
  }

  async function saveInternetSettings() {
    if (demo) {
      setNotice('Параметры интернета обновлены (демо-режим).');
      return;
    }
    if (!authenticated) {
      throw new Error('Войдите, чтобы сохранить договор в базе данных.');
    }
    const res = await api('integrations', {
      kind: 'internet',
      config: {
        providerId: internetSettings.providerId,
        providerName: internetSettings.providerName,
        account: internetSettings.account,
        plan: internetSettings.plan,
        tariff: internetSettings.tariff,
        billingDay: internetSettings.billingDay,
        syncWithMydom: internetSettings.syncWithMydom,
        autoGenerate: internetSettings.autoGenerate,
        liveMode: internetSettings.liveMode,
        password: internetSettings.password || '',
        clearPassword: Boolean(internetSettings.clearPassword),
      },
    });
    if (res?.config) {
      setInternetSettings(mergeInternet(res.config));
    }
    setNotice(`Договор ${internetSettings.providerName} сохранён в PostgreSQL.`);
  }

  async function importReceiptPdf(fileName: string, fileData: string) {
    if (demo) {
      setNotice('В демо-режиме PDF не сохраняется на сервер. Войдите в личный кабинет.');
      return;
    }
    if (!authenticated) {
      throw new Error('Войдите, чтобы импортировать PDF в архив.');
    }
    const res = await api('receipts/parse-pdf', {
      fileName,
      fileData,
      period,
      save: true,
    });
    await reload();
    if (res?.kind === 'payment_receipt') {
      setNotice(res.message || 'Чек оплаты обработан.');
    } else if (res?.receipts?.length > 1) {
      const summary = res.receipts
        .map((r: Receipt) => `${r.title.split('·')[0].trim()}: ${r.amount} сом`)
        .join(' · ');
      setNotice(`PDF распознан (${res.receipts.length} квитанции): ${summary}.`);
    } else if (res?.receipt) {
      setNotice(`PDF распознан: ${res.receipt.title} — ${res.receipt.amount} сом.`);
    } else {
      setNotice(res?.message || 'PDF импортирован.');
    }
  }

  async function reconcilePayments() {
    if (demo) {
      setReconciling(true);
      setTimeout(() => {
        setReconciling(false);
        setNotice('Сверка оплат выполнена (демо-режим).');
      }, 450);
      return;
    }
    if (!authenticated) {
      setNotice('Войдите, чтобы сверять оплаты.');
      return;
    }
    setReconciling(true);
    try {
      const res = await api('receipts/reconcile', { period });
      await reload();
      setNotice(res?.message || 'Сверка оплат завершена.');
    } catch (e: unknown) {
      setNotice(e instanceof Error ? e.message : 'Ошибка сверки оплат.');
    } finally {
      setReconciling(false);
    }
  }

  async function parseReceiptPdfDraft(fileName: string, fileData: string) {
    if (demo || !authenticated) return null;
    const res = await api('receipts/parse-pdf', {
      fileName,
      fileData,
      period,
      save: false,
    });
    return res?.parsed || null;
  }

  async function syncAllReceipts() {
    if (demo) {
      setSyncingMydom(true);
      setTimeout(() => {
        setSyncingMydom(false);
        setNotice('Синхронизация Теплосети, Интернета и «Мой дом» выполнена (демо-режим).');
      }, 500);
      return;
    }
    setSyncingMydom(true);
    try {
      const res = await api('receipts/sync', {
        category: 'all',
        account: mydomSettings.account,
        token: mydomSettings.token,
        period,
      });
      await reload();
      if (res?.message) {
        setNotice(res.message);
      }
    } catch (e: unknown) {
      setNotice(e instanceof Error ? e.message : 'Ошибка синхронизации квитанций.');
    } finally {
      setSyncingMydom(false);
    }
  }

  async function syncMydom() {
    if (demo) {
      setSyncingMydom(true);
      setTimeout(() => {
        setSyncingMydom(false);
        setNotice('Квитанция «Мой дом» синхронизирована (демо-режим).');
        if (mydomModalOpen) setMydomModalOpen(false);
      }, 600);
      return;
    }
    if (!authenticated) {
      setNotice('Войдите, чтобы синхронизировать квитанции.');
      return;
    }
    if (!mydomSettings.hasToken && mydomSettings.token.trim().length <= 10) {
      setMydomModalOpen(true);
      setNotice(
        'Загрузите PDF квитанцию в 1 клик или укажите Bearer-токен в настройках «Мой дом».',
      );
      return;
    }
    setSyncingMydom(true);
    try {
      await saveMydomSettings();
      const res = await api('receipts/sync', {
        category: 'mydom',
        account: mydomSettings.account,
        phone: mydomSettings.phone,
        token: mydomSettings.token,
        period,
      });
      await reload();
      setNotice(
        res?.receipt
          ? `Квитанция «Мой дом» за ${monthLabel(period, locale)} загружена (${res.receipt.amount} сом).`
          : res?.message || 'Синхронизация завершена.',
      );
      if (mydomModalOpen) setMydomModalOpen(false);
    } catch (e: unknown) {
      setNotice(e instanceof Error ? e.message : 'Ошибка синхронизации с «Мой дом».');
    } finally {
      setSyncingMydom(false);
    }
  }

  async function createInternetReceipt() {
    if (!demo && authenticated) {
      await saveInternetSettings();
      const res = await api('receipts/sync', {
        category: 'internet',
        period,
        live: false,
      });
      await reload();
      setNotice(
        res?.message || `Квитанция за интернет (${internetSettings.providerName}) сохранена.`,
      );
      return;
    }
    const dayStr = String(internetSettings.billingDay || 1).padStart(2, '0');
    const r: Receipt = {
      id: `internet_${period}_${internetSettings.providerId}`,
      period,
      category: 'internet',
      title: `Интернет ${internetSettings.providerName} · ${internetSettings.plan}`,
      account: internetSettings.account || internetSettings.providerId,
      amount: internetSettings.tariff,
      paidAmount: '0.00',
      status: 'unpaid',
      dueDate: `${period}-${dayStr}`,
      paidDate: '',
      items: [
        {
          id: 'isp_item_1',
          name: `Абонентская плата ${internetSettings.providerName} (${internetSettings.plan})`,
          amount: internetSettings.tariff,
          unit: 'мес.',
          volume: '1',
          tariff: internetSettings.tariff,
        },
      ],
      fileName: '',
      fileData: '',
      notes: `Регулярный счёт ${internetSettings.providerName} (день списания: ${internetSettings.billingDay || 1}).`,
    };
    await saveReceipt(r);
    setNotice(`Квитанция за интернет (${internetSettings.providerName}) добавлена.`);
  }

  async function quickMarkInternetPaid() {
    const dayStr = String(internetSettings.billingDay || 1).padStart(2, '0');
    const today = new Date().toISOString().slice(0, 10);
    const tariff =
      internetSettings.tariff && Number(internetSettings.tariff) > 0
        ? internetSettings.tariff
        : '1800.00';
    const r: Receipt = {
      id: `internet_${period}_${internetSettings.providerId}`,
      period,
      category: 'internet',
      title: `Интернет ${internetSettings.providerName} · ${internetSettings.plan}`,
      account: internetSettings.account || internetSettings.providerId,
      amount: tariff,
      paidAmount: tariff,
      status: 'paid',
      dueDate: `${period}-${dayStr}`,
      paidDate: today,
      paymentMethod: 'О!Деньги / Онлайн',
      items: [
        {
          id: 'isp_monthly',
          name: `Абонентская плата ${internetSettings.providerName} (${internetSettings.plan})`,
          amount: tariff,
          unit: 'мес.',
          volume: '1',
          tariff,
        },
      ],
      fileName: '',
      fileData: '',
      notes: `Интернет ${internetSettings.providerName} отмечен оплаченным за ${monthLabel(period, locale)}.`,
    };
    await saveReceipt(r);
    setNotice(
      `Интернет (${internetSettings.providerName}) отмечен как оплаченный за ${monthLabel(period, locale)}.`,
    );
  }

  async function syncInternetLive() {
    if (demo) {
      setNotice('Живой опрос billing.homeline.kg отключён в демо-режиме.');
      return;
    }
    await saveInternetSettings();
    const res = await api('receipts/sync', {
      category: 'internet',
      period,
      live: true,
    });
    await reload();
    setNotice(res?.homeline?.detail || res?.message || 'Баланс Homeline обновлён.');
  }

  async function saveAccount(a: Account) {
    if (demo) {
      setAccounts((v) => [...v.filter((x) => x.provider !== a.provider), a]);
      setValues((v) => ({ ...v, [a.provider]: {} }));
      return;
    }
    if (!authenticated) throw new Error('Войдите, чтобы добавить счёт, или откройте пример.');
    await api('accounts', a);
    setValues((v) => ({ ...v, [a.provider]: {} }));
    await reload();
    setNotice('Лицевой счёт сохранён.');
  }

  async function saveOne(provider: ProviderId, notify = true) {
    const a = accounts.find((acc) => acc.provider === provider);
    if (!a) return;
    const data = Object.fromEntries(a.meters.map((m) => [m.id, values[provider]?.[m.id] ?? '']));
    validateValues(a, data);
    if (demo) {
      const r: Reading = {
        id: 'example_' + provider,
        provider,
        period,
        account: a.account,
        values: validateValues(a, data),
        status: 'draft',
        detail: 'Пример. Никуда не отправлено.',
        created: new Date().toISOString(),
      };
      setReadings((v) => [
        ...v.filter((x) => !(x.provider === provider && x.period === period)),
        r,
      ]);
    } else {
      await api('readings', { provider, period, values: data });
    }
    if (notify) setNotice('Черновик сохранён. Поставщику пока не отправлено.');
  }

  async function saveCard(provider: ProviderId) {
    setBusy(provider);
    setErrors((v) => ({ ...v, [provider]: '' }));
    try {
      await saveOne(provider);
      if (!demo) await reload();
    } catch (e) {
      setErrors((v) => ({ ...v, [provider]: (e as Error).message }));
    } finally {
      setBusy('');
    }
  }

  async function prepare() {
    setBusy('all');
    setErrors({});
    try {
      const candidates = accounts.filter(
        (a) =>
          isReadingEditable(activeReadings.find((r) => r.provider === a.provider)) &&
          Object.values(values[a.provider] || {}).some((v) => v.trim() !== ''),
      );
      let valid = true;
      for (const a of candidates) {
        try {
          validateValues(
            a,
            Object.fromEntries(a.meters.map((m) => [m.id, values[a.provider]?.[m.id] ?? ''])),
          );
        } catch (e) {
          valid = false;
          setErrors((v) => ({ ...v, [a.provider]: (e as Error).message }));
        }
      }
      if (!valid) return;
      for (const a of candidates) await saveOne(a.provider, false);
      if (!demo) await reload();
      setChecked(false);
      setReview(true);
    } catch (e) {
      setNotice((e as Error).message);
    } finally {
      setBusy('');
    }
  }

  async function sendOne(readingToSend?: Reading) {
    const target = readingToSend || activeReadings.find((r) => isReadingEditable(r));
    if (!target || demo || !checked) return;
    setBusy('send-' + target.id);
    try {
      const result = await api('submit', {
        id: target.id,
        version: target.created,
        confirmed: true,
      });
      setNotice(
        result.status === 'confirmed'
          ? `${providers[target.provider].company}: показания успешно приняты.`
          : result.detail,
      );
    } catch (e) {
      setNotice((e as Error).message);
    } finally {
      try {
        await reload();
      } catch {}
      setBusy('');
      setChecked(false);
    }
  }

  async function sendAll() {
    const targets = activeReadings.filter((r) => isReadingEditable(r));
    if (!targets.length || demo || !checked) return;
    setBusy('send-all');
    const results: string[] = [];
    for (const target of targets) {
      try {
        const result = await api('submit', {
          id: target.id,
          version: target.created,
          confirmed: true,
        });
        results.push(
          `${providers[target.provider].name}: ${result.status === 'confirmed' ? 'Принято' : result.detail}`,
        );
      } catch (e) {
        results.push(`${providers[target.provider].name}: ${(e as Error).message}`);
      }
    }
    setNotice(results.join(' | '));
    try {
      await reload();
    } catch {}
    setBusy('');
    setChecked(false);
  }

  async function copyReading(r: Reading) {
    try {
      await navigator.clipboard.writeText(manualMessage(r));
      setNotice('Показания скопированы. Вставьте их в форму поставщика.');
    } catch {
      setNotice('Не удалось скопировать. Значения доступны в истории.');
    }
  }

  async function logout() {
    await api('auth/logout', {});
    window.location.assign('/login');
  }

  const hrefFor = (v: DashboardView) => `${VIEW_PATHS[v]}${demo ? '?demo=1' : ''}`;

  return {
    period,
    setPeriod,
    accounts,
    readings,
    activeReadings,
    monthlyReceipts,
    filteredReceipts,
    unpaidCount,
    receiptFilter,
    setReceiptFilter,
    receipts,
    values,
    setMeterValue: (provider: ProviderId, meterId: string, val: string) =>
      setValues((v) => ({ ...v, [provider]: { ...v[provider], [meterId]: val } })),
    editing,
    setEditing,
    editingReceipt,
    setEditingReceipt,
    viewingReceipt,
    setViewingReceipt,
    paymentReceipt,
    setPaymentReceipt,
    demo,
    enterDemo,
    exitDemo,
    hrefFor,
    navigateView: (v: DashboardView) =>
      router.push(hrefFor(v), { transitionTypes: transitionTypesFor(activeView, v) }),
    busy,
    notice,
    setNotice,
    errors,
    review,
    setReview,
    checked,
    setChecked,
    filter,
    setFilter,
    syncingMydom,
    mydomModalOpen,
    setMydomModalOpen,
    mydomSettings,
    setMydomSettings,
    internetModalOpen,
    setInternetModalOpen,
    internetSettings,
    setInternetSettings,
    channelsModalOpen,
    setChannelsModalOpen,
    checkingChannels,
    reconciling,
    channelsData,
    saveAccount,
    saveCard,
    prepare,
    sendOne,
    sendAll,
    copyReading,
    saveReceipt,
    deleteReceipt,
    saveReceiptPayment,
    checkOpenChannels,
    reconcilePayments,
    syncAllReceipts,
    syncMydom,
    saveMydomSettings,
    saveInternetSettings,
    createInternetReceipt,
    quickMarkInternetPaid,
    syncInternetLive,
    importReceiptPdf,
    parseReceiptPdfDraft,
    logout,
  };
}
