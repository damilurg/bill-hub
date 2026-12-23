'use client';

import { useState } from 'react';
import {
  Activity,
  AlertTriangle,
  ArrowRight,
  ArrowUpRight,
  CalendarDays,
  Check,
  CheckCircle2,
  Clock,
  Copy,
  FileEdit,
  History,
  Info,
  RotateCcw,
  TrendingUp,
} from 'lucide-react';
import {
  monthLabel,
  PROVIDERS,
  providers,
  STATUS_LABELS,
  type ProviderId,
  type Reading,
} from '@/shared/lib';
import { providerIcons } from '@/entities/meter';
import { ProviderBadge } from '@/shared/ui';

type StatusFilter = 'all' | 'confirmed' | 'pending';

function formatDelta(current: string, previous: string): string | null {
  if (!previous) return null;
  const cur = Number(current);
  const prev = Number(previous);
  if (!Number.isFinite(cur) || !Number.isFinite(prev) || cur < prev) return null;
  const diff = Number((cur - prev).toFixed(3));
  return `+${diff}`;
}

function statusTone(status: Reading['status']): 'success' | 'warning' | 'danger' | 'neutral' {
  if (status === 'confirmed') return 'success';
  if (status === 'rejected' || status === 'blocked') return 'danger';
  if (status === 'sending' || status === 'unknown') return 'warning';
  return 'neutral';
}

