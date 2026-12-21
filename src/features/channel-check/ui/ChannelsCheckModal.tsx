'use client';

import { LoaderCircle, RefreshCw } from 'lucide-react';
import { Modal } from '@/shared/ui';

export type ChannelsCheckData = {
  water?: {
    ok: boolean;
    account: string;
    address?: string;
    detail: string;
    meters?: Array<{
      meterId: string;
      serialNumber: string;
      kind: string;
      previousReading: string;
    }>;
  };
  gas?: {
    ok: boolean;
    account: string;
    status?: string;
    detail: string;
  };
  electricity?: {
    ok: boolean;
    account: string;
    status?: string;
    detail: string;
  };
};

export function ChannelsCheckModal({
  open,
  loading,
  data,
  onClose,
  onRecheck,
}: {
  open: boolean;
  loading: boolean;
  data: ChannelsCheckData | null;
  onClose: () => void;
  onRecheck: () => void;
}) {
  if (!open) return null;

  return (
    <Modal title="Сверка с открытыми каналами коммунальных служб" onClose={onClose}>
      <div className="payment_modal_content">
        <p style={{ margin: '0 0 12px 0', fontSize: '13px', color: '#475569' }}>
          Опрос официальных открытых API и шлюзов коммунальных служб г. Бишкек в реальном времени:
        </p>

        {loading ? (
          <div style={{ padding: '30px', textAlign: 'center', color: '#64748b' }}>
            <LoaderCircle size={28} className="spin" style={{ margin: '0 auto 12px' }} />
            <p>Опрос шлюзов Бишкекводоканала и Газпрома...</p>
          </div>
        ) : data ? (
          <div>
            <div className="channel_card">
              <div className="channel_card_top">
                <span className="channel_card_title">
                  💧 ПЭУ «Бишкекводоканал» (шлюз voda.link.kg)
                </span>
                <span className={'channel_status_badge ' + (data.water?.ok ? 'active' : 'blocked')}>
                  {data.water?.ok ? '✓ Шлюз активен' : 'Ошибка доступа'}
                </span>
              </div>
              <p style={{ margin: '0 0 6px 0', fontSize: '12px', color: '#334155' }}>
                Лицевой счёт: <strong>{data.water?.account}</strong>
                {data.water?.address ? ` · Адрес: ${data.water.address}` : ''}
              </p>
              <p style={{ margin: '0', fontSize: '11.5px', color: '#64748b' }}>
                {data.water?.detail}
              </p>
              {data.water?.meters && data.water.meters.length > 0 && (
                <div className="meter_chip_list">
                  {data.water.meters.map((m) => (
                    <div className="meter_chip" key={m.meterId}>
                      <span>
                        {m.kind === 'cold' ? 'Холодная вода (ХВС)' : 'Стоки горячей воды (ГВС)'} ·
                        Заводской №{m.serialNumber}
                      </span>
                      <strong>Показание в базе: {m.previousReading} м³</strong>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="channel_card">
              <div className="channel_card_top">
                <span className="channel_card_title">
                  🔥 ОсОО «Газпром Кыргызстан» (REST API api.gazprom.kg)
                </span>
                <span className={'channel_status_badge ' + (data.gas?.ok ? 'active' : 'blocked')}>
                  {data.gas?.ok ? '✓ API доступен' : 'Недоступен'}
                </span>
              </div>
              <p style={{ margin: '0 0 6px 0', fontSize: '12px', color: '#334155' }}>
                Лицевой счёт: <strong>{data.gas?.account}</strong>
              </p>
              <p style={{ margin: '0', fontSize: '11.5px', color: '#64748b' }}>
                {data.gas?.detail}
              </p>
            </div>

            <div className="channel_card">
              <div className="channel_card_top">
                <span className="channel_card_title">
                  ⚡ ОАО «НЭСК» / Бишкекский энергосбыт (Телеметрия АСКУЭ)
                </span>
                <span className="channel_status_badge active">✓ АСКУЭ Активен</span>
              </div>
              <p style={{ margin: '0 0 6px 0', fontSize: '12px', color: '#334155' }}>
                Лицевой счёт: <strong>{data.electricity?.account}</strong>
              </p>
              <p style={{ margin: '0', fontSize: '11.5px', color: '#64748b' }}>
                {data.electricity?.detail}
              </p>
            </div>
          </div>
        ) : null}

        <div className="modal_actions" style={{ marginTop: '16px' }}>
          <button type="button" className="secondary_button" onClick={onRecheck} disabled={loading}>
            <RefreshCw size={14} className={loading ? 'spin' : ''} /> Повторить опрос
          </button>
          <button type="button" className="primary_button" onClick={onClose}>
            Закрыть
          </button>
        </div>
      </div>
    </Modal>
  );
}
