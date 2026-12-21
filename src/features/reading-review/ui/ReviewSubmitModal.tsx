'use client';

import { ArrowUpRight, Copy, Info, LoaderCircle } from 'lucide-react';
import {
  bishkekPeriod,
  isReadingEditable,
  monthLabel,
  providers,
  STATUS_LABELS,
  type Reading,
} from '@/shared/lib';
import { Modal } from '@/shared/ui';

export function ReviewSubmitModal({
  period,
  demo,
  liveEnabled,
  busy,
  checked,
  activeReadings,
  onCheckedChange,
  onSendOne,
  onSendAll,
  onCopy,
  onClose,
}: {
  period: string;
  demo: boolean;
  liveEnabled: boolean;
  busy: string;
  checked: boolean;
  activeReadings: Reading[];
  onCheckedChange: (val: boolean) => void;
  onSendOne: (r: Reading) => Promise<void>;
  onSendAll: () => Promise<void>;
  onCopy: (r: Reading) => Promise<void>;
  onClose: () => void;
}) {
  const editableDrafts = activeReadings.filter((r) => isReadingEditable(r));

  return (
    <Modal
      title="Проверка перед отправкой"
      onClose={() => {
        if (busy !== 'send') onClose();
      }}
    >
      <p className="modal_subtitle">
        {monthLabel(period)} ·{' '}
        {demo
          ? 'Режим примера. Отправка отключена.'
          : 'Сверьте лицевые счета и значения со счётчиками.'}
      </p>
      {!activeReadings.length ? (
        <div className="inline_note">
          <Info size={18} />
          <span>Сначала введите и сохраните хотя бы одно показание.</span>
        </div>
      ) : (
        activeReadings.map((r) => (
          <div className="review_item" key={r.id}>
            <div>
              <strong>{providers[r.provider].company}</strong>
              <span className={'status_pill ' + (r.status === 'confirmed' ? 'success' : '')}>
                {r.provider === 'gas' && isReadingEditable(r)
                  ? 'Готово к отправке'
                  : STATUS_LABELS[r.status]}
              </span>
            </div>
            <p>
              Лицевой счёт: <strong>{r.account}</strong>
            </p>
            {r.values.map((v) => (
              <div className="review_value" key={v.meterId}>
                <span>{v.label}</span>
                <strong>
                  {v.value} {v.unit}
                </strong>
              </div>
            ))}
            {!isReadingEditable(r) ? (
              <p className="field_hint">{r.detail}</p>
            ) : (
              <>
                <p className="field_hint">{providers[r.provider].explanation}</p>
                <div className="review_links">
                  <button
                    className="primary_button"
                    style={{ fontSize: '0.85rem', padding: '0.35rem 0.75rem' }}
                    disabled={
                      !checked ||
                      demo ||
                      !liveEnabled ||
                      Boolean(busy) ||
                      period !== bishkekPeriod()
                    }
                    onClick={() => onSendOne(r)}
                  >
                    {busy === 'send-' + r.id ? (
                      <LoaderCircle size={14} className="spin" />
                    ) : (
                      <ArrowUpRight size={14} />
                    )}{' '}
                    Отправить {providers[r.provider].name}
                  </button>
                  <button className="text_button" onClick={() => onCopy(r)}>
                    <Copy size={14} /> Копировать
                  </button>
                  <a href={providers[r.provider].url} target="_blank" rel="noreferrer">
                    Сайт <ArrowUpRight size={14} />
                  </a>
                </div>
              </>
            )}
          </div>
        ))
      )}
      {editableDrafts.length > 0 && (
        <label className="confirm_check">
          <input
            type="checkbox"
            checked={checked}
            onChange={(e) => onCheckedChange(e.target.checked)}
            disabled={demo || Boolean(busy)}
          />
          <span>Я проверил лицевые счета и показания. Отправить эти данные поставщикам.</span>
        </label>
      )}
      <div className="modal_actions">
        <button className="secondary_button" disabled={Boolean(busy)} onClick={onClose}>
          Закрыть
        </button>
        {editableDrafts.length > 0 && (
          <button
            className="primary_button"
            disabled={
              !checked || demo || !liveEnabled || Boolean(busy) || period !== bishkekPeriod()
            }
            onClick={onSendAll}
          >
            {busy === 'send-all' ? (
              <LoaderCircle size={17} className="spin" />
            ) : (
              <ArrowUpRight size={17} />
            )}{' '}
            Отправить все ({editableDrafts.length})
          </button>
        )}
      </div>
      {editableDrafts.length > 0 && !liveEnabled && (
        <p className="field_hint">Отправка поставщикам выключена владельцем сервера.</p>
      )}
      {editableDrafts.length > 0 && period !== bishkekPeriod() && (
        <p className="field_hint">Архивные показания сохраняются только для вашего учёта.</p>
      )}
    </Modal>
  );
}
