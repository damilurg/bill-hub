'use client';

import { ArrowUpRight, CheckCircle2, Info, Plus, Settings2, ShieldCheck } from 'lucide-react';
import {
  INTERNET_PROVIDERS,
  PROVIDERS,
  providers,
  type Account,
  type ProviderId,
} from '@/shared/lib';
import { ProviderBadge } from '@/shared/ui';
import type { InternetSettings } from '@/features/provider-settings';

const MYDOM_ECOSYSTEM_SERVICES = [
  { kind: 'water' as const, name: 'БишкекВодоКанал', role: 'Холодная вода и стоки' },
  { kind: 'heat' as const, name: 'БишкекТеплосеть', role: 'Отопление и ГВС' },
  { kind: 'tazalyk' as const, name: 'МП Тазалык', role: 'Вывоз ТБО' },
  { kind: 'electricity' as const, name: 'БиПЭС · НЭСК', role: 'Электроэнергия' },
  { kind: 'internet' as const, name: 'HomeLine', role: 'Интернет-партнёр' },
];

export function ConnectionsView({
  accounts,
  internetSettings,
  onEditAccount,
  onOpenMydom,
  onOpenInternet,
}: {
  accounts: Account[];
  internetSettings: InternetSettings;
  onEditAccount: (p: ProviderId) => void;
  onOpenMydom: () => void;
  onOpenInternet: () => void;
}) {
  const currentIsp = INTERNET_PROVIDERS.find((p) => p.id === internetSettings.providerId);

  return (
    <section className="connections">
      {/* Moy Dom Unified Ecosystem Hub */}
      <div className="mydom_ecosystem_banner">
        <div className="mydom_eco_top">
          <div className="mydom_eco_brand">
            <ProviderBadge kind="mydom" size={44} />
            <div>
              <div className="mydom_eco_kicker">ЭКОСИСТЕМА ЖКХ БИШКЕКА</div>
              <h2>Единый контур «Мой дом» + прямые каналы</h2>
              <p>
                Единая квитанция, прямые шлюзы показаний, импорт PDF-счетов и проверка баланса
                интернета в одном защищённом кабинете.
              </p>
            </div>
          </div>
          <div className="mydom_eco_actions">
            <button type="button" className="mydom_hero_btn solid" onClick={onOpenMydom}>
              <Settings2 size={14} aria-hidden="true" /> Настроить «Мой дом»
            </button>
            <button type="button" className="mydom_hero_btn ghost" onClick={onOpenInternet}>
              <Settings2 size={14} aria-hidden="true" /> Интернет
            </button>
          </div>
        </div>
        <div className="mydom_eco_partners">
          {MYDOM_ECOSYSTEM_SERVICES.map((svc) => (
            <div className="mydom_eco_chip" key={svc.kind}>
              <ProviderBadge kind={svc.kind} size={28} />
              <div>
                <strong>{svc.name}</strong>
                <small>{svc.role}</small>
              </div>
              <CheckCircle2 size={14} className="mydom_eco_check" aria-hidden="true" />
            </div>
          ))}
        </div>
      </div>

      <div className="connections_intro">
        <Info size={20} aria-hidden="true" />
        <p>
          Номер счёта и подключение к поставщику — разные шаги. Ниже показаны активные адаптеры
          коммунальных служб г. Бишкек. Проверено 23 декабря 2026.
        </p>
      </div>

      {PROVIDERS.map((p) => {
        const a = accounts.find((acc) => acc.provider === p);
        return (
          <article className="connection_card" key={p}>
            <ProviderBadge kind={p} size={46} />
            <div>
              <div className="connection_title">
                <h2>{providers[p].company}</h2>
                <span className={'status_pill ' + (p === 'gas' || a ? 'available' : '')}>
                  {providers[p].badge}
                </span>
              </div>
              <p>{providers[p].explanation}</p>
              <small>
                {a
                  ? 'Лицевой счёт: ••••' +
                    a.account.slice(-4) +
                    ' · ' +
                    a.meters.length +
                    ' счётчик(а)'
                  : 'Лицевой счёт ещё не добавлен'}
              </small>
              <div className="connection_links">
                <a href={providers[p].url} target="_blank" rel="noreferrer">
                  Сайт поставщика <ArrowUpRight size={14} aria-hidden="true" />
                </a>
                {p === 'heat' && (
                  <a
                    href="https://www.teploseti.kg/content/articles_view/1297"
                    target="_blank"
                    rel="noreferrer"
                  >
                    Правила передачи <ArrowUpRight size={14} aria-hidden="true" />
                  </a>
                )}
                {p === 'gas' && (
                  <a
                    href="https://www.gazprom.kg/consumers/news/530"
                    target="_blank"
                    rel="noreferrer"
                  >
                    Сроки и инструкция <ArrowUpRight size={14} aria-hidden="true" />
                  </a>
                )}
              </div>
            </div>
            <button type="button" className="secondary_button" onClick={() => onEditAccount(p)}>
              {a ? (
                <Settings2 size={16} aria-hidden="true" />
              ) : (
                <Plus size={16} aria-hidden="true" />
              )}{' '}
              {a ? 'Настроить' : 'Добавить счёт'}
            </button>
          </article>
        );
      })}

      <article className="connection_card mydom_special">
        <ProviderBadge kind="mydom" size={46} />
        <div>
          <div className="connection_title">
            <h2>Мой дом (mydom.kg)</h2>
            <span className="status_pill available">Единая квитанция</span>
          </div>
          <p>
            Цифровая платформа ЖКХ Бишкека. Объединяет счета ТСЖ, вывоз мусора «Тазалык», лифт,
            воду, тепло и свет в одну квитанцию с QR-кодом для оплаты через О!Деньги, MBANK, MegaPay
            и Элдик.
          </p>
          <small>
            Поддерживается автоимпорт PDF-квитанции (разделяет Единую квитанцию и счёт ОАО «НЭСК» за
            один клик) и авто-матчинг банковских чеков.
          </small>
          <div className="connection_links">
            <a href="https://mydom.kg" target="_blank" rel="noreferrer">
              Официальный сайт mydom.kg <ArrowUpRight size={14} aria-hidden="true" />
            </a>
          </div>
        </div>
        <button type="button" className="secondary_button" onClick={onOpenMydom}>
          <Settings2 size={16} aria-hidden="true" /> Настроить синхронизацию
        </button>
      </article>

      <article className="connection_card isp_special">
        <ProviderBadge kind="internet" size={46} />
        <div>
          <div className="connection_title">
            <h2>Интернет и ТВ (Homeline и др.)</h2>
            <span className="status_pill available">Партнёр Мой дом</span>
          </div>
          <p>
            Homeline — официальный интернет-партнёр платформы «Мой дом». Также поддерживаются Aknet,
            Megaline, Saima Telecom, FastNet и Кыргызтелеком. Счета можно вести в режиме графика или
            с живой проверкой баланса кабинета.
          </p>
          <small>
            {internetSettings.account
              ? `Подключен: ${internetSettings.providerName} · Л/С: ${internetSettings.account} · ${internetSettings.tariff} с/мес`
              : 'Провайдер ещё не привязан к вашей квартире'}
          </small>
          <div className="connection_links">
            <a href={currentIsp?.url || 'https://homeline.kg'} target="_blank" rel="noreferrer">
              Сайт провайдера <ArrowUpRight size={14} aria-hidden="true" />
            </a>
            <a
              href={currentIsp?.cabinetUrl || 'https://billing.homeline.kg/'}
              target="_blank"
              rel="noreferrer"
            >
              Личный кабинет <ArrowUpRight size={14} aria-hidden="true" />
            </a>
          </div>
        </div>
        <button type="button" className="secondary_button" onClick={onOpenInternet}>
          <Settings2 size={16} aria-hidden="true" /> Настроить интернет
        </button>
      </article>

      <div className="inline_note">
        <ShieldCheck size={20} aria-hidden="true" />
        <span>
          Все 4 канала показаний (Бишкекводоканал, Бишкектеплосеть, Газпром Кыргызстан и НЭСК)
          работают через официальные открытые шлюзы без обхода CAPTCHA и без хранения лишних данных.
        </span>
      </div>
    </section>
  );
}
