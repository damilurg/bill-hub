'use client';

import {
  ArrowRight,
  ArrowUpRight,
  CalendarDays,
  Check,
  CheckCircle2,
  History,
  Info,
  Link2,
  LoaderCircle,
  LockKeyhole,
  Plus,
  Settings2,
  ShieldCheck,
} from 'lucide-react';
import {
  isReadingEditable,
  PROVIDERS,
  providers,
  STATUS_LABELS,
  type Account,
  type ProviderId,
  type Reading,
} from '@/shared/lib';
import { effectivePrevious, EmptyMeterDial, MeterDial, providerIcons } from '@/entities/meter';

export function ReadingsView({
  period,
  liveEnabled,
  accounts,
  readings,
  activeReadings,
  values,
  errors,
  busy,
  onChangeValue,
  onSaveCard,
  onPrepare,
  onEditAccount,
  onGoConnections,
}: {
  period: string;
  liveEnabled: boolean;
  accounts: Account[];
  readings: Reading[];
  activeReadings: Reading[];
  values: Record<string, Record<string, string>>;
  errors: Record<string, string>;
  busy: string;
  onChangeValue: (provider: ProviderId, meterId: string, val: string) => void;
  onSaveCard: (provider: ProviderId) => Promise<void>;
  onPrepare: () => Promise<void>;
  onEditAccount: (provider: ProviderId) => void;
  onGoConnections: () => void;
}) {
  const saved = activeReadings.length;
  const confirmed = activeReadings.filter((r) => r.status === 'confirmed').length;

  return (
    <>
      <section className="overview" aria-label="Сводка">
        <div>
          <span className="stat_icon">
            <Link2 size={18} />
          </span>
          <p>
            <strong>
              {accounts.length}
              <span> / 4</span>
            </strong>
            <small>лицевых счёта добавлено</small>
          </p>
        </div>
        <div>
          <span className="stat_icon">
            <History size={18} />
          </span>
          <p>
            <strong>
              {saved}
              <span> / 4</span>
            </strong>
            <small>записей за этот месяц</small>
          </p>
        </div>
        <div>
          <span className="stat_icon green">
            <CheckCircle2 size={18} />
          </span>
          <p>
            <strong>
              {confirmed}
              <span> / 4</span>
            </strong>
            <small>принято поставщиком</small>
          </p>
        </div>
        <div className="overview_hint">
          <ShieldCheck size={19} />
          <span>
            Каждая отправка
            <br />с проверкой результата
          </span>
        </div>
      </section>

      <div className="workspace_grid">
        <section className="reading_section">
          <div className="section_heading">
            <h2>
              Ваши счётчики <span>04</span>
            </h2>
            <button className="text_button" onClick={onGoConnections}>
              <Settings2 size={15} /> Настроить
            </button>
          </div>
          <div className="meter_grid">
            {PROVIDERS.map((p) => {
              const meta = providers[p];
              const Icon = providerIcons[p];
              const a = accounts.find((acc) => acc.provider === p);
              const r = activeReadings.find((item) => item.provider === p);
              const locked = !isReadingEditable(r);
              return (
                <article key={p} className={'meter_card ' + p}>
                  <div className="meter_card_header">
                    <span className={'provider_icon ' + p}>
                      <Icon size={23} strokeWidth={1.7} />
                    </span>
                    <span
                      className={
                        'status_pill ' +
                        (r?.status === 'confirmed' ? 'success' : p === 'gas' ? 'available' : '')
                      }
                    >
                      {r
                        ? STATUS_LABELS[r.status]
                        : p === 'gas'
                          ? liveEnabled
                            ? 'API готов'
                            : 'Передача выключена'
                          : meta.badge}
                    </span>
                    {a && (
                      <button
                        className="icon_button"
                        aria-label={'Настроить ' + meta.name}
                        onClick={() => onEditAccount(p)}
                      >
                        <Settings2 size={16} />
                      </button>
                    )}
                  </div>
                  <h3>{meta.name}</h3>
                  <p className="provider_name">{meta.company}</p>
                  {a ? (
                    <>
                      <div className="account_line">
                        Лицевой счёт <span>••••{a.account.slice(-4)}</span>
                      </div>
                      {a.meters.map((m) => (
                        <MeterDial
                          key={m.id}
                          provider={p}
                          value={values[p]?.[m.id] ?? ''}
                          previous={effectivePrevious(readings, period, p, a, m)}
                          unit={meta.unit}
                          disabled={locked}
                          meterId={m.id}
                          meterLabel={a.meters.length > 1 ? m.label : 'Текущее показание'}
                          account={a.account}
                          onChange={(val) => onChangeValue(p, m.id, val)}
                        />
                      ))}
                      {errors[p] && (
                        <p className="error" role="alert">
                          {errors[p]}
                        </p>
                      )}
                      {r && !isReadingEditable(r) && <p className="result_note">{r.detail}</p>}
                      <div className="meter_card_footer">
                        <span>
                          {r ? (
                            <>
                              <span
                                className={'tiny_dot ' + (r.status === 'confirmed' ? 'green' : '')}
                              />
                              {STATUS_LABELS[r.status]}
                            </>
                          ) : (
                            'Показания ещё не сохранены'
                          )}
                        </span>
                        {!locked && (
                          <button
                            className="text_button"
                            disabled={Boolean(busy)}
                            onClick={() => onSaveCard(p)}
                          >
                            {busy === p ? (
                              <LoaderCircle size={15} className="spin" />
                            ) : (
                              <Check size={15} />
                            )}{' '}
                            Сохранить
                          </button>
                        )}
                      </div>
                    </>
                  ) : (
                    <div className="empty_meter">
                      <div>
                        <span>Предыдущее</span>
                        <strong>
                          — <small>{meta.unit}</small>
                        </strong>
                      </div>
                      <EmptyMeterDial provider={p} unit={meta.unit} />
                      <div className="meter_card_footer">
                        <span>Счёт не добавлен</span>
                        <button className="text_button" onClick={() => onEditAccount(p)}>
                          <Plus size={16} /> Добавить
                        </button>
                      </div>
                    </div>
                  )}
                </article>
              );
            })}
          </div>
          <div className="batch_bar">
            <div>
              <span className="batch_icon">
                <Check size={18} />
              </span>
              <div>
                <strong>Проверьте цифры — и готово</strong>
                <p>
                  {liveEnabled
                    ? 'Газ можно отправить здесь. Для остальных подготовим данные.'
                    : 'Сохраните показания и подготовьте данные для поставщиков.'}
                </p>
              </div>
            </div>
            <button
              className="primary_button"
              disabled={Boolean(busy) || !accounts.length}
              onClick={onPrepare}
            >
              {busy === 'all' ? <LoaderCircle size={17} className="spin" /> : null} Проверить и
              отправить <ArrowRight size={17} />
            </button>
          </div>
          <p className="bottom_note">
            <LockKeyhole size={13} /> Сохранённый черновик не означает отправку. Ответ поставщика
            появится отдельно.
          </p>
        </section>

        <aside className="right_rail">
          <section className="month_card">
            <div className="rail_kicker">
              <span className="tiny_dot green" /> ЭТОТ МЕСЯЦ
            </div>
            <h2>
              Один маленький
              <br />
              пункт в делах.
            </h2>
            <p>
              Снимите показания со всех
              <br />
              счётчиков за один подход.
            </p>
            <div className="progress_row">
              <strong>{saved} из 4</strong>
              <span>записей сохранено</span>
            </div>
            <div className="progress_track">
              <div style={{ width: `${(saved / 4) * 100}%` }} />
            </div>
            <div className="rail_steps">
              {PROVIDERS.map((p) => {
                const entry = activeReadings.find((r) => r.provider === p);
                return (
                  <div key={p}>
                    <span className={entry ? 'step_check done' : 'step_check'}>
                      {entry ? <Check size={11} /> : null}
                    </span>
                    {providers[p].name}
                    <small>{entry ? STATUS_LABELS[entry.status] : '—'}</small>
                  </div>
                );
              })}
            </div>
          </section>
          <section className="deadline_card">
            <span className="calendar_icon">
              <CalendarDays size={21} />
            </span>
            <h3>Когда передавать?</h3>
            <div>
              <span>Горячая вода</span>
              <strong>20–25 числа</strong>
            </div>
            <div>
              <span>Газ · рекомендация</span>
              <strong>15–30 числа</strong>
            </div>
            <p>Сроки воды уточняйте в своём кабинете. Для света проверьте, установлен ли АСКУЭ.</p>
            <button className="text_button" onClick={onGoConnections}>
              О подключениях <ArrowUpRight size={14} />
            </button>
          </section>
          <div className="small_tip">
            <Info size={18} />
            <p>Горячая вода может понадобиться и теплосетям, и водоканалу — для учёта стоков.</p>
          </div>
        </aside>
      </div>
    </>
  );
}
