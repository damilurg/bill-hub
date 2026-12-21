'use client';

import { useState } from 'react';
import { Plus, Wifi } from 'lucide-react';
import { INTERNET_PROVIDERS, monthLabel } from '@/shared/lib';
import { Modal } from '@/shared/ui';

export type InternetSettings = {
  providerId: string;
  providerName: string;
  account: string;
  plan: string;
  tariff: string;
  syncWithMydom: boolean;
};

export function InternetSettingsModal({
  open,
  settings,
  period,
  onClose,
  onChange,
  onCreateReceipt,
}: {
  open: boolean;
  settings: InternetSettings;
  period: string;
  onClose: () => void;
  onChange: (s: InternetSettings) => void;
  onCreateReceipt: () => Promise<void>;
}) {
  const [createdNotice, setCreatedNotice] = useState(false);
  if (!open) return null;

  const currentIsp =
    INTERNET_PROVIDERS.find((p) => p.id === settings.providerId) || INTERNET_PROVIDERS[0];

  return (
    <Modal title="Подключение интернета и ТВ" onClose={onClose}>
      <div className="mydom_modal_content">
        <div
          className="mydom_brand_header"
          style={{ background: '#ecfeff', borderColor: '#a5f3fc' }}
        >
          <div className="mydom_badge_icon" style={{ background: '#0891b2' }}>
            <Wifi size={24} />
          </div>
          <div>
            <h3 style={{ color: '#0e7490' }}>
              {currentIsp.name} {currentIsp.isMydomPartner && '· Официальный партнёр «Мой дом»'}
            </h3>
            <p style={{ color: '#155e75' }}>
              Платформа «Мой дом» интегрирована с Homeline и поддерживает учёт всех провайдеров
              Бишкека. Счета за интернет сохраняются в общий архив и сверяются с расходами квартиры.
            </p>
          </div>
        </div>

        <div className="form_group">
          <label htmlFor="isp_provider_select">Интернет-провайдер в вашем доме</label>
          <select
            id="isp_provider_select"
            className="input"
            value={settings.providerId}
            onChange={(e) => {
              const selected = INTERNET_PROVIDERS.find((p) => p.id === e.target.value);
              if (selected) {
                onChange({
                  ...settings,
                  providerId: selected.id,
                  providerName: selected.name,
                  plan: selected.planName,
                  tariff: selected.defaultTariff,
                });
              }
            }}
          >
            {INTERNET_PROVIDERS.map((isp) => (
              <option key={isp.id} value={isp.id}>
                {isp.name} {isp.isMydomPartner ? '★ (Партнёр Мой дом)' : ''} · от{' '}
                {isp.defaultTariff} с
              </option>
            ))}
          </select>
        </div>

        <div className="form_group">
          <label htmlFor="isp_account">Лицевой счёт / Логин абонента</label>
          <input
            id="isp_account"
            type="text"
            className="input"
            value={settings.account}
            placeholder="Например, FOO-10001"
            onChange={(e) => onChange({ ...settings, account: e.target.value })}
          />
          <small className="help_text">
            Указан в договоре на интернет или в чеке оплаты (MegaPay, MBANK, О!Деньги).
          </small>
        </div>

        <div className="form_row_grid">
          <div>
            <label className="form_label" htmlFor="isp_plan">
              Тарифный план
            </label>
            <input
              id="isp_plan"
              className="input"
              value={settings.plan}
              placeholder="Например, Стандарт 100 Мбит/с"
              onChange={(e) => onChange({ ...settings, plan: e.target.value })}
            />
          </div>
          <div>
            <label className="form_label" htmlFor="isp_tariff">
              Абонплата (сом/мес)
            </label>
            <input
              id="isp_tariff"
              className="input"
              value={settings.tariff}
              placeholder="850.00"
              onChange={(e) => onChange({ ...settings, tariff: e.target.value })}
            />
          </div>
        </div>

        <div className="form_group">
          <label
            className="checkbox_label"
            style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer' }}
          >
            <input
              type="checkbox"
              checked={settings.syncWithMydom}
              onChange={(e) => onChange({ ...settings, syncWithMydom: e.target.checked })}
            />
            <span>Учитывать расходы на интернет в квитанциях «Мой дом»</span>
          </label>
        </div>

        <div className="modal_actions" style={{ marginTop: '20px' }}>
          <button type="button" className="secondary_button" onClick={onClose}>
            Закрыть
          </button>
          <button
            type="button"
            className="primary_button"
            style={{ background: '#0891b2', borderColor: '#0891b2' }}
            disabled={createdNotice}
            onClick={async () => {
              setCreatedNotice(true);
              await onCreateReceipt();
              onClose();
            }}
          >
            <Plus size={15} /> Создать квитанцию за {monthLabel(period)}
          </button>
        </div>
      </div>
    </Modal>
  );
}
