'use client';

import { ArrowRight, ArrowUpRight, Copy, History } from 'lucide-react';
import { monthLabel, PROVIDERS, providers, STATUS_LABELS, type Reading } from '@/shared/lib';
import { providerIcons } from '@/entities/meter';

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
  const filtered = readings
    .filter((r) => filter === 'all' || r.provider === filter)
    .sort((a, b) => b.period.localeCompare(a.period) || b.created.localeCompare(a.created));

  return (
    <section className="history_section">
      <div className="section_heading">
        <h2>
          Журнал показаний <span>{filtered.length}</span>
        </h2>
        <select
          aria-label="Фильтр поставщиков"
          value={filter}
          onChange={(e) => onFilterChange(e.target.value)}
        >
          <option value="all">Все поставщики</option>
          {PROVIDERS.map((p) => (
            <option value={p} key={p}>
              {providers[p].name}
            </option>
          ))}
        </select>
      </div>
      {!filtered.length ? (
        <div className="empty_history">
          <span>
            <History size={30} />
          </span>
          <h2>История начинается с первого показания</h2>
          <p>
            Добавьте счёт и сохраните цифры.
            <br />
            Здесь останутся значения и результат каждой отправки.
          </p>
          <button className="primary_button" onClick={onGoReadings}>
            Перейти к показаниям <ArrowRight size={16} />
          </button>
        </div>
      ) : (
        <div className="history_list">
          {filtered.map((r) => {
            const Icon = providerIcons[r.provider];
            return (
              <article className="history_row" key={r.id}>
                <div className="history_row_top">
                  <span className={'provider_icon ' + r.provider}>
                    <Icon size={20} />
                  </span>
                  <div>
                    <h3>{providers[r.provider].name}</h3>
                    <small>
                      {monthLabel(r.period)} · ••••{r.account.slice(-4)}
                    </small>
                  </div>
                  <span className={'status_pill ' + (r.status === 'confirmed' ? 'success' : '')}>
                    {STATUS_LABELS[r.status]}
                  </span>
                </div>
                <div className="history_values">
                  {r.values.map((v) => (
                    <div key={v.meterId}>
                      <span>{v.label}</span>
                      <strong>
                        {v.value} <small>{v.unit}</small>
                      </strong>
                    </div>
                  ))}
                </div>
                <p className="history_detail">{r.detail}</p>
                <div className="history_actions">
                  <small>
                    {new Intl.DateTimeFormat('ru', {
                      timeZone: 'Asia/Bishkek',
                      dateStyle: 'short',
                      timeStyle: 'short',
                    }).format(new Date(r.created))}{' '}
                    · Бишкек
                  </small>
                  <button className="text_button" onClick={() => onCopy(r)}>
                    <Copy size={14} /> Скопировать
                  </button>
                  <a href={providers[r.provider].url} target="_blank" rel="noreferrer">
                    Проверить у поставщика <ArrowUpRight size={14} />
                  </a>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
