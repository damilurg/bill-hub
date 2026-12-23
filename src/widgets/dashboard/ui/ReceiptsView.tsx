'use client';

import { useState, type ChangeEvent } from 'react';
import {
  AlertCircle,
  Building2,
  CalendarClock,
  CalendarDays,
  Check,
  CheckCircle2,
  CreditCard,
  Eye,
  FileText,
  FileUp,
  Hand,
  Layers,
  LayoutGrid,
  List,
  LoaderCircle,
  Printer,
  Receipt as ReceiptIcon,
  RefreshCw,
  Settings2,
  ShieldCheck,
  Sparkles,
  Trash2,
} from 'lucide-react';
import {
  analyzeMonthlyReceipts,
  buildReceiptFeed,
  formatSom,
  monthLabel,
  receiptCategories,
  type InternetIntegrationSummary,
  type Reading,
  type Receipt,
} from '@/shared/lib';
import { detectProviderBadgeKind, ProviderBadge } from '@/shared/ui';
import { downloadReceiptDoc, printReceiptDoc } from '@/entities/receipt';

function bishkekTodayISO(): string {
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Asia/Bishkek',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(new Date());
  const y = parts.find((p) => p.type === 'year')?.value || '2026';
  const m = parts.find((p) => p.type === 'month')?.value || '01';
  const d = parts.find((p) => p.type === 'day')?.value || '01';
  return `${y}-${m}-${d}`;
}

