'use client';

import { useState } from 'react';
import {
  AlertTriangle,
  CalendarDays,
  CheckCircle2,
  CreditCard,
  Download,
  FileText,
  Info,
  Printer,
  Settings2,
  Trash2,
} from 'lucide-react';
import { formatSom, receiptCategories, type Receipt } from '@/shared/lib';
import { detectProviderBadgeKind, Modal, ProviderBadge } from '@/shared/ui';
import { downloadReceiptDoc, printReceiptDoc } from '../lib/actions';

export function ReceiptViewModal({
  receipt,
  onEdit,
  onDelete,
  onManagePayment,
  onClose,
}: {
  receipt: Receipt;
  onEdit: () => void;
  onDelete: () => Promise<void>;
  onManagePayment: () => void;
  onClose: () => void;
}) {
  const [deleting, setDeleting] = useState(false);
  const cat = receiptCategories[receipt.category] || receiptCategories.other;
  const isPaid = receipt.status === 'paid';
  const hasPdf = receipt.fileData && receipt.fileData.startsWith('data:application/pdf');

  return (
    <Modal
      title={receipt.title}
      subtitle={`${cat.name} · Период ${receipt.period}${receipt.account ? ` · Л/с ${receipt.account}` : ''}`}
      icon={<FileText size={18} />}
      size="lg"
      onClose={onClose}
    >
      <div className="receipt_view_modal">
        <div className="receipt_view_topbar">
          <span
            className="receipt_category_badge"
            style={{ backgroundColor: cat.color + '18', color: cat.color }}
          >
            {cat.name}
          </span>
          <span className={'receipt_status_pill ' + receipt.status}>
            {receipt.status === 'paid'
              ? '✓ Оплачено'
              : receipt.status === 'partial'
                ? 'Частично'
                : 'Ожидает оплаты'}
          </span>
        </div>

        <div className="receipt_view_kpis">
          <div className="receipt_kpi_card">
            <small>К оплате</small>
            <strong>{receipt.amount} сом</strong>
          </div>
          <div className="receipt_kpi_card">
            <small>Оплачено</small>
            <strong className={receipt.status === 'paid' ? 'green_text' : ''}>
              {receipt.paidAmount} сом
            </strong>
          </div>
          <div className="receipt_kpi_card">
            <small>Лицевой счёт</small>
            <strong>{receipt.account || '—'}</strong>
          </div>
        </div>

        <div className={'receipt_payment_card ' + receipt.status}>
          {receipt.status === 'paid' ? (
            <div className="payment_card_content">
              <div className="payment_card_icon success">
                <CheckCircle2 size={20} />
              </div>
              <div className="payment_card_text">
                <strong>Квитанция полностью оплачена</strong>
                <p>
                  Фактически оплачено <strong>{receipt.paidAmount} сом</strong>
                  {receipt.paidDate ? ` · Дата: ${receipt.paidDate}` : ''}
                  {receipt.paymentMethod ? ` · ${receipt.paymentMethod}` : ''}
                </p>
              </div>
              <button
                type="button"
                className="secondary_button small_btn"
                onClick={onManagePayment}
              >
                Снять отметку / Изменить
              </button>
            </div>
          ) : receipt.status === 'partial' ? (
            <div className="payment_card_content">
              <div className="payment_card_icon partial">
                <Info size={20} />
              </div>
              <div className="payment_card_text">
                <strong>Частичная оплата квитанции</strong>
                <p>
                  Оплачено: <strong>{receipt.paidAmount} сом</strong>. Остаток долга:{' '}
                  <strong>
                    {(Number(receipt.amount) - Number(receipt.paidAmount)).toFixed(2)} сом
                  </strong>
                  .
                </p>
              </div>
              <button type="button" className="primary_button small_btn" onClick={onManagePayment}>
                <CreditCard size={14} /> Доплатить / Изменить...
              </button>
            </div>
          ) : (
            <div className="payment_card_content">
              <div className="payment_card_icon warning">
                <AlertTriangle size={20} />
              </div>
              <div className="payment_card_text">
                <strong>Квитанция НЕ оплачена</strong>
                <p>
                  К оплате: <strong>{receipt.amount} сом</strong>
                  {receipt.dueDate ? ` · Срок оплаты: до ${receipt.dueDate}` : ''}. Не допускайте
                  просрочек во избежание начисления пени.
                </p>
              </div>
              <button type="button" className="primary_button small_btn" onClick={onManagePayment}>
                <CreditCard size={14} /> Отметить оплату...
              </button>
            </div>
          )}
        </div>

        <div className="receipt_doc_hub">
          <div className="receipt_doc_hub_header">
            <span className="receipt_doc_hub_title">
              <Download size={16} /> Центр документов и скачивания
            </span>
            <button
              type="button"
              className="secondary_button small_btn"
              onClick={() => printReceiptDoc(receipt, isPaid ? 'paid' : 'bill')}
              title="Открыть чистовую печатную форму с фискальными реквизитами"
            >
              <Printer size={14} /> Распечатать / В PDF
            </button>
          </div>

          <div className="receipt_doc_grid">
            {isPaid ? (
              <div className="receipt_doc_locked" role="status">
                <CheckCircle2 size={20} aria-hidden="true" />
                <div className="receipt_doc_btn_text">
                  <strong>ELQR-счёт заблокирован</strong>
                  <small>Счёт уже оплачен — повторная оплата по QR не требуется</small>
                </div>
              </div>
            ) : (
              <button
                type="button"
                className="receipt_doc_btn primary_doc"
                onClick={() => downloadReceiptDoc(receipt, 'bill')}
                title="Скачать входящий счёт на оплату (оригинальный PDF или SVG с QR-кодом)"
              >
                <FileText size={20} />
                <div className="receipt_doc_btn_text">
                  <strong>Скачать счёт на оплату</strong>
                  <small>{hasPdf ? 'Оригинальный PDF документ' : 'Квитанция с ELQR кодом'}</small>
                </div>
              </button>
            )}

            <button
              type="button"
              className={'receipt_doc_btn ' + (isPaid ? 'stamp_doc' : '')}
              onClick={() => downloadReceiptDoc(receipt, 'paid')}
              title="Скачать официальную квитанцию с фискальным штампом «ОПЛАЧЕНО · ТӨЛӨНДҮ»"
            >
              <CheckCircle2 size={20} />
              <div className="receipt_doc_btn_text">
                <strong>Скачать квитанцию об оплате</strong>
                <small>Фискальный чек со штампом «ОПЛАЧЕНО»</small>
              </div>
            </button>
          </div>
          {receipt.paidFileData && (
            <div className="attached_bank_receipt_bar">
              <FileText size={15} aria-hidden="true" />
              <span>Прикреплённый банковский чек: {receipt.paidFileName || 'чек_оплаты.pdf'}</span>
              <a
                href={receipt.paidFileData}
                download={receipt.paidFileName || 'payment_receipt.pdf'}
                className="secondary_button small_btn"
              >
                <Download size={13} /> Скачать чек
              </a>
            </div>
          )}
        </div>

        {receipt.dueDate && (
          <p className="receipt_due_info">
            <CalendarDays size={15} /> Срок оплаты: до {receipt.dueDate}
            {receipt.paidDate && ` · Оплачено: ${receipt.paidDate}`}
          </p>
        )}

        {receipt.fileData && (
          <div className="receipt_file_preview_box">
            <div className="receipt_file_header">
              <div className="receipt_file_info">
                <FileText size={18} />
                <span>{receipt.fileName || 'Квитанция'}</span>
              </div>
              <a
                href={receipt.fileData}
                download={receipt.fileName || 'receipt.pdf'}
                className="secondary_button small_btn"
              >
                <Download size={14} /> Скачать оригинал
              </a>
            </div>
            {receipt.fileData.startsWith('data:image/') ? (
              <img
                src={receipt.fileData}
                alt={receipt.fileName}
                className="receipt_image_preview"
              />
            ) : receipt.fileData.startsWith('data:application/pdf') ? (
              <iframe
                src={receipt.fileData}
                title={receipt.fileName}
                className="receipt_pdf_frame"
              />
            ) : null}
          </div>
        )}

        {receipt.items && receipt.items.length > 0 && (
          <div className="receipt_view_items">
            <div className="mydom_modal_sheet_header">
              <h4>Общая сумма:</h4>
              <strong>{formatSom(receipt.amount)} сом</strong>
            </div>
            <ul className="mydom_modal_breakdown_list">
              {receipt.items.map((it, idx) => (
                <li key={it.id || idx} className="mydom_modal_breakdown_row">
                  <ProviderBadge kind={detectProviderBadgeKind(it.name)} size={34} />
                  <div className="mydom_modal_breakdown_info">
                    <strong>{it.name}</strong>
                    {(it.volume || it.tariff) && (
                      <small>
                        {it.volume ? `${it.volume} ${it.unit || ''}` : ''}
                        {it.volume && it.tariff ? ' · ' : ''}
                        {it.tariff ? `тариф ${it.tariff} сом` : ''}
                      </small>
                    )}
                  </div>
                  <strong className="mydom_modal_breakdown_amt">{formatSom(it.amount)} сом</strong>
                </li>
              ))}
            </ul>
          </div>
        )}

        {receipt.notes && (
          <div className="receipt_notes_box">
            <Info size={16} />
            <p>{receipt.notes}</p>
          </div>
        )}

        <div className="modal_actions">
          <button
            type="button"
            className="secondary_button danger_text"
            disabled={deleting}
            onClick={async () => {
              if (!confirm('Удалить эту квитанцию?')) return;
              setDeleting(true);
              try {
                await onDelete();
                onClose();
              } finally {
                setDeleting(false);
              }
            }}
          >
            <Trash2 size={16} /> Удалить
          </button>
          <div style={{ marginLeft: 'auto', display: 'flex', gap: '8px' }}>
            <button
              type="button"
              className="secondary_button"
              onClick={() => {
                onClose();
                onEdit();
              }}
            >
              <Settings2 size={16} /> Редактировать
            </button>
            <button type="button" className="primary_button" onClick={onClose}>
              Закрыть
            </button>
          </div>
        </div>
      </div>
    </Modal>
  );
}
