'use client';

import {
  Building2,
  CalendarDays,
  Check,
  CheckCircle2,
  CreditCard,
  Eye,
  FileText,
  Plus,
  Printer,
  Receipt as ReceiptIcon,
  RefreshCw,
  Settings2,
  Sparkles,
  Trash2,
} from 'lucide-react';
import { monthLabel, receiptCategories, type Reading, type Receipt } from '@/shared/lib';
import { downloadReceiptDoc, printReceiptDoc } from '@/entities/receipt';

export function ReceiptsView({
  period,
  activeReadings,
  monthlyReceipts,
  filteredReceipts,
  receiptFilter,
  checkingChannels,
  syncingMydom,
  onFilterChange,
  onCheckChannels,
  onSyncAll,
  onNewReceipt,
  onViewReceipt,
  onEditReceipt,
  onPayReceipt,
  onDeleteReceipt,
}: {
  period: string;
  activeReadings: Reading[];
  monthlyReceipts: Receipt[];
  filteredReceipts: Receipt[];
  receiptFilter: 'all' | 'unpaid' | 'paid';
  checkingChannels: boolean;
  syncingMydom: boolean;
  onFilterChange: (f: 'all' | 'unpaid' | 'paid') => void;
  onCheckChannels: () => Promise<void>;
  onSyncAll: () => Promise<void>;
  onNewReceipt: () => void;
  onViewReceipt: (r: Receipt) => void;
  onEditReceipt: (r: Receipt) => void;
  onPayReceipt: (r: Receipt) => void;
  onDeleteReceipt: (id: string) => Promise<void>;
}) {
  const totalInvoiced = monthlyReceipts.reduce((sum, r) => sum + (Number(r.amount) || 0), 0);
  const totalPaid = monthlyReceipts.reduce((sum, r) => sum + (Number(r.paidAmount) || 0), 0);
  const totalRemaining = Math.max(0, totalInvoiced - totalPaid);

  return (
    <section className="receipts_section">
      <div className="receipts_overview">
        <div className="receipt_kpi_card">
          <div className="kpi_top">
            <span className="stat_icon">
              <ReceiptIcon size={18} />
            </span>
            <small>Всего начислено</small>
          </div>
          <strong>
            {totalInvoiced.toLocaleString('ru-RU', { minimumFractionDigits: 2 })} <span>сом</span>
          </strong>
        </div>

        <div className="receipt_kpi_card">
          <div className="kpi_top">
            <span className="stat_icon green">
              <CheckCircle2 size={18} />
            </span>
            <small>Оплачено</small>
          </div>
          <strong className="green_text">
            {totalPaid.toLocaleString('ru-RU', { minimumFractionDigits: 2 })} <span>сом</span>
          </strong>
        </div>

        <div className="receipt_kpi_card">
          <div className="kpi_top">
            <span className={'stat_icon ' + (totalRemaining > 0 ? 'orange' : 'green')}>
              <CalendarDays size={18} />
            </span>
            <small>Остаток к оплате</small>
          </div>
          <strong className={totalRemaining > 0 ? 'orange_text' : 'green_text'}>
            {totalRemaining.toLocaleString('ru-RU', { minimumFractionDigits: 2 })} <span>сом</span>
          </strong>
        </div>

        <div className="receipt_kpi_card">
          <div className="kpi_top">
            <span className="stat_icon">
              <Building2 size={18} />
            </span>
            <small>В архиве за месяц</small>
          </div>
          <strong>
            {monthlyReceipts.length}
            <span> квитанций</span>
          </strong>
        </div>
      </div>

      {activeReadings.length > 0 && (
        <div className="receipt_crosscheck_banner">
          <div className="crosscheck_icon">
            <Sparkles size={20} />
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
        <div className="receipts_filter_tabs" role="tablist" aria-label="Фильтр квитанций">
          <button
            type="button"
            role="tab"
            aria-selected={receiptFilter === 'all'}
            className={'tab_pill ' + (receiptFilter === 'all' ? 'active' : '')}
            onClick={() => onFilterChange('all')}
          >
            Все ({monthlyReceipts.length})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={receiptFilter === 'unpaid'}
            className={'tab_pill ' + (receiptFilter === 'unpaid' ? 'active' : '')}
            onClick={() => onFilterChange('unpaid')}
          >
            Ожидают оплаты (
            {monthlyReceipts.filter((r) => r.status === 'unpaid' || r.status === 'partial').length})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={receiptFilter === 'paid'}
            className={'tab_pill ' + (receiptFilter === 'paid' ? 'active' : '')}
            onClick={() => onFilterChange('paid')}
          >
            Оплаченные ({monthlyReceipts.filter((r) => r.status === 'paid').length})
          </button>
        </div>

        <div className="receipts_toolbar_actions">
          <button
            className="secondary_button"
            onClick={onCheckChannels}
            disabled={checkingChannels}
            title="Опросить открытые шлюзы Бишкекводоканала и Газпрома"
          >
            <RefreshCw size={15} className={checkingChannels ? 'spin' : ''} />
            {checkingChannels ? 'Опрос...' : 'Сверить открытые каналы'}
          </button>
          <button
            className="secondary_button"
            onClick={onSyncAll}
            disabled={syncingMydom}
            title="Синхронизировать начисления Мэрии г. Бишкек и ОАО НЭСК"
          >
            <Sparkles size={15} className={syncingMydom ? 'spin' : ''} />
            {syncingMydom ? 'Сбор...' : 'Синхронизировать квитанции'}
          </button>
          <button className="primary_button" onClick={onNewReceipt}>
            <Plus size={16} /> Добавить квитанцию
          </button>
        </div>
      </div>

      {filteredReceipts.length === 0 ? (
        <div className="empty_receipts_state">
          <div className="empty_icon_box">
            <ReceiptIcon size={36} />
          </div>
          <h3>В архиве пока нет квитанций за {monthLabel(period)}</h3>
          <p>
            Сохраняйте единые квитанции из сервиса «Мой дом», счета ТСЖ и квитанции коммунальных
            служб. Вы сможете отслеживать историю начислений, контролировать оплату и прикреплять
            сканы или PDF.
          </p>
          <div className="empty_actions">
            <button className="primary_button" onClick={onNewReceipt}>
              <Sparkles size={16} /> Создать квитанцию «Мой дом»
            </button>
          </div>
        </div>
      ) : (
        <div className="receipts_grid">
          {filteredReceipts.map((r) => {
            const cat = receiptCategories[r.category] || receiptCategories.other;
            return (
              <article className="receipt_card" key={r.id}>
                <div className="receipt_card_header">
                  <span
                    className="receipt_category_badge"
                    style={{ backgroundColor: cat.color + '16', color: cat.color }}
                  >
                    {cat.badge}
                  </span>
                  <span className={'receipt_status_pill ' + r.status}>
                    {r.status === 'paid'
                      ? '✓ Оплачено'
                      : r.status === 'partial'
                        ? 'Частично'
                        : 'Ожидает оплаты'}
                  </span>
                </div>

                <div className="receipt_card_body">
                  <h3 onClick={() => onViewReceipt(r)}>{r.title}</h3>
                  {r.account && (
                    <p className="receipt_card_account">
                      Лицевой счёт: <strong>{r.account}</strong>
                    </p>
                  )}
                  <div className={'receipt_card_sum ' + r.status}>
                    <span className="sum_caption">
                      {r.status === 'paid'
                        ? 'Оплачено:'
                        : r.status === 'partial'
                          ? 'Остаток долга:'
                          : 'К оплате:'}
                    </span>
                    <div className="sum_val_line">
                      <strong>
                        {r.status === 'paid'
                          ? r.paidAmount || r.amount
                          : r.status === 'partial'
                            ? (Number(r.amount) - Number(r.paidAmount)).toFixed(2)
                            : r.amount}
                      </strong>
                      <span> сом</span>
                    </div>
                    {r.status === 'partial' && (
                      <small className="partial_detail">
                        из {r.amount} с. (оплачено {r.paidAmount} с.)
                      </small>
                    )}
                  </div>
                  {r.dueDate && r.status !== 'paid' && (
                    <p className="receipt_card_due">
                      <CalendarDays size={13} /> Срок оплаты: до {r.dueDate}
                    </p>
                  )}
                  {r.paidDate && r.status === 'paid' && (
                    <p className="receipt_card_due is_paid_date">
                      <CheckCircle2 size={13} /> Оплачено: {r.paidDate}
                    </p>
                  )}

                  {r.fileName && (
                    <div
                      className="receipt_attached_tag"
                      onClick={() => onViewReceipt(r)}
                      title="Нажмите для просмотра"
                    >
                      <FileText size={14} />
                      <span>{r.fileName}</span>
                    </div>
                  )}

                  {r.items && r.items.length > 0 && (
                    <div className="receipt_items_teaser">
                      <div className="teaser_header">
                        <small>Статьи начислений ({r.items.length}):</small>
                      </div>
                      <ul className="teaser_list">
                        {r.items.slice(0, 3).map((it, idx) => (
                          <li key={it.id || idx}>
                            <span>{it.name}</span>
                            <strong>{it.amount} с.</strong>
                          </li>
                        ))}
                        {r.items.length > 3 && (
                          <li className="teaser_more">
                            <button
                              type="button"
                              className="text_button"
                              onClick={() => onViewReceipt(r)}
                            >
                              + ещё {r.items.length - 3} стать(и/ей)...
                            </button>
                          </li>
                        )}
                      </ul>
                    </div>
                  )}
                </div>

                <div className="receipt_card_footer">
                  <button
                    type="button"
                    className={
                      'status_toggle_btn ' + (r.status === 'paid' ? 'is_paid' : 'is_unpaid')
                    }
                    onClick={() => onPayReceipt(r)}
                    title={
                      r.status === 'paid'
                        ? 'Квитанция оплачена. Нажмите для просмотра или отмены'
                        : 'Открыть подтверждение оплаты'
                    }
                  >
                    {r.status === 'paid' ? (
                      <>
                        <Check size={14} />
                        <span>Оплачено · Изменить</span>
                      </>
                    ) : (
                      <>
                        <CreditCard size={14} />
                        <span>Отметить оплату...</span>
                      </>
                    )}
                  </button>
                  <div className="receipt_card_actions">
                    <button
                      type="button"
                      className="icon_button"
                      title="Скачать счёт на оплату (приходящая квитанция)"
                      onClick={() => downloadReceiptDoc(r, 'bill')}
                    >
                      <FileText size={16} />
                    </button>
                    {r.status === 'paid' && (
                      <button
                        type="button"
                        className="icon_button"
                        style={{ color: '#16a34a' }}
                        title="Скачать оплаченную квитанцию с фискальным штампом"
                        onClick={() => downloadReceiptDoc(r, 'paid')}
                      >
                        <CheckCircle2 size={16} />
                      </button>
                    )}
                    <button
                      type="button"
                      className="icon_button"
                      title="Распечатать / Сохранить в PDF"
                      onClick={() => printReceiptDoc(r, r.status === 'paid' ? 'paid' : 'bill')}
                    >
                      <Printer size={16} />
                    </button>
                    <button
                      type="button"
                      className="icon_button"
                      title="Подробнее и просмотр"
                      onClick={() => onViewReceipt(r)}
                    >
                      <Eye size={16} />
                    </button>
                    <button
                      type="button"
                      className="icon_button"
                      title="Редактировать"
                      onClick={() => onEditReceipt(r)}
                    >
                      <Settings2 size={16} />
                    </button>
                    <button
                      type="button"
                      className="icon_button danger_icon"
                      title="Удалить"
                      onClick={() => onDeleteReceipt(r.id)}
                    >
                      <Trash2 size={16} />
                    </button>
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