export function HistoryView({
  readings,
  filter,
  onFilterChange,
  onCopy,
  onGoReadings,
}: {
  readings: Reading[];
  filter: string;
  onFilterChange: (f: string) => void;
  onCopy: (r: Reading) => Promise<void>;
  onGoReadings: () => void;
}) {
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all');
  const [copiedId, setCopiedId] = useState<string>('');

  const totalCount = readings.length;
  const confirmedCount = readings.filter((r) => r.status === 'confirmed').length;
  const confirmedPct = totalCount ? Math.round((confirmedCount / totalCount) * 100) : 0;
  const uniquePeriods = Array.from(new Set(readings.map((r) => r.period))).sort((a, b) =>
    b.localeCompare(a),
  );
  const uniqueProviders = new Set(readings.map((r) => r.provider)).size;

  const providerCounts = PROVIDERS.reduce<Record<ProviderId, number>>(
    (acc, p) => {
      acc[p] = readings.filter((r) => r.provider === p).length;
      return acc;
    },
    { water: 0, heat: 0, gas: 0, electricity: 0 },
  );

  const filtered = readings
    .filter((r) => filter === 'all' || r.provider === filter)
    .filter((r) => {
      if (statusFilter === 'confirmed') return r.status === 'confirmed';
      if (statusFilter === 'pending') return r.status !== 'confirmed';
      return true;
    })
    .sort((a, b) => b.period.localeCompare(a.period) || b.created.localeCompare(a.created));

  const groupedByPeriod: Array<{ period: string; items: Reading[] }> = [];
  for (const item of filtered) {
    const last = groupedByPeriod[groupedByPeriod.length - 1];
    if (last && last.period === item.period) {
      last.items.push(item);
    } else {
      groupedByPeriod.push({ period: item.period, items: [item] });
    }
  }

  async function handleCopyClick(r: Reading) {
    await onCopy(r);
    setCopiedId(r.id);
    window.setTimeout(() => {
      setCopiedId((cur) => (cur === r.id ? '' : cur));
    }, 1600);
  }

  return (
    <section className="history_section">
      {totalCount > 0 && (
        <div className="history_overview">
          <div className="history_kpi_card">
            <div className="kpi_top">
              <span className="stat_icon">
                <History size={18} aria-hidden="true" />
              </span>
              <small>Всего записей</small>
            </div>
            <strong>
              {totalCount} <span>передач</span>
            </strong>
          </div>

          <div className="history_kpi_card">
            <div className="kpi_top">
              <span className="stat_icon green">
                <CheckCircle2 size={18} aria-hidden="true" />
              </span>
              <small>Подтверждено</small>
            </div>
            <strong className="green_text">
              {confirmedCount}
              <span>
                {' '}
                из {totalCount} ({confirmedPct}%)
              </span>
            </strong>
          </div>

          <div className="history_kpi_card">
            <div className="kpi_top">
              <span className="stat_icon">
                <CalendarDays size={18} aria-hidden="true" />
              </span>
              <small>Периодов в архиве</small>
            </div>
            <strong>
              {uniquePeriods.length} <span>{uniquePeriods.length === 1 ? 'месяц' : 'месяцев'}</span>
            </strong>
            {uniquePeriods[0] && (
              <span className="history_kpi_sub">{monthLabel(uniquePeriods[0])}</span>
            )}
          </div>

          <div className="history_kpi_card">
            <div className="kpi_top">
              <span className="stat_icon green">
                <Activity size={18} aria-hidden="true" />
              </span>
              <small>Служб подключено</small>
            </div>
            <strong>
              {uniqueProviders} <span>из {PROVIDERS.length}</span>
            </strong>
          </div>
        </div>
      )}

      <div className="history_toolbar">
        <div className="history_toolbar_head">
          <h2>
            Журнал показаний <span className="history_count_badge">{filtered.length}</span>
          </h2>
          {totalCount > 0 && (
            <div className="history_status_tabs" role="group" aria-label="Фильтр по статусу">
              {(
                [
                  ['all', 'Все статусы'],
                  ['confirmed', 'Подтверждены'],
                  ['pending', 'В работе'],
                ] as const
              ).map(([key, label]) => (
                <button
                  key={key}
                  type="button"
                  className={'history_status_tab' + (statusFilter === key ? ' active' : '')}
                  aria-pressed={statusFilter === key}
                  onClick={() => setStatusFilter(key)}
                >
                  {label}
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="history_provider_pills" role="group" aria-label="Фильтр поставщиков">
          <button
            type="button"
            className={'history_filter_pill' + (filter === 'all' ? ' active' : '')}
            aria-pressed={filter === 'all'}
            onClick={() => onFilterChange('all')}
          >
            Все поставщики
            <span className="pill_count">{totalCount}</span>
          </button>
          {PROVIDERS.map((p) => {
            const Icon = providerIcons[p];
            const active = filter === p;
            return (
              <button
                key={p}
                type="button"
                className={`history_filter_pill ${p}${active ? ' active' : ''}`}
                aria-pressed={active}
                onClick={() => onFilterChange(p)}
              >
                <Icon size={14} aria-hidden="true" />
                {providers[p].name}
                <span className="pill_count">{providerCounts[p]}</span>
              </button>
            );
          })}
        </div>
      </div>

      {!totalCount ? (
        <div className="empty_history">
          <span>
            <History size={30} aria-hidden="true" />
          </span>
          <h2>История начинается с первого показания</h2>
          <p>
            Добавьте счёт и сохраните цифры.
            <br />
            Здесь останутся значения, расход за месяц и результат каждой отправки.
          </p>
          <button type="button" className="primary_button" onClick={onGoReadings}>
            Перейти к показаниям <ArrowRight size={16} aria-hidden="true" />
          </button>
        </div>
      ) : !filtered.length ? (
        <div className="empty_history compact">
          <span>
            <History size={26} aria-hidden="true" />
          </span>
          <h2>По выбранному фильтру записей нет</h2>
          <p>Попробуйте сбросить фильтр поставщика или статуса, чтобы увидеть весь журнал.</p>
          <button
            type="button"
            className="secondary_button"
            onClick={() => {
              onFilterChange('all');
              setStatusFilter('all');
            }}
          >
            <RotateCcw size={15} aria-hidden="true" /> Сбросить фильтры
          </button>
        </div>
      ) : (
        <div className="history_timeline">
          {groupedByPeriod.map(({ period, items }) => {
            const monthConfirmed = items.filter((r) => r.status === 'confirmed').length;
            const allConfirmed = monthConfirmed === items.length;
            return (
              <div className="history_month_group" key={period}>
                <div className="history_month_header">
                  <span className="history_month_dot" aria-hidden="true" />
                  <h3>{monthLabel(period)}</h3>
                  <span className={'history_month_badge' + (allConfirmed ? ' complete' : '')}>
                    {allConfirmed && <CheckCircle2 size={12} aria-hidden="true" />}
                    {monthConfirmed} из {items.length} подтверждено
                  </span>
                  <span className="history_month_rule" aria-hidden="true" />
                </div>

                <div className="history_list">
                  {items.map((r) => {
                    const tone = statusTone(r.status);
                    const isCopied = copiedId === r.id;
                    const formattedDate = new Intl.DateTimeFormat('ru', {
                      timeZone: 'Asia/Bishkek',
                      dateStyle: 'short',
                      timeStyle: 'short',
                    }).format(new Date(r.created));

                    return (
                      <article className={`history_row ${r.provider}`} key={r.id}>
                        <header className="history_row_top">
                          <ProviderBadge kind={r.provider} size={38} />
                          <div className="history_row_identity">
                            <h4>{providers[r.provider].name}</h4>
                            <small>
                              {providers[r.provider].company} · ••••{r.account.slice(-4)}
                            </small>
                          </div>
                          <span className={`history_status_badge ${tone}`}>
                            {tone === 'success' ? (
                              <CheckCircle2 size={12} aria-hidden="true" />
                            ) : tone === 'danger' || tone === 'warning' ? (
                              <AlertTriangle size={12} aria-hidden="true" />
                            ) : (
                              <FileEdit size={12} aria-hidden="true" />
                            )}
                            {STATUS_LABELS[r.status]}
                          </span>
                        </header>

                        <div className="history_values">
                          {r.values.map((v) => {
                            const delta = formatDelta(v.value, v.previous);
                            return (
                              <div className="history_meter_item" key={v.meterId}>
                                <div className="history_meter_meta">
                                  <span className="history_meter_label">{v.label}</span>
                                  {v.previous && (
                                    <span className="history_meter_prev">было {v.previous}</span>
                                  )}
                                </div>
                                <div className="history_meter_reading">
                                  <strong>
                                    {v.value} <small>{v.unit}</small>
                                  </strong>
                                  {delta && (
                                    <span className="history_delta_chip">
                                      <TrendingUp size={11} aria-hidden="true" />
                                      {delta} {v.unit}
                                    </span>
                                  )}
                                </div>
                              </div>
                            );
                          })}
                        </div>

                        {r.detail && (
                          <div className={`history_detail_box ${tone}`}>
                            <Info size={14} aria-hidden="true" />
                            <p className="history_detail">{r.detail}</p>
                          </div>
                        )}

                        <footer className="history_actions">
                          <span className="history_timestamp">
                            <Clock size={12} aria-hidden="true" />
                            {formattedDate} · Бишкек
                          </span>
                          <div className="history_action_btns">
                            <button
                              type="button"
                              className={'history_action_btn' + (isCopied ? ' copied' : '')}
                              onClick={() => handleCopyClick(r)}
                            >
                              {isCopied ? (
                                <>
                                  <Check size={13} aria-hidden="true" /> Скопировано
                                </>
                              ) : (
                                <>
                                  <Copy size={13} aria-hidden="true" /> Копировать
                                </>
                              )}
                            </button>
                            <a
                              className="history_action_link"
                              href={providers[r.provider].url}
                              target="_blank"
                              rel="noreferrer"
                            >
                              Сайт <ArrowUpRight size={13} aria-hidden="true" />
                            </a>
                          </div>
                        </footer>
                      </article>
                    );
                  })}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}
