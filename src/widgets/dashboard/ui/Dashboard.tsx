'use client';

import { useEffect, useRef, useState } from 'react';
import {
  ArrowRight,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Download,
  HelpCircle,
  History,
  House,
  Info,
  LayoutGrid,
  Link2,
  LockKeyhole,
  Plus,
  Receipt as ReceiptIcon,
  RefreshCw,
  ShieldCheck,
  X,
} from 'lucide-react';
import { api, apiDelete } from '@/shared/api';
import {
  bishkekPeriod,
  isReadingEditable,
  manualMessage,
  monthLabel,
  providers,
  shiftMonth,
  validateValues,
  type Account,
  type ProviderId,
  type Reading,
  type Receipt,
} from '@/shared/lib';
import { ReceiptViewModal } from '@/entities/receipt';
import { AccountModal } from '@/features/account-editor';
import { ChannelsCheckModal, type ChannelsCheckData } from '@/features/channel-check';
import {
  InternetSettingsModal,
  MydomSettingsModal,
  type InternetSettings,
  type MydomSettings,
} from '@/features/provider-settings';
import { ReviewSubmitModal } from '@/features/reading-review';
import { ReceiptModal } from '@/features/receipt-editor';
import { PaymentConfirmModal } from '@/features/receipt-payment';
import { createDemoSnapshot, DEMO_CHANNELS } from '../model/demo';
import { ConnectionsView } from './ConnectionsView';
import { HistoryView } from './HistoryView';
import { ReadingsView } from './ReadingsView';
import { ReceiptsView } from './ReceiptsView';

type DashboardView = 'readings' | 'receipts' | 'history' | 'connections';