export function ReceiptsView({
  period,
  activeReadings,
  allReceipts,
  monthlyReceipts,
  filteredReceipts,
  receiptFilter,
  internetSettings,
  checkingChannels,
  syncingMydom,
  reconciling,
  onFilterChange,
  onCheckChannels,
  onSyncAll,
  onReconcilePayments,
  onImportPdf,
  onNewReceipt,
  onOpenInternet,
  onCreateInternetBill,
  onQuickMarkInternetPaid,
  onViewReceipt,
  onEditReceipt,
  onPayReceipt,
  onDeleteReceipt,
}: {
  period: string;
  activeReadings: Reading[];
  allReceipts: Receipt[];
  monthlyReceipts: Receipt[];
  filteredReceipts: Receipt[];
  receiptFilter: 'all' | 'unpaid' | 'paid';
  internetSettings: InternetIntegrationSummary;
  checkingChannels: boolean;
  syncingMydom: boolean;
  reconciling: boolean;
  onFilterChange: (f: 'all' | 'unpaid' | 'paid') => void;
  onCheckChannels: () => Promise<void>;
  onSyncAll: () => Promise<void>;
  onReconcilePayments: () => Promise<void>;
  onImportPdf: (fileName: string, fileData: string) => Promise<void>;
  onNewReceipt: () => void;
  onOpenInternet: () => void;
  onCreateInternetBill: () => Promise<void>;
  onQuickMarkInternetPaid: () => Promise<void>;
  onViewReceipt: (r: Receipt) => void;
  onEditReceipt: (r: Receipt) => void;
  onPayReceipt: (r: Receipt) => void;
  onDeleteReceipt: (id: string) => Promise<void>;
}) {
  const [importingPdf, setImportingPdf] = useState(false);
  const [internetBusy, setInternetBusy] = useState(false);
  const [displayMode, setDisplayMode] = useState<'cards' | 'feed'>('cards');

  async function handleToolbarPdf(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file || file.size > 5 * 1024 * 1024) return;
    setImportingPdf(true);
    try {
      const dataUrl = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : '');
        reader.onerror = () => reject(new Error('Не удалось прочитать PDF.'));
        reader.readAsDataURL(file);
      });
      await onImportPdf(file.name, dataUrl);
    } finally {
      setImportingPdf(false);
    }
  }

  const todayISO = bishkekTodayISO();
  const analysis = analyzeMonthlyReceipts(
    monthlyReceipts,
    allReceipts,
    internetSettings,
    period,
    todayISO,
  );
  const {
    dueNow,
    upcoming,
    paid,
    duplicates,
    effective,
    duplicateIds,
    factualDueNow,
    factualPaid,
    internetStatus,
  } = analysis;
  const effectiveFiltered = filteredReceipts.filter((r) => !duplicateIds.has(r.id));
  const paidPct = effective.length ? Math.round((paid.length / effective.length) * 100) : 0;
  const feedGroups = buildReceiptFeed(
    receiptFilter === 'all' ? effective : effectiveFiltered,
    todayISO,
    24,
  );

  function renderReceiptCard(r: Receipt, isDuplicate = false) {
    const cat = receiptCategories[r.category] || receiptCategories.other;
    const isPaid = r.status === 'paid';
    const remaining = Math.max(0, (Number(r.amount) || 0) - (Number(r.paidAmount) || 0));
    const isUpcoming =
      !isPaid && r.category === 'internet' && Boolean(r.dueDate && r.dueDate > todayISO);
    const badgeKind = detectProviderBadgeKind(r.category === 'other' ? r.title : r.category);

    return (
      <article
        className={
          'receipt_card ' +
          (isDuplicate
            ? 'is_duplicate_card'
            : isPaid
              ? 'is_paid_card'
              : isUpcoming
                ? 'is_upcoming_card'
                : 'is_unpaid_card')
        }
        key={r.id}
      >
        <div className="receipt_card_header">
          <div className="receipt_card_identity">
            <ProviderBadge kind={badgeKind} size={34} />
            <span
              className="receipt_category_badge"
              style={{ backgroundColor: cat.color + '16', color: cat.color }}
            >
              {cat.badge}
            </span>
          </div>
          {isDuplicate ? (
            <span className="receipt_status_pill duplicate">Дубль · не суммируется</span>
          ) : isUpcoming ? (
            <span className="receipt_status_pill upcoming">Оплата в будущем</span>
          ) : (
            <span className={'receipt_status_pill ' + r.status}>
              {isPaid ? '✓ Оплачено' : r.status === 'partial' ? 'Частично' : 'Ожидает оплаты'}
            </span>
          )}
        </div>

        <div className="receipt_card_body">
          <h3 onClick={() => onViewReceipt(r)}>{r.title}</h3>
          {r.account && (
            <p className="receipt_card_account">
              Лицевой счёт: <strong>{r.account}</strong>
            </p>
          )}
          <div className={'receipt_card_sum ' + (isDuplicate ? 'duplicate' : r.status)}>
            <span className="sum_caption">
              {isDuplicate
                ? 'Учтено в Единой квитанции:'
                : isPaid
                  ? 'Оплачено:'
                  : isUpcoming
                    ? 'Запланировано:'
                    : r.status === 'partial'
                      ? 'Остаток долга:'
                      : 'Общая сумма:'}
            </span>
            <div className="sum_val_line">
              <strong>
                {formatSom(
                  isPaid ? r.paidAmount || r.amount : r.status === 'partial' ? remaining : r.amount,
                )}
              </strong>
              <span> сом</span>
            </div>
            {r.status === 'partial' && !isDuplicate && (
              <small className="partial_detail">
                из {formatSom(r.amount)} с. (оплачено {formatSom(r.paidAmount)} с.)
              </small>
            )}
          </div>

          {r.dueDate && !isPaid && (
            <p className="receipt_card_due">
              <CalendarDays size={13} aria-hidden="true" /> Срок оплаты: до {r.dueDate}
            </p>
          )}
          {isPaid && (
            <div className="receipt_paid_meta">
              <span className="receipt_paid_stamp">
                <ShieldCheck size={13} aria-hidden="true" />
                {r.paidDate ? `Оплачено ${r.paidDate}` : 'Оплачено'}
                {r.paymentMethod ? ` · ${r.paymentMethod}` : ''}
              </span>
              {r.transactionId && (
                <span className="receipt_txn_chip" title="Номер транзакции / чека">
                  Чек {r.transactionId}
                </span>
              )}
            </div>
          )}

          {r.fileName && (
            <div
              className="receipt_attached_tag"
              onClick={() => onViewReceipt(r)}
              title="Нажмите для просмотра"
            >
              <FileText size={14} aria-hidden="true" />
              <span>{r.fileName}</span>
            </div>
          )}

          {r.items && r.items.length > 0 && (
            <div className="mydom_breakdown_sheet">
              <div className="mydom_breakdown_head">
                <small>Поставщики в квитанции ({r.items.length})</small>
              </div>
              <ul className="mydom_breakdown_list">
                {r.items.slice(0, 4).map((it, idx) => (
                  <li key={it.id || idx} className="mydom_breakdown_row">
                    <ProviderBadge kind={detectProviderBadgeKind(it.name)} size={28} />
                    <span className="mydom_breakdown_name">{it.name}</span>
                    <strong className="mydom_breakdown_amt">{formatSom(it.amount)} сом</strong>
                  </li>
                ))}
                {r.items.length > 4 && (
                  <li className="mydom_breakdown_more">
                    <button type="button" className="text_button" onClick={() => onViewReceipt(r)}>
                      + ещё {r.items.length - 4} позиц.
                    </button>
                  </li>
                )}
              </ul>
            </div>
          )}
        </div>

        <div className="receipt_card_footer">
          {isDuplicate ? (
            <button
              type="button"
              className="secondary_button small_btn danger_text"
              onClick={() => onDeleteReceipt(r.id)}
            >
              <Trash2 size={14} aria-hidden="true" /> Удалить дубль
            </button>
          ) : (
            <button
              type="button"
              className={'status_toggle_btn ' + (isPaid ? 'is_paid' : 'is_unpaid')}
              onClick={() => onPayReceipt(r)}
              title={
                isPaid
                  ? 'Квитанция оплачена. Нажмите для просмотра чека или отмены'
                  : 'Отметить оплату (О!Деньги, MBANK, MegaPay и др.)'
              }
            >
              {isPaid ? (
                <>
                  <Check size={14} aria-hidden="true" />
                  <span>Оплачено · Изменить</span>
                </>
              ) : (
                <>
                  <CreditCard size={14} aria-hidden="true" />
                  <span>Отметить оплату...</span>
                </>
              )}
            </button>
          )}
          <div className="receipt_card_actions">
            {!isPaid && !isDuplicate && (
              <button
                type="button"
                className="icon_button"
                title="Скачать счёт на оплату (ELQR)"
                onClick={() => downloadReceiptDoc(r, 'bill')}
              >
                <FileText size={16} aria-hidden="true" />
              </button>
            )}
            {isPaid && (
              <button
                type="button"
                className="icon_button"
                style={{ color: '#1b7352' }}
                title="Скачать оплаченную квитанцию со штампом «ОПЛАЧЕНО»"
                onClick={() => downloadReceiptDoc(r, 'paid')}
              >
                <CheckCircle2 size={16} aria-hidden="true" />
              </button>
            )}
            <button
              type="button"
              className="icon_button"
              title="Распечатать / Сохранить в PDF"
              onClick={() => printReceiptDoc(r, isPaid ? 'paid' : 'bill')}
            >
              <Printer size={16} aria-hidden="true" />
            </button>
            <button
              type="button"
              className="icon_button"
              title="Открыть квитанцию"
              onClick={() => onViewReceipt(r)}
            >
              <Eye size={16} aria-hidden="true" />
            </button>
            <button
              type="button"
              className="icon_button"
              title="Редактировать"
              onClick={() => onEditReceipt(r)}
            >
              <Settings2 size={16} aria-hidden="true" />
            </button>
            <button
              type="button"
              className="icon_button danger_icon"
              title="Удалить"
              onClick={() => {
                if (confirm('Удалить квитанцию?')) {
                  onDeleteReceipt(r.id);
                }
              }}
            >
              <Trash2 size={15} aria-hidden="true" />
            </button>
          </div>
        </div>
      </article>
    );
  }

  return (
    <section className="receipts_section">
      {/* Moy Dom–inspired Property Status Hero Card */}
      <div className={'mydom_home_hero ' + (dueNow.length > 0 ? 'has_due' : 'all_settled')}>
        <div className="mydom_hero_left">
          <div className="mydom_hero_top_row">
            <span className="mydom_hero_icon" aria-hidden="true">
              <Building2 size={18} />
            </span>
            <span className="mydom_hero_city">г. Бишкек · Мой дом</span>
            <span className="mydom_hero_period_pill">{monthLabel(period)}</span>
          </div>
          <h2 className="mydom_hero_title">
            {dueNow.length === 1
              ? `Осталось оплатить: ${formatSom(factualDueNow)} сом`
              : dueNow.length > 1
                ? `Осталось оплатить ${dueNow.length} ${dueNow.length < 5 ? 'счёта' : 'счетов'} по факту`
                : effective.length > 0
                  ? `Все счета за ${monthLabel(period)} закрыты`
                  : `Счета за ${monthLabel(period)}`}
          </h2>
          <div className="mydom_hero_pills">
            {dueNow.length > 0 ? (
              <span className="mydom_status_pill due">
                <Hand size={14} aria-hidden="true" />
                Есть задолженности · {dueNow.length}{' '}
                {dueNow.length === 1 ? 'счёт' : dueNow.length < 5 ? 'счёта' : 'счетов'}
              </span>
            ) : (
              <span className="mydom_status_pill ok">
                <CheckCircle2 size={14} aria-hidden="true" />
                Задолженностей нет
              </span>
            )}
            {factualPaid > 0 && (
              <span className="mydom_meta_chip">Оплачено: {formatSom(factualPaid)} сом</span>
            )}
            {duplicates.length > 0 && (
              <span className="mydom_meta_chip">{duplicates.length} дубль исключён</span>
            )}
          </div>
        </div>

        <div className="mydom_hero_right">
          <div className="mydom_hero_partners" aria-label="Подключённые службы Бишкека">
            <ProviderBadge kind="water" size={32} />
            <ProviderBadge kind="heat" size={32} />
            <ProviderBadge kind="tazalyk" size={32} />
            <ProviderBadge kind="electricity" size={32} />
            <ProviderBadge kind="internet" size={32} />
          </div>
          <div className="mydom_hero_actions">
            <label
              htmlFor="toolbar_pdf_import"
              className="mydom_hero_btn solid"
              title="Загрузить PDF из «Мой дом» / «Мой свет» или чек О!Деньги / MBANK"
            >
              {importingPdf ? (
                <LoaderCircle size={14} className="spin" aria-hidden="true" />
              ) : (
                <FileUp size={14} aria-hidden="true" />
              )}
              {importingPdf ? 'Разбор PDF…' : 'Импорт PDF / Чека'}
            </label>
            <button
              type="button"
              className="mydom_hero_btn ghost"
              onClick={onReconcilePayments}
              disabled={reconciling}
            >
              <ShieldCheck size={14} className={reconciling ? 'spin' : ''} aria-hidden="true" />
              {reconciling ? 'Сверка…' : 'Сверить оплаты'}
            </button>
          </div>
        </div>
      </div>

      <div className="receipts_factual_grid">
        <div className="factual_due_card">
          <div className="factual_card_head">
            <div className="factual_title_wrap">
              {dueNow.length === 0 ? (
                <>
                  <span className="factual_icon ok">
                    <CheckCircle2 size={18} aria-hidden="true" />
                  </span>
                  <div>
                    <h3>По факту за {monthLabel(period)} — всё оплачено</h3>
                    <small>
                      Закрыто {paid.length} из {effective.length} уникальных счетов
                      {duplicates.length > 0 ? ` · ${duplicates.length} дубль исключён` : ''}
                    </small>
                  </div>
                </>
              ) : (
                <>
                  <span className="factual_icon warn">
                    <AlertCircle size={18} aria-hidden="true" />
                  </span>
                  <div>
                    <h3>Осталось оплатить по факту ({dueNow.length})</h3>
                    <small>
                      Каждый счёт показан отдельно без дублей и без лишнего суммирования
                      {duplicates.length > 0
                        ? ` · ${duplicates.length} дубль скрыт из расчёта`
                        : ''}
                    </small>
                  </div>
                </>
              )}
            </div>
            {effective.length > 0 && (
              <div className="factual_progress_pill" title={`Закрыто ${paidPct}% счетов`}>
                <span>{paidPct}%</span>
                <div className="mini_track" aria-hidden="true">
                  <div className="mini_fill" style={{ width: `${paidPct}%` }} />
                </div>
              </div>
            )}
          </div>

          {effective.length === 0 ? (
            <p className="factual_empty_hint">
              Загрузите PDF из «Мой дом» / «Мой свет» или добавьте квитанцию вручную — здесь сразу
              появится точный список к оплате.
            </p>
          ) : (
            <div className="factual_rows">
              {dueNow.map((r) => {
                const rem = Math.max(0, (Number(r.amount) || 0) - (Number(r.paidAmount) || 0));
                return (
                  <div className="factual_row unpaid" key={r.id}>
                    <ProviderBadge
                      kind={detectProviderBadgeKind(r.category === 'other' ? r.title : r.category)}
                      size={32}
                    />
                    <div className="factual_row_info" onClick={() => onViewReceipt(r)}>
                      <strong>{r.title}</strong>
                      <small>
                        {r.dueDate ? `До ${r.dueDate}` : 'Ожидает оплаты'}
                        {r.account ? ` · Л/с ${r.account}` : ''}
                      </small>
                    </div>
                    <strong className="factual_row_amt crimson_text">{formatSom(rem)} сом</strong>
                    <button
                      type="button"
                      className="secondary_button small_btn"
                      onClick={() => onPayReceipt(r)}
                    >
                      Оплатил
                    </button>
                  </div>
                );
              })}

              {upcoming.map((r) => (
                <div className="factual_row upcoming" key={r.id}>
                  <ProviderBadge
                    kind={detectProviderBadgeKind(r.category === 'other' ? r.title : r.category)}
                    size={32}
                  />
                  <div className="factual_row_info" onClick={() => onViewReceipt(r)}>
                    <strong>{r.title}</strong>
                    <small>Оплата в будущем · до {r.dueDate}</small>
                  </div>
                  <strong className="factual_row_amt">{formatSom(r.amount)} сом</strong>
                  <button
                    type="button"
                    className="secondary_button small_btn"
                    onClick={() => onPayReceipt(r)}
                  >
                    Отметить
                  </button>
                </div>
              ))}

              {paid.map((r) => (
                <div className="factual_row paid" key={r.id}>
                  <ProviderBadge
                    kind={detectProviderBadgeKind(r.category === 'other' ? r.title : r.category)}
                    size={32}
                  />
                  <div className="factual_row_info" onClick={() => onViewReceipt(r)}>
                    <strong>{r.title}</strong>
                    <small>
                      Оплачено{r.paidDate ? ` ${r.paidDate}` : ''}
                      {r.paymentMethod ? ` · ${r.paymentMethod}` : ''}
                    </small>
                  </div>
                  <strong className="factual_row_amt green_text">
                    {formatSom(r.paidAmount || r.amount)} сом
                  </strong>
                  <span className="factual_done_tag">
                    <Check size={12} aria-hidden="true" /> Закрыто
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className={`internet_status_card state_${internetStatus.state}`}>
          <div className="factual_card_head">
            <div className="factual_title_wrap">
              <ProviderBadge kind="internet" size={38} />
              <div>
                <h3>{internetStatus.providerName}</h3>
                <small>
                  {internetStatus.account ? `Л/с ${internetStatus.account}` : 'Интернет и ТВ'}
                  {Number(internetStatus.tariff) > 0
                    ? ` · ${formatSom(internetStatus.tariff)} сом/мес`
                    : ''}
                </small>
              </div>
            </div>
            <span className={`internet_state_badge ${internetStatus.state}`}>
              {internetStatus.state === 'paid'
                ? '✓ Оплачено'
                : internetStatus.state === 'live_covered'
                  ? '✓ Баланс ОК'
                  : internetStatus.state === 'upcoming'
                    ? 'В будущем'
                    : internetStatus.state === 'due_now'
                      ? 'К оплате'
                      : 'Не настроен'}
            </span>
          </div>

          <div className="internet_status_body">
            <strong>{internetStatus.headline}</strong>
            <p>{internetStatus.detail}</p>
            {internetStatus.nextDueDate && (
              <div className="internet_next_pill">
                <CalendarClock size={14} aria-hidden="true" />
                <span>
                  {internetStatus.state === 'paid' || internetStatus.state === 'live_covered'
                    ? 'Следующее списание:'
                    : 'Срок оплаты:'}{' '}
                  <strong>{internetStatus.nextDueDate}</strong>
                  {internetStatus.daysUntil !== null && internetStatus.daysUntil > 0
                    ? ` (через ${internetStatus.daysUntil} дн.)`
                    : ''}
                </span>
              </div>
            )}
          </div>

          <div className="internet_status_actions">
            {internetStatus.state === 'unconfigured' ? (
              <button type="button" className="primary_button small_btn" onClick={onOpenInternet}>
                <Settings2 size={14} aria-hidden="true" /> Подключить провайдера
              </button>
            ) : (
              <>
                {internetStatus.state !== 'paid' && (
                  <button
                    type="button"
                    className="primary_button small_btn"
                    disabled={internetBusy}
                    onClick={async () => {
                      if (internetStatus.currentReceipt) {
                        onPayReceipt(internetStatus.currentReceipt);
                        return;
                      }
                      setInternetBusy(true);
                      try {
                        await onQuickMarkInternetPaid();
                      } finally {
                        setInternetBusy(false);
                      }
                    }}
                  >
                    {internetBusy ? (
                      <LoaderCircle size={14} className="spin" aria-hidden="true" />
                    ) : (
                      <Check size={14} aria-hidden="true" />
                    )}
                    Уже оплатил за {monthLabel(period)}
                  </button>
                )}
                {!internetStatus.currentReceipt && internetStatus.state !== 'paid' && (
                  <button
                    type="button"
                    className="secondary_button small_btn"
                    disabled={internetBusy}
                    onClick={async () => {
                      setInternetBusy(true);
                      try {
                        await onCreateInternetBill();
                      } finally {
                        setInternetBusy(false);
                      }
                    }}
                  >
                    Добавить счёт
                  </button>
                )}
                <button
                  type="button"
                  className="secondary_button small_btn"
                  onClick={onOpenInternet}
                >
                  <Settings2 size={14} aria-hidden="true" /> Настроить / Баланс
                </button>
              </>
            )}
          </div>
        </div>
      </div>

      {activeReadings.length > 0 && (
        <div className="receipt_crosscheck_banner">
          <div className="crosscheck_icon">
            <Sparkles size={20} aria-hidden="true" />
          </div>
          <div className="crosscheck_content">
            <strong>Сверка с переданными показаниями приборов учёта</strong>
            <p>
              За {monthLabel(period)} в Bill-Hub зафиксированы показания:{' '}
              {activeReadings
                .flatMap((r) => r.values)
                .map((v) => `${v.label}: ${v.value} ${v.unit}`)
                .join(' · ')}
              . Объёмы воды, газа и электричества можно сверить со строками в квитанции «Мой дом».
            </p>
          </div>
        </div>
      )}

      <div className="receipts_toolbar">
        <div className="receipts_toolbar_left">
          <div className="receipts_filter_tabs" role="tablist" aria-label="Фильтр квитанций">
            <button
              type="button"
              role="tab"
              aria-selected={receiptFilter === 'all'}
              className={'tab_pill ' + (receiptFilter === 'all' ? 'active' : '')}
              onClick={() => onFilterChange('all')}
            >
              Все ({effective.length})
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={receiptFilter === 'unpaid'}
              className={'tab_pill ' + (receiptFilter === 'unpaid' ? 'active' : '')}
              onClick={() => onFilterChange('unpaid')}
            >
              К оплате ({dueNow.length + upcoming.length})
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={receiptFilter === 'paid'}
              className={'tab_pill ' + (receiptFilter === 'paid' ? 'active' : '')}
              onClick={() => onFilterChange('paid')}
            >
              Оплаченные ({paid.length})
            </button>
          </div>

          <div className="view_mode_toggle" role="group" aria-label="Вид отображения квитанций">
            <button
              type="button"
              className={'view_mode_btn' + (displayMode === 'cards' ? ' active' : '')}
              aria-pressed={displayMode === 'cards'}
              onClick={() => setDisplayMode('cards')}
            >
              <LayoutGrid size={14} aria-hidden="true" /> Карточки
            </button>
            <button
              type="button"
              className={'view_mode_btn' + (displayMode === 'feed' ? ' active' : '')}
              aria-pressed={displayMode === 'feed'}
              onClick={() => setDisplayMode('feed')}
            >
              <List size={14} aria-hidden="true" /> Лента «Мой дом»
            </button>
          </div>
        </div>

        <div className="receipts_toolbar_actions">
          <input
            id="toolbar_pdf_import"
            type="file"
            accept=".pdf,application/pdf"
            style={{ display: 'none' }}
            disabled={importingPdf}
            onChange={handleToolbarPdf}
          />
          <button
            type="button"
            className="secondary_button"
            onClick={onCheckChannels}
            disabled={checkingChannels}
            title="Опросить открытые шлюзы Бишкекводоканала и Газпрома"
          >
            <RefreshCw size={15} className={checkingChannels ? 'spin' : ''} aria-hidden="true" />
            {checkingChannels ? 'Опрос...' : 'Открытые каналы'}
          </button>
          <button
            type="button"
            className="secondary_button"
            onClick={onSyncAll}
            disabled={syncingMydom}
            title="Подтянуть счёт Бишкектеплосети (без дублей с Единой квитанцией), Интернет и «Мой дом»"
          >
            <Sparkles size={15} className={syncingMydom ? 'spin' : ''} aria-hidden="true" />
            {syncingMydom ? 'Сбор...' : 'Синхронизировать'}
          </button>
        </div>
      </div>

      {effectiveFiltered.length === 0 && duplicates.length === 0 ? (
        <div className="empty_receipts_state">
          <div className="empty_icon_box">
            <ReceiptIcon size={36} aria-hidden="true" />
          </div>
          <h3>В архиве пока нет квитанций за {monthLabel(period)}</h3>
          <p>
            Сохраняйте единые квитанции из сервиса «Мой дом», счета ТСЖ и квитанции коммунальных
            служб. Вы сможете отслеживать оплату и прикреплять PDF-чеки.
          </p>
          <div className="empty_actions">
            <button className="primary_button" onClick={onNewReceipt}>
              <Sparkles size={16} aria-hidden="true" /> Создать квитанцию «Мой дом»
            </button>
          </div>
        </div>
      ) : displayMode === 'feed' ? (
        <div className="mydom_feed_shell">
          {feedGroups.map((group) => (
            <div className="mydom_feed_day" key={group.dateISO}>
              <div className="mydom_feed_date">{group.dateLabel}</div>
              <div className="mydom_feed_card">
                {group.entries.map((entry) => (
                  <div className="mydom_feed_item" key={entry.id}>
                    <button
                      type="button"
                      className="mydom_feed_main"
                      onClick={() => onViewReceipt(entry.receipt)}
                    >
                      <ProviderBadge kind={detectProviderBadgeKind(entry.badgeHint)} size={42} />
                      <div className="mydom_feed_copy">
                        <strong>{entry.providerTitle}</strong>
                        <p>{entry.subtitle}</p>
                        <span className={'mydom_feed_amount ' + entry.tone}>
                          {formatSom(entry.amount)} сом
                        </span>
                      </div>
                    </button>
                    <div className="mydom_feed_action">
                      {entry.tone === 'paid' ? (
                        <span className="factual_done_tag">
                          <Check size={12} aria-hidden="true" /> Оплачено
                        </span>
                      ) : (
                        <button
                          type="button"
                          className="secondary_button small_btn"
                          onClick={() => onPayReceipt(entry.receipt)}
                        >
                          Отметить оплату
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      ) : receiptFilter === 'all' ? (
        <div className="receipts_grouped_lists">
          {dueNow.length > 0 && (
            <div className="receipts_group_section">
              <div className="receipts_group_header unpaid">
                <span className="group_dot unpaid" aria-hidden="true" />
                <h3>Требуют оплаты сейчас ({dueNow.length})</h3>
                <span className="history_month_rule" aria-hidden="true" />
              </div>
              <div className="receipts_grid">{dueNow.map((r) => renderReceiptCard(r, false))}</div>
            </div>
          )}

          {upcoming.length > 0 && (
            <div className="receipts_group_section">
              <div className="receipts_group_header upcoming">
                <span className="group_dot upcoming" aria-hidden="true" />
                <h3>Запланировано на будущее ({upcoming.length})</h3>
                <span className="history_month_rule" aria-hidden="true" />
              </div>
              <div className="receipts_grid">
                {upcoming.map((r) => renderReceiptCard(r, false))}
              </div>
            </div>
          )}

          {paid.length > 0 && (
            <div className="receipts_group_section">
              <div className="receipts_group_header paid">
                <span className="group_dot paid" aria-hidden="true" />
                <h3>Уже оплачено ({paid.length})</h3>
                <span className="history_month_rule" aria-hidden="true" />
              </div>
              <div className="receipts_grid">{paid.map((r) => renderReceiptCard(r, false))}</div>
            </div>
          )}

          {duplicates.length > 0 && (
            <div className="receipts_group_section">
              <div className="receipts_group_header duplicate">
                <Layers size={14} aria-hidden="true" />
                <h3>Дубликаты / уже учтено в Единой квитанции ({duplicates.length})</h3>
                <span className="history_month_rule" aria-hidden="true" />
              </div>
              <div className="receipts_grid">
                {duplicates.map((r) => renderReceiptCard(r, true))}
              </div>
            </div>
          )}
        </div>
      ) : (
        <div className="receipts_grid">
          {effectiveFiltered.map((r) => renderReceiptCard(r, false))}
        </div>
      )}
    </section>
  );
}
