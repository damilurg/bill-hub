'use client';

import { ArrowUpRight, Building2, Info, Plus, Settings2, ShieldCheck, Wifi } from 'lucide-react';
import {
  INTERNET_PROVIDERS,
  PROVIDERS,
  providers,
  type Account,
  type ProviderId,
} from '@/shared/lib';
import { providerIcons } from '@/entities/meter';
import type { InternetSettings } from '@/features/provider-settings';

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
      <div className="connections_intro">
        <Info size={20} />
        <p>
          Номер счёта и подключение к поставщику — разные шаги. Ниже показано, что уже умеет каждый
          сервис. Проверено 22 октября 2026.
        </p>
      </div>
      {PROVIDERS.map((p) => {
        const Icon = providerIcons[p];
        const a = accounts.find((acc) => acc.provider === p);
        return (
          <article className="connection_card" key={p}>
            <span className={'provider_icon ' + p}>
              <Icon size={24} />
            </span>
            <div>
              <div className="connection_title">
                <h2>{providers[p].company}</h2>
                <span className={'status_pill ' + (p === 'gas' ? 'available' : '')}>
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
                  Сайт поставщика <ArrowUpRight size={14} />
                </a>
                {p === 'heat' && (
                  <a
                    href="https://www.teploseti.kg/content/articles_view/1297"
                    target="_blank"
                    rel="noreferrer"
                  >
                    Правила передачи <ArrowUpRight size={14} />
                  </a>
                )}
                {p === 'gas' && (
                  <a
                    href="https://www.gazprom.kg/consumers/news/530"
                    target="_blank"
                    rel="noreferrer"
                  >
                    Сроки и инструкция <ArrowUpRight size={14} />
                  </a>
                )}
              </div>
            </div>
            <button className="secondary_button" onClick={() => onEditAccount(p)}>
              {a ? <Settings2 size={16} /> : <Plus size={16} />} {a ? 'Настроить' : 'Добавить счёт'}
            </button>
          </article>
        );
      })}
      <article className="connection_card mydom_special">
        <span className="provider_icon" style={{ background: '#ecfdf5', color: '#10b981' }}>
          <Building2 size={24} />
        </span>
        <div>
          <div className="connection_title">
            <h2>Мой дом (mydom.kg)</h2>
            <span className="status_pill available">Единая квитанция</span>
          </div>
          <p>
            Цифровая платформа ЖКХ Бишкека. Объединяет счета ТСЖ, вывоз мусора «Тазалык», лифт,
            воду, тепло и свет в одну квитанцию с QR-кодом для оплаты через MBANK, MegaPay и Элдик.
          </p>
          <small>
            Лицевой счёт «Мой дом» позволяет вести единый учёт всех начислений по вашей квартире.
          </small>
          <div className="connection_links">
            <a href="https://mydom.kg" target="_blank" rel="noreferrer">
              Официальный сайт mydom.kg <ArrowUpRight size={14} />
            </a>
          </div>
        </div>
        <button type="button" className="secondary_button" onClick={onOpenMydom}>
          <Settings2 size={16} /> Настроить синхронизацию
        </button>
      </article>
      <article className="connection_card isp_special">
        <span className="provider_icon" style={{ background: '#ecfeff', color: '#0891b2' }}>
          <Wifi size={24} />
        </span>
        <div>
          <div className="connection_title">
            <h2>Интернет и ТВ (Homeline и др.)</h2>
            <span className="status_pill available">Партнёр Мой дом</span>
          </div>
          <p>
            Homeline — официальный интернет-партнёр платформы «Мой дом». Также поддерживаются Aknet,
            Megaline, Saima Telecom, FastNet и Кыргызтелеком. Счета можно вести отдельно или
            объединять в единую квитанцию квартиры.
          </p>
          <small>
            {internetSettings.account
              ? `Подключен: ${internetSettings.providerName} · Л/С: ${internetSettings.account} · ${internetSettings.tariff} с/мес`
              : 'Провайдер ещё не привязан к вашей квартире'}
          </small>
          <div className="connection_links">
            <a href={currentIsp?.url || 'https://homeline.kg'} target="_blank" rel="noreferrer">
              Сайт провайдера <ArrowUpRight size={14} />
            </a>
            <a
              href={currentIsp?.cabinetUrl || 'https://bill.homeline.kg'}
              target="_blank"
              rel="noreferrer"
            >
              Личный кабинет <ArrowUpRight size={14} />
            </a>
          </div>
        </div>
        <button type="button" className="secondary_button" onClick={onOpenInternet}>
          <Settings2 size={16} /> Настроить интернет
        </button>
      </article>
      <div className="inline_note">
        <ShieldCheck size={20} />
        <span>
          Автоотправка воды и теплосети включится после проверки доступа на вашем счёте. CAPTCHA и
          требования входа не обходятся. Показания самостоятельно не придумываются.
        </span>
      </div>
    </section>
  );
}
