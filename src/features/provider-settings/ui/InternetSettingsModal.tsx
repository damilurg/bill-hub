'use client';

import { useState } from 'react';
import {
  Activity,
  ArrowUpRight,
  CalendarDays,
  Check,
  LoaderCircle,
  Plus,
  RefreshCw,
  ShieldCheck,
  Trash2,
  Wifi,
} from 'lucide-react';
import { INTERNET_PROVIDERS, monthLabel } from '@/shared/lib';
import { Modal } from '@/shared/ui';

export type InternetSettings = {
  providerId: string;
  providerName: string;
  account: string;
  plan: string;
  tariff: string;
  billingDay: number;
  syncWithMydom: boolean;
  autoGenerate: boolean;
  liveMode: boolean;
  password?: string;
  hasPassword?: boolean;
  credsFromEnv?: boolean;
  clearPassword?: boolean;
  lastBalance?: string;
  lastStatus?: string;
  lastSpeed?: string;
  lastSync?: string;
};

export function InternetSettingsModal({
  open,
  settings,
  period,
  onClose,
  onChange,
  onSave,
  onCreateReceipt,
  onSyncLive,
}: {
  open: boolean;
  settings: InternetSettings;
  period: string;
  onClose: () => void;
  onChange: (s: InternetSettings) => void;
  onSave: () => Promise<void>;
  onCreateReceipt: () => Promise<void>;
  onSyncLive: () => Promise<void>;
}) {
  const [busy, setBusy] = useState<'' | 'save' | 'receipt' | 'live'>('');
  const [error, setError] = useState('');
  if (!open) return null;

  const currentIsp =
    INTERNET_PROVIDERS.find((p) => p.id === settings.providerId) || INTERNET_PROVIDERS[0];
  const isHomeline = currentIsp.id === 'homeline';

  async function runAction(kind: 'save' | 'receipt' | 'live', fn: () => Promise<void>) {
    setError('');
    setBusy(kind);
    try {
      await fn();
      if (kind !== 'live') onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy('');
    }
  }

  return (
    <Modal
      title="Подключение интернета и ТВ"
      subtitle={`${currentIsp.name} · ${settings.plan || currentIsp.planName}`}
      icon={<Wifi size={18} />}
      size="md"
      onClose={onClose}
    >
      <div className="mydom_modal_content">
        <div className="isp_mode_switch" role="group" aria-label="Режим синхронизации интернета">
          <button
            type="button"
            className={'isp_mode_btn' + (!settings.liveMode ? ' active' : '')}
            aria-pressed={!settings.liveMode}
            onClick={() => onChange({ ...settings, liveMode: false })}
          >
            <CalendarDays size={14} aria-hidden="true" />
            Регулярный счёт (любой провайдер)
          </button>
          <button
            type="button"
            className={'isp_mode_btn' + (settings.liveMode ? ' active' : '')}
            aria-pressed={settings.liveMode}
            disabled={!isHomeline}
            title={
              isHomeline
                ? 'Прямое подключение к API billing.homeline.kg'
                : 'Живой баланс доступен для Homeline'
            }
            onClick={() => onChange({ ...settings, liveMode: true })}
          >
            <Activity size={14} aria-hidden="true" />
            Живой баланс Homeline
          </button>
        </div>

        {isHomeline && settings.lastBalance && (
          <div className="live_balance_card">
            <div>
              <small>Баланс billing.homeline.kg</small>
              <strong>{settings.lastBalance} сом</strong>
            </div>
            <div className="live_balance_meta">
              {settings.lastStatus && (
                <span className="status_pill success">{settings.lastStatus}</span>
              )}
              {settings.lastSpeed && <small>{settings.lastSpeed}</small>}
              {settings.lastSync && (
                <small>
                  Обновлено:{' '}
                  {new Intl.DateTimeFormat('ru', {
                    timeZone: 'Asia/Bishkek',
                    dateStyle: 'short',
                    timeStyle: 'short',
                  }).format(new Date(settings.lastSync))}
                </small>
              )}
            </div>
          </div>
        )}

        <div className="form_row_grid">
          <div>
            <label className="form_label" htmlFor="isp_provider_select">
              Интернет-провайдер
            </label>
            <select
              id="isp_provider_select"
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
                    liveMode: selected.id === 'homeline' ? settings.liveMode : false,
                  });
                }
              }}
            >
              {INTERNET_PROVIDERS.map((isp) => (
                <option key={isp.id} value={isp.id}>
                  {isp.name} {isp.isMydomPartner ? '★' : ''} · от {isp.defaultTariff} с
                </option>
              ))}
            </select>
          </div>
          <div>
            <label className="form_label" htmlFor="isp_account">
              Лицевой счёт / Логин
            </label>
            <input
              id="isp_account"
              type="text"
              value={settings.account}
              placeholder="Например, FOO-10001"
              onChange={(e) => onChange({ ...settings, account: e.target.value })}
            />
          </div>
        </div>

        <div className="form_row_grid three_col">
          <div>
            <label className="form_label" htmlFor="isp_plan">
              Тарифный план
            </label>
            <input
              id="isp_plan"
              value={settings.plan}
              placeholder="Стандарт (100 Мбит/с)"
              onChange={(e) => onChange({ ...settings, plan: e.target.value })}
            />
          </div>
          <div>
            <label className="form_label" htmlFor="isp_tariff">
              Абонплата (сом)
            </label>
            <input
              id="isp_tariff"
              inputMode="decimal"
              value={settings.tariff}
              placeholder="1800.00"
              onChange={(e) => onChange({ ...settings, tariff: e.target.value })}
            />
          </div>
          <div>
            <label className="form_label" htmlFor="isp_billing_day">
              День списания
            </label>
            <input
              id="isp_billing_day"
              type="number"
              min={1}
              max={28}
              value={settings.billingDay || 1}
              onChange={(e) =>
                onChange({
                  ...settings,
                  billingDay: Math.min(28, Math.max(1, Number(e.target.value) || 1)),
                })
              }
            />
          </div>
        </div>

        {isHomeline && settings.liveMode && (
          <div className="homeline_live_box">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <label className="form_label" htmlFor="isp_password" style={{ margin: 0 }}>
                Пароль от кабинета billing.homeline.kg
              </label>
              <a
                href={currentIsp.cabinetUrl}
                target="_blank"
                rel="noreferrer"
                className="text_button"
              >
                Открыть billing.homeline.kg <ArrowUpRight size={13} />
              </a>
            </div>
            {settings.hasPassword && !settings.clearPassword && (
              <div className="secret_saved_badge">
                <ShieldCheck size={14} aria-hidden="true" />
                <span>
                  {settings.credsFromEnv
                    ? 'Креды заданы в серверном .env (HOMELINE_IDENTIFIER / HOMELINE_PASSWORD)'
                    : 'Пароль сохранён в PostgreSQL (не возвращается в браузер)'}
                </span>
                {!settings.credsFromEnv && (
                  <button
                    type="button"
                    className="text_button danger"
                    onClick={() => onChange({ ...settings, password: '', clearPassword: true })}
                  >
                    <Trash2 size={12} /> Очистить
                  </button>
                )}
              </div>
            )}
            <input
              id="isp_password"
              type="password"
              style={{ marginTop: '6px' }}
              value={settings.password || ''}
              placeholder={
                settings.hasPassword && !settings.clearPassword
                  ? 'Оставьте пустым, чтобы использовать сохранённый пароль'
                  : 'Пароль абонента Homeline (или задайте в .env)'
              }
              onChange={(e) =>
                onChange({ ...settings, password: e.target.value, clearPassword: false })
              }
            />
            <p className="field_hint">
              Адаптер подключается напрямую к <code>billing.homeline.kg/api/auth/login</code> и{' '}
              <code>/api/info</code>, забирая актуальный баланс, статус и тариф.
            </p>
          </div>
        )}

        <label className="confirm_checkbox_label">
          <input
            type="checkbox"
            checked={settings.autoGenerate}
            onChange={(e) => onChange({ ...settings, autoGenerate: e.target.checked })}
          />
          <span>
            Автоматически формировать ежемесячный счёт при синхронизации квитанций (день списания:{' '}
            {settings.billingDay || 1})
          </span>
        </label>

        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}

        <div className="modal_actions">
          <button type="button" className="secondary_button" onClick={onClose}>
            Закрыть
          </button>
          <button
            type="button"
            className="secondary_button"
            disabled={Boolean(busy)}
            onClick={() => runAction('save', onSave)}
          >
            {busy === 'save' ? <LoaderCircle size={15} className="spin" /> : <Check size={15} />}
            Сохранить договор
          </button>
          {isHomeline && settings.liveMode ? (
            <button
              type="button"
              className="primary_button"
              disabled={Boolean(busy)}
              onClick={() => runAction('live', onSyncLive)}
            >
              {busy === 'live' ? (
                <LoaderCircle size={15} className="spin" />
              ) : (
                <RefreshCw size={15} />
              )}
              Проверить баланс и синхронизировать
            </button>
          ) : (
            <button
              type="button"
              className="primary_button"
              disabled={Boolean(busy)}
              onClick={() => runAction('receipt', onCreateReceipt)}
            >
              {busy === 'receipt' ? (
                <LoaderCircle size={15} className="spin" />
              ) : (
                <Plus size={15} />
              )}
              Создать счёт за {monthLabel(period)}
            </button>
          )}
        </div>
      </div>
    </Modal>
  );
}
