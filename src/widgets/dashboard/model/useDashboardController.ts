'use client';

import { useEffect, useRef, useState } from 'react';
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

export type DashboardView = 'readings' | 'receipts' | 'history' | 'connections';

export type InitialDashboardState = {
  accounts: Account[];
  readings: Reading[];
  receipts: Receipt[];
};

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
  authenticated,
  locale,
  initialPeriod,
  initialState,
}: {
  authenticated: boolean;
  locale: Locale;
  initialPeriod: string;
  initialState: InitialDashboardState | null;
}) {
  const [view, setView] = useState<DashboardView>('readings');
  const [period, setPeriod] = useState(initialPeriod);
  const [accounts, setAccounts] = useState<Account[]>(initialState?.accounts ?? []);
  const [readings, setReadings] = useState<Reading[]>(initialState?.readings ?? []);
  const [receipts, setReceipts] = useState<Receipt[]>(initialState?.receipts ?? []);
  const [editingReceipt, setEditingReceipt] = useState<Receipt | null | 'new'>(null);
  const [viewingReceipt, setViewingReceipt] = useState<Receipt | null>(null);
  const [paymentReceipt, setPaymentReceipt] = useState<Receipt | null>(null);
  const [receiptFilter, setReceiptFilter] = useState<'all' | 'unpaid' | 'paid'>('all');
  const [values, setValues] = useState<Record<string, Record<string, string>>>(() =>
    extractSavedValues(initialState?.readings ?? [], initialPeriod),
  );
  const [editing, setEditing] = useState<ProviderId | null>(null);
  const [demo, setDemo] = useState(false);
  const [busy, setBusy] = useState('');
  const [notice, setNotice] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [review, setReview] = useState(false);
  const [checked, setChecked] = useState(false);
  const [filter, setFilter] = useState('all');
  const [syncingMydom, setSyncingMydom] = useState(false);
  const [mydomModalOpen, setMydomModalOpen] = useState(false);
  const [mydomSettings, setMydomSettings] = useState<MydomSettings>({
    account: '',
    phone: '',
    token: '',
    autoSync: true,
  });
  const [internetModalOpen, setInternetModalOpen] = useState(false);
  const [internetSettings, setInternetSettings] = useState<InternetSettings>({
    providerId: 'homeline',
    providerName: 'Homeline (Хоумлайн)',
    account: 'FOO-10001',
    plan: 'Стандарт (100 Мбит/с)',
    tariff: '850.00',
    syncWithMydom: true,
  });
  const [channelsModalOpen, setChannelsModalOpen] = useState(false);
  const [checkingChannels, setCheckingChannels] = useState(false);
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
  }

  // Only fetch on mount if SSR could not hydrate initialState (fallback).
  useEffect(() => {
    if (authenticated && initialState === null) {
      reload().catch((e) => setNotice(e.message));
    }
  }, [authenticated, initialState]);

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
  }

  async function exitDemo() {
    setDemo(false);
    setAccounts([]);
    setReadings([]);
    setReceipts([]);
    setValues({});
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

  async function syncAllReceipts() {
    if (demo) {
      setSyncingMydom(true);
      setTimeout(() => {
        setSyncingMydom(false);
        setNotice('Квитанции Мэрии и НЭСК синхронизированы (демо-режим).');
      }, 500);
      return;
    }
    setSyncingMydom(true);
    try {
      const res = await api('receipts/sync', {
        category: 'all',
        account: mydomSettings.account || '0000',
        period,
      });
      if (res?.receipts && res.receipts.length > 0) {
        setReceipts((prev) => {
          const map = new Map(prev.map((r) => [r.id, r]));
          for (const item of res.receipts) map.set(item.id, item);
          return Array.from(map.values());
        });
        setNotice(
          `Синхронизировано квитанций: ${res.receipts.length} за ${monthLabel(period, locale)} (Мэрия и НЭСК).`,
        );
      } else if (res?.receipt) {
        setReceipts((prev) => [res.receipt, ...prev.filter((r) => r.id !== res.receipt.id)]);
        setNotice(`Квитанция за ${monthLabel(period, locale)} синхронизирована.`);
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
    setSyncingMydom(true);
    try {
      const res = await api('receipts/sync', {
        account: mydomSettings.account,
        phone: mydomSettings.phone,
        token: mydomSettings.token,
        period,
      });
      if (res?.receipt) {
        setReceipts((prev) => {
          const others = prev.filter(
            (r) =>
              r.id !== res.receipt.id &&
              !(
                r.period === res.receipt.period &&
                r.category === res.receipt.category &&
                r.account === res.receipt.account
              ),
          );
          return [res.receipt, ...others];
        });
        setNotice(
          `Квитанция «Мой дом» за ${monthLabel(period, locale)} успешно загружена (${res.receipt.amount} сом).`,
        );
        if (mydomModalOpen) setMydomModalOpen(false);
      }
    } catch (e: unknown) {
      setNotice(e instanceof Error ? e.message : 'Ошибка синхронизации с «Мой дом».');
    } finally {
      setSyncingMydom(false);
    }
  }

  async function createInternetReceipt() {
    const r: Receipt = {
      id: `internet_${period}_${internetSettings.providerId}`,
      period,
      category: 'internet',
      title: `Интернет ${internetSettings.providerName} · ${internetSettings.plan}`,
      account: internetSettings.account,
      amount: internetSettings.tariff,
      paidAmount: '0.00',
      status: 'unpaid',
      dueDate: `${period}-01`,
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
      notes: `Провайдер ${internetSettings.providerName}. Абонентский счёт: ${internetSettings.account}. Оплата до 1-го числа месяца.`,
    };
    await saveReceipt(r);
    setNotice(`Квитанция за интернет (${internetSettings.providerName}) добавлена.`);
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

  return {
    view,
    setView,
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
    syncAllReceipts,
    syncMydom,
    createInternetReceipt,
    logout,
  };
}
