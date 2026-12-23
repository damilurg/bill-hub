'use client';

import { useState, type FormEvent } from 'react';
import { Check, Info, LoaderCircle, Plus } from 'lucide-react';
import {
  providers,
  validateAccount,
  type Account,
  type Meter,
  type ProviderId,
} from '@/shared/lib';
import { Modal } from '@/shared/ui';
import { newMeter } from '@/entities/meter';

export function AccountModal({
  provider,
  existing,
  onSave,
  onClose,
}: {
  provider: ProviderId;
  existing?: Account;
  onSave: (a: Account) => Promise<void>;
  onClose: () => void;
}) {
  const [account, setAccount] = useState(existing?.account || '');
  const [meters, setMeters] = useState<Meter[]>(existing?.meters || [newMeter(provider)]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  const update = (i: number, patch: Partial<Meter>) =>
    setMeters((ms) => ms.map((m, j) => (j === i ? { ...m, ...patch } : m)));

  async function save(e: FormEvent) {
    e.preventDefault();
    setError('');
    setSaving(true);
    try {
      await onSave(validateAccount({ provider, account, meters }));
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      title={existing ? 'Настройки счёта' : 'Добавить лицевой счёт'}
      subtitle={providers[provider].company}
      size="sm"
      onClose={onClose}
    >
      <form onSubmit={save}>
        <label className="form_label" htmlFor="account_number">
          Лицевой счёт
        </label>
        <input
          id="account_number"
          autoFocus
          inputMode="numeric"
          autoComplete="off"
          placeholder={provider === 'gas' ? '9 цифр из квитанции' : 'Номер из вашей квитанции'}
          maxLength={30}
          value={account}
          onChange={(e) => setAccount(e.target.value)}
          required
        />
        <p className="field_hint">
          Номер сохранится в вашем личном кабинете. Это ещё не подтверждение подключения к
          поставщику.
        </p>
        <div className="form_divider" />
        <h3>Счётчики</h3>
        {meters.map((m, i) => (
          <div className="meter_setup" key={m.id}>
            <div className="meter_setup_top">
              <label className="form_label" htmlFor={'label_' + m.id}>
                Название
              </label>
              {meters.length > 1 && (
                <button
                  type="button"
                  className="text_button danger"
                  onClick={() => setMeters((ms) => ms.filter((v) => v.id !== m.id))}
                >
                  Убрать
                </button>
              )}
            </div>
            <input
              id={'label_' + m.id}
              value={m.label}
              maxLength={80}
              onChange={(e) => update(i, { label: e.target.value })}
              required
            />
            {provider === 'water' && (
              <label className="form_label">
                Тип воды
                <select
                  value={m.kind}
                  onChange={(e) => update(i, { kind: e.target.value as Meter['kind'] })}
                >
                  <option value="cold">Холодная вода</option>
                  <option value="hot">Горячая вода · стоки</option>
                </select>
              </label>
            )}
            <label className="form_label" htmlFor={'previous_' + m.id}>
              Предыдущее показание <span>· необязательно</span>
            </label>
            <input
              id={'previous_' + m.id}
              inputMode="decimal"
              placeholder="Например, 125"
              value={m.previous}
              onChange={(e) => update(i, { previous: e.target.value })}
            />
          </div>
        ))}
        {provider !== 'gas' && meters.length < 12 && (
          <button
            type="button"
            className="text_button"
            onClick={() => setMeters((ms) => [...ms, newMeter(provider)])}
          >
            <Plus size={16} /> Ещё счётчик
          </button>
        )}
        {provider === 'water' && (
          <div className="inline_note">
            <Info size={17} />
            <span>
              Водоканал также запрашивает горячую воду для учёта стоков. Добавьте её отдельным
              счётчиком, если она есть в вашем кабинете.
            </span>
          </div>
        )}
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <div className="modal_actions">
          <button type="button" className="secondary_button" onClick={onClose}>
            Отмена
          </button>
          <button className="primary_button" disabled={saving}>
            {saving ? <LoaderCircle size={17} className="spin" /> : <Check size={17} />} Сохранить
            счёт
          </button>
        </div>
      </form>
    </Modal>
  );
}
