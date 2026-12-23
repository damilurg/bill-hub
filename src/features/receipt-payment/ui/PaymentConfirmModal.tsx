'use client';

import { useState, type FormEvent } from 'react';
import {
  Check,
  CheckCircle2,
  CreditCard,
  Download,
  FileText,
  LoaderCircle,
  Printer,
  RotateCcw,
  ShieldAlert,
} from 'lucide-react';
import { validateReceipt, type Receipt } from '@/shared/lib';
import { Modal } from '@/shared/ui';
import { downloadReceiptDoc, printReceiptDoc } from '@/entities/receipt';

const BANK_PRESETS = [
  'MBANK (ОАО КБ Кыргызстан)',
  'MegaPay',
  'Элдик Банк',
  'О!Деньги',
  'Optima Bank',
  'DemirBank',
  'Касса / Наличные',
];

export function PaymentConfirmModal({
  receipt,
  onSave,
  onClose,
}: {
  receipt: Receipt;
  onSave: (updated: Receipt) => Promise<void>;
  onClose: () => void;
}) {
  const isCurrentlyPaid = receipt.status === 'paid';
  const remainingDue = Math.max(
    0,
    Number(receipt.amount) - (Number(receipt.paidAmount) || 0),
  ).toFixed(2);

  const [paidAmount, setPaidAmount] = useState(
    isCurrentlyPaid ? receipt.paidAmount : remainingDue !== '0.00' ? remainingDue : receipt.amount,
  );
  const [paidDate, setPaidDate] = useState(
    receipt.paidDate || new Date().toISOString().slice(0, 10),
  );
  const [paymentMethod, setPaymentMethod] = useState(receipt.paymentMethod || 'MBANK');
  const defaultTxn =
    receipt.transactionId ||
    `TXN-${receipt.account || '0000'}-${(receipt.period || '2026-11').replace(/-/g, '')}-${Math.floor(1000 + Math.random() * 9000)}`;
  const [transactionId, setTransactionId] = useState(receipt.transactionId || defaultTxn);
  const [confirmed, setConfirmed] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  const docOptions = { paymentMethod, transactionId };

  async function handleMarkPaid(e: FormEvent) {
    e.preventDefault();
    setError('');
    const numPaid = Number(paidAmount);
    if (!Number.isFinite(numPaid) || numPaid <= 0) {
      setError('Укажите корректную сумму фактической оплаты.');
      return;
    }
    if (!confirmed) {
      setError('Подтвердите чекбоксом, что платёж действительно проведён в банке.');
      return;
    }
    setSaving(true);
    try {
      const isFull = numPaid >= Number(receipt.amount);
      const chosenMethod = paymentMethod.trim() || 'MBANK (ОАО КБ Кыргызстан) / ELQR';
      const chosenTxn = transactionId.trim() || defaultTxn;
      const noteAppend = `Оплачено ${numPaid.toFixed(2)} сом через ${chosenMethod} (${paidDate}). Чек: ${chosenTxn}.`;
      const combinedNotes = receipt.notes
        ? receipt.notes.includes(noteAppend)
          ? receipt.notes
          : `${receipt.notes}\n${noteAppend}`
        : noteAppend;

      const updated = validateReceipt({
        ...receipt,
        status: isFull ? 'paid' : 'partial',
        paidAmount: numPaid.toFixed(2),
        paidDate: paidDate || new Date().toISOString().slice(0, 10),
        paymentMethod: chosenMethod,
        transactionId: chosenTxn,
        notes: combinedNotes,
      });

      await onSave(updated);
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }

  async function handleRevokePayment() {
    if (
      !confirm(
        `Вернуть квитанцию «${receipt.title}» в статус «Ожидает оплаты»?\nСумма задолженности снова составит ${receipt.amount} сом.`,
      )
    ) {
      return;
    }
    setSaving(true);
    setError('');
    try {
      const updated = validateReceipt({
        ...receipt,
        status: 'unpaid',
        paidAmount: '0.00',
        paidDate: '',
        paymentMethod: '',
        transactionId: '',
      });
      await onSave(updated);
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      title={isCurrentlyPaid ? 'Статус оплаты квитанции' : 'Подтверждение фактической оплаты'}
      subtitle={`${receipt.title} · ${receipt.amount} сом`}
      icon={<CreditCard size={18} />}
      size="md"
      onClose={onClose}
    >
      <div className="payment_modal_content">
        <div className="payment_receipt_summary">
          <div className="summary_row">
            <span className="summary_label">Квитанция:</span>
            <strong>{receipt.title}</strong>
          </div>
          {receipt.account && (
            <div className="summary_row">
              <span className="summary_label">Лицевой счёт:</span>
              <span>{receipt.account}</span>
            </div>
          )}
          <div className="summary_row">
            <span className="summary_label">Начислено по квитанции:</span>
            <strong className="summary_amount">{receipt.amount} сом</strong>
          </div>
          {receipt.dueDate && (
            <div className="summary_row">
              <span className="summary_label">Срок оплаты:</span>
              <span>до {receipt.dueDate}</span>
            </div>
          )}
        </div>

        {isCurrentlyPaid ? (
          <div className="payment_current_paid_box">
            <div className="status_banner_paid">
              <CheckCircle2 size={24} className="green_icon" />
              <div>
                <strong>Квитанция отмечена как ОПЛАЧЕННАЯ</strong>
                <p>
                  Фактически оплачено: <strong>{receipt.paidAmount} сом</strong>
                  {receipt.paidDate ? ` (дата: ${receipt.paidDate})` : ''}
                  {receipt.paymentMethod ? ` · ${receipt.paymentMethod}` : ''}.
                </p>
                {receipt.transactionId && (
                  <p style={{ marginTop: '4px', fontSize: '11.5px', color: '#166534' }}>
                    Номер чека / транзакции: <strong>{receipt.transactionId}</strong>
                  </p>
                )}
              </div>
            </div>

            <div className="receipt_doc_hub" style={{ marginTop: '12px', marginBottom: '16px' }}>
              <span className="receipt_doc_hub_title" style={{ marginBottom: '10px' }}>
                <Download size={15} /> Получить документы:
              </span>
              <div className="receipt_doc_grid">
                <button
                  type="button"
                  className="receipt_doc_btn stamp_doc"
                  onClick={() => downloadReceiptDoc(receipt, 'paid', docOptions)}
                  title="Скачать квитанцию с фискальной печатью ОПЛАЧЕНО"
                >
                  <CheckCircle2 size={18} />
                  <div className="receipt_doc_btn_text">
                    <strong>Скачать оплаченный чек</strong>
                    <small>С гербовым штампом «ОПЛАЧЕНО»</small>
                  </div>
                </button>
                <button
                  type="button"
                  className="receipt_doc_btn"
                  onClick={() => printReceiptDoc(receipt, 'paid', docOptions)}
                  title="Печать / Сохранить в PDF"
                >
                  <Printer size={18} />
                  <div className="receipt_doc_btn_text">
                    <strong>Печать / Экспорт в PDF</strong>
                    <small>Формат А4 для печати или банка</small>
                  </div>
                </button>
                <button
                  type="button"
                  className="receipt_doc_btn"
                  onClick={() => downloadReceiptDoc(receipt, 'bill', docOptions)}
                  title="Скачать исходный счёт на оплату"
                >
                  <FileText size={18} />
                  <div className="receipt_doc_btn_text">
                    <strong>Исходный счёт</strong>
                    <small>Входящая квитанция на оплату</small>
                  </div>
                </button>
              </div>
            </div>

            <div className="payment_revoke_section">
              <p className="revoke_hint">
                Если оплата ещё не производилась или отметка была поставлена ошибочно, верните
                квитанцию в статус «Ожидает оплаты», чтобы контролировать задолженность и избежать
                начисления пени.
              </p>
              <button
                type="button"
                className="secondary_button danger_button"
                disabled={saving}
                onClick={handleRevokePayment}
              >
                {saving ? <LoaderCircle size={16} className="spin" /> : <RotateCcw size={16} />}{' '}
                Снять отметку об оплате (вернуть в «Ожидает оплаты»)
              </button>
            </div>

            <div className="modal_actions" style={{ marginTop: '20px' }}>
              <button type="button" className="primary_button" onClick={onClose}>
                Закрыть
              </button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleMarkPaid} className="payment_form">
            <div className="payment_warning_banner">
              <ShieldAlert size={22} className="warning_icon" />
              <div>
                <strong>Финансовая ответственность</strong>
                <p>
                  Отмечайте квитанцию оплаченной <u>только после реального списания средств</u> с
                  вашего банковского счёта (MBANK, Элдик Банк, MegaPay, О!Деньги) или кассы. Ложная
                  отметка может привести к образованию задолженности и отключению услуг!
                </p>
              </div>
            </div>

            <div className="form_row_grid">
              <div>
                <label className="form_label" htmlFor="pay_confirm_amount">
                  Фактически оплаченная сумма (сом) *
                </label>
                <input
                  id="pay_confirm_amount"
                  inputMode="decimal"
                  value={paidAmount}
                  onChange={(e) => setPaidAmount(e.target.value)}
                  required
                />
              </div>
              <div>
                <label className="form_label" htmlFor="pay_confirm_date">
                  Дата фактической оплаты *
                </label>
                <input
                  id="pay_confirm_date"
                  type="date"
                  value={paidDate}
                  onChange={(e) => setPaidDate(e.target.value)}
                  required
                />
              </div>
            </div>

            <div>
              <span className="payment_presets_label">Быстрый выбор банка / способа оплаты:</span>
              <div className="payment_presets_row">
                {BANK_PRESETS.map((b) => (
                  <button
                    key={b}
                    type="button"
                    className={'preset_pill_btn ' + (paymentMethod === b ? 'active' : '')}
                    onClick={() => setPaymentMethod(b)}
                  >
                    {b}
                  </button>
                ))}
              </div>
              <label className="form_label" htmlFor="pay_confirm_method">
                Способ оплаты / Банк *
              </label>
              <input
                id="pay_confirm_method"
                placeholder="Например: MBANK QR, Элдик Банк, О!Деньги"
                value={paymentMethod}
                maxLength={100}
                onChange={(e) => setPaymentMethod(e.target.value)}
                required
              />
            </div>

            <div style={{ marginTop: '10px' }}>
              <label className="form_label" htmlFor="pay_confirm_txn">
                Номер чека / транзакции (для фискального штампа)
              </label>
              <input
                id="pay_confirm_txn"
                placeholder="TXN-0000-..."
                value={transactionId}
                maxLength={100}
                onChange={(e) => setTransactionId(e.target.value)}
              />
            </div>

            <label className="confirm_checkbox_label" style={{ marginTop: '12px' }}>
              <input
                type="checkbox"
                checked={confirmed}
                onChange={(e) => setConfirmed(e.target.checked)}
              />
              <span>
                Я подтверждаю, что указанная сумма <strong>{paidAmount || '0'} сом</strong>{' '}
                действительно списана через {paymentMethod || 'банк'}.
              </span>
            </label>

            {error && <p className="error">{error}</p>}

            <div className="modal_actions">
              <button
                type="button"
                className="secondary_button"
                onClick={onClose}
                disabled={saving}
              >
                Отмена
              </button>
              <button
                type="submit"
                className="primary_button confirm_paid_button"
                disabled={saving || !confirmed}
              >
                {saving ? <LoaderCircle size={16} className="spin" /> : <Check size={16} />}
                Подтвердить оплату и сформировать чек
              </button>
            </div>
          </form>
        )}
      </div>
    </Modal>
  );
}
