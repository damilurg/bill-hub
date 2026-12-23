'use client';

import { useTransition } from 'react';
import {
  CheckCircle2,
  Clock,
  Database,
  Download,
  Globe,
  House,
  LogIn,
  LogOut,
  Plus,
  RefreshCw,
  Settings2,
  ShieldCheck,
  Sparkles,
} from 'lucide-react';
import type { Locale, Messages } from '@/shared/config';
import {
  PROVIDERS,
  providers,
  type Account,
  type ProviderId,
  type Reading,
  type Receipt,
} from '@/shared/lib';
import { ProviderBadge } from '@/shared/ui';
import type { InternetSettings } from '@/features/provider-settings';

export function ProfileView({
  authenticated,
  demo,
  owner,
  liveEnabled,
  locale,
  messages,
  accounts,
  readings,
  receipts,
  internetSettings,
  checkingChannels,
  onSwitchLocale,
  onEditAccount,
  onOpenMydom,
  onOpenInternet,
  onCheckChannels,
  onLogout,
}: {
  authenticated: boolean;
  demo: boolean;
  owner: string | null;
  liveEnabled: boolean;
  locale: Locale;
  messages: Messages;
  accounts: Account[];
  readings: Reading[];
  receipts: Receipt[];
  internetSettings: InternetSettings;
  checkingChannels: boolean;
  onSwitchLocale: (next: Locale) => Promise<void>;
  onEditAccount: (p: ProviderId) => void;
  onOpenMydom: () => void;
  onOpenInternet: () => void;
  onCheckChannels: () => Promise<void>;
  onLogout: () => Promise<void>;
}) {
  const [switchingLocale, startTransition] = useTransition();

  const displayName = demo ? 'Демо-кабинет' : owner ? owner : messages.brand.homeTitle;
  const monogram = (demo ? 'Д' : owner ? owner.slice(0, 1) : 'Д').toUpperCase();
  const confirmedReadings = readings.filter((r) => r.status === 'confirmed').length;
  const unpaidReceipts = receipts.filter((r) => r.status !== 'paid').length;

  return (
    <section className="profile_section">
      <div className="profile_hero">
        <div className="profile_hero_main">
          <div className="profile_hero_avatar" aria-hidden="true">
            <span>{monogram}</span>
            <i className={'profile_online_dot' + (authenticated && !demo ? ' live' : '')} />
          </div>
          <div className="profile_hero_identity">
            <div className="profile_hero_badges">
              <span className={'profile_mode_pill' + (authenticated && !demo ? ' live' : '')}>
                {demo ? 'Демо-режим' : authenticated ? 'Сессия активна' : 'Гостевой просмотр'}
              </span>
              <span className="profile_mode_pill subtle">
                {liveEnabled ? 'Боевая отправка включена' : 'Только черновики'}
              </span>
            </div>
            <h2>{messages.brand.homeTitle} · Бишкек</h2>
            <p className="profile_hero_meta">
              <span>
                <House size={14} aria-hidden="true" /> Учётная запись:{' '}
                <strong>{displayName}</strong>
              </span>
              <span>
                <Clock size={14} aria-hidden="true" /> Asia/Bishkek · UTC+6
              </span>
              <span>
                <Globe size={14} aria-hidden="true" /> Валюта: KGS (сом)
              </span>
            </p>
          </div>
        </div>

        <div className="profile_hero_actions">
          <a
            className={'profile_hero_btn' + (!authenticated || demo ? ' disabled_link' : '')}
            href={authenticated && !demo ? '/api/export' : undefined}
            aria-disabled={!authenticated || demo}
          >
            <Download size={15} aria-hidden="true" /> Экспорт JSON
          </a>
          {authenticated ? (
            <button type="button" className="profile_hero_btn ghost" onClick={onLogout}>
              <LogOut size={15} aria-hidden="true" /> {messages.actions.signOut}
            </button>
          ) : (
            <a href="/login" className="profile_hero_btn solid">
              <LogIn size={15} aria-hidden="true" /> {messages.actions.signIn}
            </a>
          )}
        </div>
      </div>

      <div className="profile_stats_row">
        <div className="profile_stat_tile">
          <small>Лицевых счетов</small>
          <strong>
            {accounts.length} <span>из {PROVIDERS.length} служб</span>
          </strong>
        </div>
        <div className="profile_stat_tile">
          <small>Показаний в журнале</small>
          <strong>
            {readings.length}{' '}
            <span className="green_inline">· {confirmedReadings} подтверждено</span>
          </strong>
        </div>
        <div className="profile_stat_tile">
          <small>Квитанций в архиве</small>
          <strong>
            {receipts.length}{' '}
            <span>{unpaidReceipts > 0 ? `· ${unpaidReceipts} к оплате` : '· все оплачены'}</span>
          </strong>
        </div>
      </div>

      <div className="profile_grid">
        <article className="profile_card">
          <header className="profile_card_header">
            <div>
              <h3>Домохозяйство и лицевые счета</h3>
              <p>Быстрый доступ к настройке счётчиков и сервисов вашей квартиры</p>
            </div>
            <button
              type="button"
              className="secondary_button small_btn"
              disabled={checkingChannels}
              onClick={onCheckChannels}
            >
              <RefreshCw size={14} aria-hidden="true" className={checkingChannels ? 'spin' : ''} />
              Сверить API
            </button>
          </header>

          <div className="profile_accounts_list">
            {PROVIDERS.map((p) => {
              const acc = accounts.find((a) => a.provider === p);
              return (
                <div className="profile_account_row" key={p}>
                  <ProviderBadge kind={p} size={36} />
                  <div className="profile_account_info">
                    <strong>{providers[p].company}</strong>
                    <small>
                      {acc
                        ? `Л/с ••••${acc.account.slice(-4)} · ${acc.meters.length} счётч.`
                        : 'Лицевой счёт не добавлен'}
                    </small>
                  </div>
                  <span className={'profile_conn_dot' + (acc ? ' ok' : '')}>
                    {acc ? 'Подключён' : 'Пусто'}
                  </span>
                  <button
                    type="button"
                    className="secondary_button small_btn"
                    onClick={() => onEditAccount(p)}
                  >
                    {acc ? (
                      <>
                        <Settings2 size={13} aria-hidden="true" /> Изменить
                      </>
                    ) : (
                      <>
                        <Plus size={13} aria-hidden="true" /> Добавить
                      </>
                    )}
                  </button>
                </div>
              );
            })}

            <div className="profile_account_row">
              <ProviderBadge kind="mydom" size={36} />
              <div className="profile_account_info">
                <strong>Мой дом (mydom.kg)</strong>
                <small>Единая квитанция · ТСЖ, вывоз ТБО, лифт</small>
              </div>
              <button type="button" className="secondary_button small_btn" onClick={onOpenMydom}>
                <Settings2 size={13} aria-hidden="true" /> Настроить
              </button>
            </div>

            <div className="profile_account_row">
              <ProviderBadge kind="internet" size={36} />
              <div className="profile_account_info">
                <strong>{internetSettings.providerName}</strong>
                <small>
                  {internetSettings.plan} · {internetSettings.tariff} сом/мес
                </small>
              </div>
              <button type="button" className="secondary_button small_btn" onClick={onOpenInternet}>
                <Settings2 size={13} aria-hidden="true" /> Настроить
              </button>
            </div>
          </div>
        </article>

        <div className="profile_side_col">
          <article className="profile_card">
            <header className="profile_card_header">
              <div>
                <h3>Предпочтения интерфейса</h3>
                <p>Серверная локализация SSR и региональный формат</p>
              </div>
            </header>

            <div className="profile_pref_list">
              <div className="profile_pref_row">
                <div>
                  <strong>Язык интерфейса</strong>
                  <small>Сохраняется в cookie и применяется на уровне SSR</small>
                </div>
                <div
                  className="locale_switch"
                  role="group"
                  aria-label={messages.a11y.languageSwitcherLabel}
                >
                  {(['ru', 'en'] as const).map((code) => (
                    <button
                      key={code}
                      type="button"
                      className={'locale_btn' + (locale === code ? ' active' : '')}
                      aria-pressed={locale === code}
                      disabled={switchingLocale}
                      onClick={() => startTransition(() => onSwitchLocale(code))}
                    >
                      {code.toUpperCase()}
                    </button>
                  ))}
                </div>
              </div>

              <div className="profile_pref_row">
                <div>
                  <strong>Часовой пояс и расчётный период</strong>
                  <small>Окна передачи показаний считаются по Бишкеку</small>
                </div>
                <span className="profile_value_chip">Asia/Bishkek · UTC+6</span>
              </div>

              <div className="profile_pref_row">
                <div>
                  <strong>Стандарт данных и валюта</strong>
                  <small>Формат дат и денежных сумм в архиве</small>
                </div>
                <span className="profile_value_chip">ISO 8601 · KGS</span>
              </div>
            </div>
          </article>

          <article className="profile_card">
            <header className="profile_card_header">
              <div>
                <h3>Безопасность и хранение</h3>
                <p>Self-hosted контур без передачи ваших данных третьим лицам</p>
              </div>
            </header>

            <div className="profile_security_list">
              <div className="profile_security_item">
                <span className="profile_sec_icon">
                  <Database size={16} aria-hidden="true" />
                </span>
                <div>
                  <strong>PostgreSQL 18 (локально)</strong>
                  <p>Все счета, показания и PDF-квитанции хранятся только в вашей БД.</p>
                </div>
              </div>

              <div className="profile_security_item">
                <span className="profile_sec_icon">
                  <ShieldCheck size={16} aria-hidden="true" />
                </span>
                <div>
                  <strong>scrypt-v1 · HttpOnly Strict Cookie · CSRF</strong>
                  <p>Подписанная сессия, защита Origin и структурированные логи без PII.</p>
                </div>
              </div>

              <div className="profile_security_item">
                <span className="profile_sec_icon">
                  {liveEnabled ? (
                    <CheckCircle2 size={16} aria-hidden="true" />
                  ) : (
                    <Sparkles size={16} aria-hidden="true" />
                  )}
                </span>
                <div>
                  <strong>
                    {liveEnabled ? 'Отправка поставщикам активна' : 'Безопасный режим черновиков'}
                  </strong>
                  <p>
                    {liveEnabled
                      ? 'Подтверждённые показания передаются напрямую в официальные шлюзы.'
                      : 'Включите LIVE_SUBMISSIONS_ENABLED=true в .env для живой отправки.'}
                  </p>
                </div>
              </div>
            </div>
          </article>
        </div>
      </div>
    </section>
  );
}