export function Dashboard({
  authenticated,
  liveEnabled,
}: {
  authenticated: boolean;
  liveEnabled: boolean;
}) {
  const [view, setView] = useState<DashboardView>('readings');
  const [period, setPeriod] = useState(bishkekPeriod());
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [readings, setReadings] = useState<Reading[]>([]);
  const [receipts, setReceipts] = useState<Receipt[]>([]);
  const [editingReceipt, setEditingReceipt] = useState<Receipt | null | 'new'>(null);
  const [viewingReceipt, setViewingReceipt] = useState<Receipt | null>(null);
  const [paymentReceipt, setPaymentReceipt] = useState<Receipt | null>(null);
  const [receiptFilter, setReceiptFilter] = useState<'all' | 'unpaid' | 'paid'>('all');
  const [values, setValues] = useState<Record<string, Record<string, string>>>({});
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

  useEffect(() => {
    if (authenticated) reload().catch((e) => setNotice(e.message));
  }, [authenticated]);

  const loadedPeriod = useRef(period);
  useEffect(() => {
    const savedValues = Object.fromEntries(
      readings
        .filter((r) => r.period === period)
        .map((r) => [r.provider, Object.fromEntries(r.values.map((v) => [v.meterId, v.value]))]),
    );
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
    setNotice('Пример: данные вымышленные, запросы поставщикам отключены.');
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
          `Синхронизировано квитанций: ${res.receipts.length} за ${monthLabel(period)} (Мэрия и НЭСК).`,
        );
      } else if (res?.receipt) {
        setReceipts((prev) => [res.receipt, ...prev.filter((r) => r.id !== res.receipt.id)]);
        setNotice(`Квитанция за ${monthLabel(period)} синхронизирована.`);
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
          `Квитанция «Мой дом» за ${monthLabel(period)} успешно загружена (${res.receipt.amount} сом).`,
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

  return (
    <div className="app_shell">
      <aside className="sidebar">
        <a href="/" className="brand">
          <span className="brand_mark">
            <House size={25} strokeWidth={1.7} />
          </span>
          <span>
            Bill Hub<span className="brand_dot">.</span>
            <small>ВСЁ ПОД КОНТРОЛЕМ</small>
          </span>
        </a>
        <div className="home_card">
          <span className="home_icon">
            <House size={20} />
          </span>
          <div>
            <strong>Мой дом</strong>
            <small>Бишкек, Кыргызстан</small>
          </div>
          <span className="home_dot" />
        </div>
        <span className="nav_caption">МОЙ КАБИНЕТ</span>
        <nav aria-label="Основная навигация">
          {(
            [
              { id: 'readings', label: 'Показания', icon: LayoutGrid },
              { id: 'receipts', label: 'Квитанции', icon: ReceiptIcon },
              { id: 'history', label: 'История', icon: History },
              { id: 'connections', label: 'Подключения', icon: Link2 },
            ] as const
          ).map((n) => (
            <button
              key={n.id}
              className={'nav_item ' + (view === n.id ? 'active' : '')}
              onClick={() => setView(n.id)}
              aria-current={view === n.id ? 'page' : undefined}
            >
              <n.icon size={19} />
              {n.label}
              {n.id === 'receipts' && unpaidCount > 0 && (
                <span className="nav_count warning">{unpaidCount}</span>
              )}
              {n.id === 'connections' && <span className="nav_count">6</span>}
            </button>
          ))}
        </nav>
        <div className="sidebar_bottom">
          <div className="private_note">
            <ShieldCheck size={21} />
            <div>
              <strong>Только для вас</strong>
              <p>
                Лицевые счета и история
                <br />в личном кабинете.
              </p>
            </div>
          </div>
          <button className="text_button muted" onClick={demo ? exitDemo : enterDemo}>
            <HelpCircle size={17} />
            {demo ? 'Выйти из примера' : 'Посмотреть пример'}
          </button>
          <div className="sidebar_footer">
            Сделано для спокойного быта <span>↗</span>
          </div>
        </div>
      </aside>

      <div className="main_shell">
        <header className="topbar">
          <div className="breadcrumb">
            <House size={16} />
            <span>Мой дом</span>
            <span>/</span>
            <strong>
              {view === 'readings'
                ? 'Показания'
                : view === 'receipts'
                  ? 'Квитанции'
                  : view === 'history'
                    ? 'История'
                    : 'Подключения'}
            </strong>
          </div>
          <div className="topbar_right">
            <span className="private_badge">
              <LockKeyhole size={13} /> Личный кабинет
            </span>
            {authenticated && (
              <button
                className="text_button"
                onClick={async () => {
                  await api('auth/logout', {});
                  window.location.assign('/login');
                }}
              >
                Выйти
              </button>
            )}
            <button
              className="avatar"
              aria-label="Настройки счетов"
              onClick={() => setView('connections')}
            >
              Д
            </button>
          </div>
        </header>

        {demo && (
          <div className="demo_banner">
            <Info size={16} />
            <span>Режим примера · вымышленные данные · отправка отключена</span>
            <button onClick={exitDemo}>
              Выйти из примера <X size={14} />
            </button>
          </div>
        )}
        {!authenticated && !demo && (
          <div className="signin_banner">
            <span>Войдите, чтобы сохранять показания и пользоваться отправкой.</span>
            <a href="/login" target="_top">
              Войти <ArrowRight size={15} />
            </a>
            <button onClick={enterDemo}>Посмотреть пример</button>
          </div>
        )}

        <main>
          <div className="page_heading">
            <div>
              <div className="eyebrow">
                <span /> ВАШ ДОМАШНИЙ ПОМОЩНИК
              </div>
              <h1>
                {view === 'readings' ? (
                  <>
                    Показания.
                    <br className="mobile_break" /> В одном месте.
                  </>
                ) : view === 'receipts' ? (
                  <>
                    Квитанции.
                    <br className="mobile_break" /> Единый архив счетов.
                  </>
                ) : view === 'history' ? (
                  'Всё осталось в истории.'
                ) : (
                  'Каждому счёту — своё место.'
                )}
              </h1>
              <p>
                {view === 'readings'
                  ? 'Вода, тепло, газ и свет. Меньше вкладок, больше спокойствия.'
                  : view === 'receipts'
                    ? 'Единая квитанция «Мой дом», ТСЖ и городские службы. Учёт начислений и сверка со счётчиками.'
                    : view === 'history'
                      ? 'Ваши черновики, ответы поставщиков и сохранённые показания.'
                      : 'Добавьте лицевые счета и проверьте, как передаются показания.'}
              </p>
            </div>
            {view === 'readings' || view === 'receipts' ? (
              <div className="heading_controls_cluster">
                <div className="month_switch">
                  <button
                    className="icon_button"
                    aria-label="Предыдущий месяц"
                    onClick={() => setPeriod(shiftMonth(period, -1))}
                  >
                    <ChevronLeft size={17} />
                  </button>
                  <CalendarDays size={16} />
                  <span>{monthLabel(period)}</span>
                  <button
                    className="icon_button"
                    aria-label="Следующий месяц"
                    disabled={period >= bishkekPeriod()}
                    onClick={() => setPeriod(shiftMonth(period, 1))}
                  >
                    <ChevronRight size={17} />
                  </button>
                </div>
                {view === 'receipts' && (
                  <div className="receipt_actions_cluster">
                    <button
                      type="button"
                      className="secondary_button sync_mydom_button"
                      disabled={syncingMydom}
                      title="Загрузить начисления и квитанцию из сервиса Мой дом"
                      onClick={syncMydom}
                    >
                      <RefreshCw size={14} className={syncingMydom ? 'spin' : ''} />
                      <span>{syncingMydom ? 'Синхронизация...' : '⚡ Мой дом'}</span>
                    </button>
                    <button className="primary_button" onClick={() => setEditingReceipt('new')}>
                      <Plus size={16} /> Добавить квитанцию
                    </button>
                  </div>
                )}
              </div>
            ) : (
              <a
                className={'secondary_button ' + (!authenticated || demo ? 'disabled_link' : '')}
                href={authenticated && !demo ? '/api/export' : undefined}
                aria-disabled={!authenticated || demo}
              >
                <Download size={16} /> Экспорт JSON
              </a>
            )}
          </div>

          {view === 'readings' && (
            <ReadingsView
              period={period}
              liveEnabled={liveEnabled}
              accounts={accounts}
              readings={readings}
              activeReadings={activeReadings}
              values={values}
              errors={errors}
              busy={busy}
              onChangeValue={(p, meterId, val) =>
                setValues((v) => ({ ...v, [p]: { ...v[p], [meterId]: val } }))
              }
              onSaveCard={saveCard}
              onPrepare={prepare}
              onEditAccount={setEditing}
              onGoConnections={() => setView('connections')}
            />
          )}

          {view === 'receipts' && (
            <ReceiptsView
              period={period}
              activeReadings={activeReadings}
              monthlyReceipts={monthlyReceipts}
              filteredReceipts={filteredReceipts}
              receiptFilter={receiptFilter}
              checkingChannels={checkingChannels}
              syncingMydom={syncingMydom}
              onFilterChange={setReceiptFilter}
              onCheckChannels={checkOpenChannels}
              onSyncAll={syncAllReceipts}
              onNewReceipt={() => setEditingReceipt('new')}
              onViewReceipt={setViewingReceipt}
              onEditReceipt={setEditingReceipt}
              onPayReceipt={setPaymentReceipt}
              onDeleteReceipt={deleteReceipt}
            />
          )}

          {view === 'connections' && (
            <ConnectionsView
              accounts={accounts}
              internetSettings={internetSettings}
              onEditAccount={setEditing}
              onOpenMydom={() => setMydomModalOpen(true)}
              onOpenInternet={() => setInternetModalOpen(true)}
            />
          )}

          {view === 'history' && (
            <HistoryView
              readings={readings}
              filter={filter}
              onFilterChange={setFilter}
              onCopy={copyReading}
              onGoReadings={() => setView('readings')}
            />
          )}

          <footer className="page_footer">
            <span>
              Bill Hub. <span>Маленькие дела. Большое спокойствие.</span>
            </span>
            <span>Asia/Bishkek · UTC+6</span>
          </footer>
        </main>
      </div>

      {editing && (
        <AccountModal
          provider={editing}
          existing={accounts.find((a) => a.provider === editing)}
          onSave={saveAccount}
          onClose={() => setEditing(null)}
        />
      )}

      {review && (
        <ReviewSubmitModal
          period={period}
          demo={demo}
          liveEnabled={liveEnabled}
          busy={busy}
          checked={checked}
          activeReadings={activeReadings}
          onCheckedChange={setChecked}
          onSendOne={sendOne}
          onSendAll={sendAll}
          onCopy={copyReading}
          onClose={() => setReview(false)}
        />
      )}

      {editingReceipt && (
        <ReceiptModal
          existing={editingReceipt === 'new' ? null : editingReceipt}
          defaultPeriod={period}
          onSave={saveReceipt}
          onClose={() => setEditingReceipt(null)}
        />
      )}

      {viewingReceipt && (
        <ReceiptViewModal
          receipt={viewingReceipt}
          onEdit={() => {
            const target = viewingReceipt;
            setViewingReceipt(null);
            setEditingReceipt(target);
          }}
          onDelete={async () => {
            await deleteReceipt(viewingReceipt.id);
            setViewingReceipt(null);
          }}
          onManagePayment={() => {
            const target = viewingReceipt;
            setViewingReceipt(null);
            setPaymentReceipt(target);
          }}
          onClose={() => setViewingReceipt(null)}
        />
      )}

      {paymentReceipt && (
        <PaymentConfirmModal
          receipt={paymentReceipt}
          onSave={saveReceiptPayment}
          onClose={() => setPaymentReceipt(null)}
        />
      )}

      <MydomSettingsModal
        open={mydomModalOpen}
        settings={mydomSettings}
        syncing={syncingMydom}
        onClose={() => setMydomModalOpen(false)}
        onChange={setMydomSettings}
        onSync={syncMydom}
      />

      <InternetSettingsModal
        open={internetModalOpen}
        settings={internetSettings}
        period={period}
        onClose={() => setInternetModalOpen(false)}
        onChange={setInternetSettings}
        onCreateReceipt={createInternetReceipt}
      />

      <ChannelsCheckModal
        open={channelsModalOpen}
        loading={checkingChannels}
        data={channelsData}
        onClose={() => setChannelsModalOpen(false)}
        onRecheck={checkOpenChannels}
      />

      {notice && (
        <div className="toast" role="status">
          <Info size={18} />
          <span>{notice}</span>
          <button aria-label="Скрыть уведомление" onClick={() => setNotice('')}>
            <X size={16} />
          </button>
        </div>
      )}
    </div>
  );
}
