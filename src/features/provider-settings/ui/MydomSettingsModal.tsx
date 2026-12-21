'use client';

import { useState } from 'react';
import { Building2, HelpCircle, Info, RefreshCw } from 'lucide-react';
import { Modal } from '@/shared/ui';

export type MydomSettings = {
  account: string;
  phone: string;
  token: string;
  autoSync: boolean;
};

export function MydomSettingsModal({
  open,
  settings,
  syncing,
  onClose,
  onChange,
  onSync,
}: {
  open: boolean;
  settings: MydomSettings;
  syncing: boolean;
  onClose: () => void;
  onChange: (s: MydomSettings) => void;
  onSync: () => Promise<void>;
}) {
  const [tokenHelp, setTokenHelp] = useState(false);
  if (!open) return null;

  return (
    <Modal title="Подключение «Мой дом» (mydom.kg)" onClose={onClose}>
      <div className="mydom_modal_content">
        <div className="mydom_brand_header">
          <div className="mydom_badge_icon">
            <Building2 size={24} />
          </div>
          <div>
            <h3>Автоматическое получение квитанций</h3>
            <p>
              Приложение «Мой дом» (kg.mydom.one) формирует единую квитанцию по ТСЖ, лифту,
              «Тазалыку», воде и теплу. Bill-Hub умеет автоматически скачивать и сверять начисления.
            </p>
          </div>
        </div>

        <div className="form_group">
          <label htmlFor="mydom_account">Лицевой счёт абонента / Номер договора</label>
          <input
            id="mydom_account"
            type="text"
            className="input"
            value={settings.account}
            placeholder="Например, 0000001"
            onChange={(e) => onChange({ ...settings, account: e.target.value })}
          />
          <small className="help_text">
            Указан на бумажной квитанции или в приложении «Мой дом» в карточке квартиры.
          </small>
        </div>

        <div className="form_group">
          <label htmlFor="mydom_phone">Номер телефона (привязанный к приложению)</label>
          <input
            id="mydom_phone"
            type="tel"
            className="input"
            value={settings.phone}
            placeholder="+996 700 000 000"
            onChange={(e) => onChange({ ...settings, phone: e.target.value })}
          />
        </div>

        <div className="form_group">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <label htmlFor="mydom_token">Токен авторизации сессии (опционально)</label>
            <button
              type="button"
              className="text_button"
              style={{ fontSize: '0.8rem', display: 'flex', alignItems: 'center', gap: '4px' }}
              onClick={() => setTokenHelp(!tokenHelp)}
            >
              <HelpCircle size={13} /> {tokenHelp ? 'Скрыть подсказку' : 'Как получить токен?'}
            </button>
          </div>
          <input
            id="mydom_token"
            type="password"
            className="input font_mono"
            value={settings.token}
            placeholder="Bearer token или batir_session"
            onChange={(e) => onChange({ ...settings, token: e.target.value })}
          />
          {tokenHelp ? (
            <div className="token_help_callout">
              <Info size={16} />
              <div style={{ fontSize: '0.82rem', lineHeight: '1.4' }}>
                Поскольку приложение «Мой дом» закрыто авторизацией (SMS-коды), для прямой фоновой
                выгрузки из личного кабинета требуется токен. Вы можете скопировать Bearer токен из
                заголовка <code>Authorization</code> в DevTools (сеть) на сайте{' '}
                <code>batir.mydom.kg</code> или в мобильном перехватчике. Без токена система
                использует автоматическую синхронизацию по лицевому счёту и шаблону вашего ТСЖ.
              </div>
            </div>
          ) : (
            <small className="help_text">
              Для прямого API-доступа к личному кабинету жильца batir.mydom.kg
            </small>
          )}
        </div>

        <div className="form_group">
          <label
            className="checkbox_label"
            style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer' }}
          >
            <input
              type="checkbox"
              checked={settings.autoSync}
              onChange={(e) => onChange({ ...settings, autoSync: e.target.checked })}
            />
            <span>Автоматически проверять квитанцию каждого 5-го числа месяца</span>
          </label>
        </div>

        <div className="modal_actions" style={{ marginTop: '20px' }}>
          <button type="button" className="secondary_button" onClick={onClose}>
            Отмена
          </button>
          <button
            type="button"
            className="primary_button"
            disabled={syncing}
            onClick={onSync}
            style={{ display: 'flex', alignItems: 'center', gap: '8px' }}
          >
            <RefreshCw size={15} className={syncing ? 'spin' : ''} />
            {syncing ? 'Синхронизация...' : 'Загрузить квитанцию сейчас'}
          </button>
        </div>
      </div>
    </Modal>
  );
}
