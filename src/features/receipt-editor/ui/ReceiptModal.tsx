'use client';

import { useState, type ChangeEvent, type FormEvent } from 'react';
import {
  Check,
  FileText,
  LoaderCircle,
  Plus,
  ShieldAlert,
  Sparkles,
  Trash2,
  Upload,
  Wifi,
  X,
} from 'lucide-react';
import {
  INTERNET_PROVIDERS,
  MYDOM_DEFAULT_ITEMS,
  RECEIPT_CATEGORIES,
  receiptCategories,
  validateReceipt,
  type Receipt,
  type ReceiptCategory,
  type ReceiptItem,
} from '@/shared/lib';
import { Modal } from '@/shared/ui';

export function ReceiptModal({
  existing,
  defaultPeriod,
  onSave,
  onParsePdf,
  onClose,
}: {
  existing?: Receipt | null;
  defaultPeriod: string;
  onSave: (r: Receipt) => Promise<void>;
  onParsePdf?: (
    fileName: string,
    fileData: string,
  ) => Promise<{
    category?: ReceiptCategory;
    title?: string;
    account?: string;
    period?: string;
    amount?: string;
    dueDate?: string;
    items?: ReceiptItem[];
    notes?: string;
  } | null>;
  onClose: () => void;
}) {
  const [category, setCategory] = useState<ReceiptCategory>(existing?.category || 'mydom');
  const [title, setTitle] = useState(
    existing?.title || receiptCategories[existing?.category || 'mydom'].defaultTitle,
  );
  const [account, setAccount] = useState(existing?.account || '');
  const [period, setPeriod] = useState(existing?.period || defaultPeriod);
  const [amount, setAmount] = useState(existing?.amount || '');
  const [paidAmount, setPaidAmount] = useState(existing?.paidAmount || '0.00');
  const [status, setStatus] = useState<Receipt['status']>(existing?.status || 'unpaid');
  const [dueDate, setDueDate] = useState(existing?.dueDate || `${defaultPeriod}-25`);
  const [paidDate, setPaidDate] = useState(existing?.paidDate || '');
  const [notes, setNotes] = useState(existing?.notes || '');
  const [fileName, setFileName] = useState(existing?.fileName || '');
  const [fileData, setFileData] = useState(existing?.fileData || '');
  const [items, setItems] = useState<ReceiptItem[]>(
    existing?.items?.length
      ? existing.items
      : (existing?.category || category) === 'mydom'
        ? MYDOM_DEFAULT_ITEMS.map((it, i) => ({
            id: 'item_' + (i + 1),
            name: it.name,
            amount: (Number(it.tariff || 0) * Number(it.volume || 1)).toFixed(2),
            unit: it.unit,
            volume: it.volume,
            tariff: it.tariff,
          }))
        : [],
  );
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [parsingPdf, setParsingPdf] = useState(false);

  function recalculateTotal(newItems: ReceiptItem[]) {
    const sum = newItems.reduce((acc, it) => acc + (Number(it.amount) || 0), 0);
    if (sum > 0) setAmount(sum.toFixed(2));
  }

  function applyMydomTemplate() {
    const templateItems: ReceiptItem[] = MYDOM_DEFAULT_ITEMS.map((it, i) => ({
      id: 'item_' + (i + 1),
      name: it.name,
      amount: (Number(it.tariff || 0) * Number(it.volume || 1)).toFixed(2),
      unit: it.unit,
      volume: it.volume,
      tariff: it.tariff,
    }));
    setItems(templateItems);
    setCategory('mydom');
    setTitle('Единая квитанция · Мэрия г. Бишкек');
    recalculateTotal(templateItems);
  }

  function handleFileUpload(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      setError('Файл квитанции не должен превышать 5 МБ.');
      return;
    }
    setError('');
    setFileName(file.name);
    const reader = new FileReader();
    reader.onload = async () => {
      const dataUrl = typeof reader.result === 'string' ? reader.result : '';
      setFileData(dataUrl);
      if (onParsePdf && dataUrl.startsWith('data:application/pdf;base64,')) {
        setParsingPdf(true);
        try {
          const parsed = await onParsePdf(file.name, dataUrl);
          if (parsed) {
            if (parsed.category) setCategory(parsed.category);
            if (parsed.title) setTitle(parsed.title);
            if (parsed.account) setAccount(parsed.account);
            if (parsed.period) setPeriod(parsed.period);
            if (parsed.dueDate) setDueDate(parsed.dueDate);
            if (parsed.amount && parsed.amount !== '0.00') setAmount(parsed.amount);
            if (parsed.items && parsed.items.length > 0) setItems(parsed.items);
            if (parsed.notes) setNotes(parsed.notes);
          }
        } catch {
          // Non-fatal: keep attached PDF even if auto-parsing fails.
        } finally {
          setParsingPdf(false);
        }
      }
    };
    reader.readAsDataURL(file);
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setSaving(true);
    try {
      const calculatedAmount =
        amount ||
        (items.length
          ? items.reduce((s, it) => s + (Number(it.amount) || 0), 0).toFixed(2)
          : '0.00');
      let finalPaidAmount = paidAmount;
      if (status === 'unpaid') {
        finalPaidAmount = '0.00';
      } else if (status === 'paid' && (!finalPaidAmount || Number(finalPaidAmount) === 0)) {
        finalPaidAmount = calculatedAmount;
      }
      const payload = validateReceipt({
        id: existing?.id,
        period,
        category,
        title,
        account,
        amount: calculatedAmount,
        paidAmount: finalPaidAmount,
        status,
        dueDate,
        paidDate:
          status === 'paid' && !paidDate
            ? new Date().toISOString().slice(0, 10)
            : status === 'unpaid'
              ? ''
              : paidDate,
        items,
        fileName,
        fileData,
        notes,
        created: existing?.created,
      });
      await onSave(payload);
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      title={existing ? 'Редактировать квитанцию' : 'Добавить квитанцию'}
      subtitle="Заполните реквизиты, статьи начислений или прикрепите скан / PDF"
      icon={<FileText size={18} />}
      size="lg"
      onClose={onClose}
    >
      <form onSubmit={handleSubmit} className="receipt_form">
        <div className="receipt_category_picker">
          <label className="form_label">Категория квитанции</label>
          <div className="category_chips">
            {RECEIPT_CATEGORIES.map((cat) => (
              <button
                type="button"
                key={cat}
                className={'category_chip' + (category === cat ? ' active' : '')}
                onClick={() => {
                  setCategory(cat);
                  if (!existing) setTitle(receiptCategories[cat].defaultTitle);
                }}
              >
                {receiptCategories[cat].name}
              </button>
            ))}
          </div>
        </div>

        {category === 'internet' && (
          <div className="isp_quick_select">
            <span className="isp_quick_label">
              <Wifi size={13} /> Провайдеры в Бишкеке (выберите для быстрого заполнения):
            </span>
            <div className="isp_chips">
              {INTERNET_PROVIDERS.map((isp) => (
                <button
                  type="button"
                  key={isp.id}
                  className="isp_chip"
                  onClick={() => {
                    setTitle(`Интернет ${isp.name} · ${isp.planName}`);
                    setAmount(isp.defaultTariff);
                    setItems([
                      {
                        id: 'isp_1',
                        name: `Абонентская плата ${isp.name} (${isp.planName})`,
                        amount: isp.defaultTariff,
                        unit: 'мес.',
                        volume: '1',
                        tariff: isp.defaultTariff,
                      },
                    ]);
                  }}
                >
                  {isp.isMydomPartner && (
                    <span className="partner_star" title="Официальный партнёр «Мой дом»">
                      ★{' '}
                    </span>
                  )}
                  {isp.name} · {isp.defaultTariff} с
                </button>
              ))}
            </div>
          </div>
        )}

        <div className="form_row_grid">
          <div>
            <label className="form_label" htmlFor="receipt_title">
              Название
            </label>
            <input
              id="receipt_title"
              value={title}
              maxLength={120}
              onChange={(e) => setTitle(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="form_label" htmlFor="receipt_account">
              Лицевой счёт
            </label>
            <input
              id="receipt_account"
              placeholder="Например, 0000001"
              value={account}
              maxLength={40}
              onChange={(e) => setAccount(e.target.value)}
            />
          </div>
        </div>

        <div className="form_row_grid three_col">
          <div>
            <label className="form_label" htmlFor="receipt_period">
              Месяц
            </label>
            <input
              id="receipt_period"
              type="month"
              value={period}
              onChange={(e) => setPeriod(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="form_label" htmlFor="receipt_due_date">
              Оплатить до
            </label>
            <input
              id="receipt_due_date"
              type="date"
              value={dueDate}
              onChange={(e) => setDueDate(e.target.value)}
            />
          </div>
          <div>
            <label className="form_label" htmlFor="receipt_status">
              Статус оплаты
            </label>
            <select
              id="receipt_status"
              value={status}
              onChange={(e) => {
                const newStatus = e.target.value as Receipt['status'];
                setStatus(newStatus);
                if (newStatus === 'paid' && (!paidAmount || paidAmount === '0.00')) {
                  setPaidAmount(amount);
                } else if (newStatus === 'unpaid') {
                  setPaidAmount('0.00');
                  setPaidDate('');
                }
              }}
            >
              <option value="unpaid">Ожидает оплаты</option>
              <option value="paid">Оплачено полностью</option>
              <option value="partial">Частично оплачено</option>
            </select>
          </div>
        </div>

        {status === 'paid' && (
          <div className="status_warning_note">
            <ShieldAlert size={15} />
            <span>
              Указывайте статус «Оплачено» только если платёж уже фактически списан в банке.
            </span>
          </div>
        )}

        <div className="form_row_grid">
          <div>
            <label className="form_label" htmlFor="receipt_amount">
              Итого к оплате (сом)
            </label>
            <input
              id="receipt_amount"
              inputMode="decimal"
              placeholder="0.00"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="form_label" htmlFor="receipt_paid_amount">
              Оплачено (сом)
            </label>
            <input
              id="receipt_paid_amount"
              inputMode="decimal"
              placeholder="0.00"
              value={paidAmount}
              onChange={(e) => setPaidAmount(e.target.value)}
            />
          </div>
        </div>

        <div className="receipt_items_section">
          <div className="receipt_items_header">
            <h4>Статьи начислений ({items.length})</h4>
            <div className="receipt_items_actions">
              <button type="button" className="text_button" onClick={applyMydomTemplate}>
                <Sparkles size={14} /> Шаблон «Мой дом»
              </button>
              <button
                type="button"
                className="text_button"
                onClick={() => {
                  const newItems = [
                    ...items,
                    { id: 'item_' + (items.length + 1), name: '', amount: '0.00' },
                  ];
                  setItems(newItems);
                }}
              >
                <Plus size={14} /> Добавить строку
              </button>
            </div>
          </div>

          <div className="receipt_items_list">
            {items.map((it, idx) => (
              <div className="receipt_item_row" key={it.id || idx}>
                <input
                  placeholder="Статья (напр., Лифт)"
                  value={it.name}
                  className="item_name_input"
                  onChange={(e) => {
                    const updated = items.map((x, j) =>
                      j === idx ? { ...x, name: e.target.value } : x,
                    );
                    setItems(updated);
                  }}
                />
                <input
                  placeholder="Сумма"
                  value={it.amount}
                  className="item_amount_input"
                  inputMode="decimal"
                  onChange={(e) => {
                    const updated = items.map((x, j) =>
                      j === idx ? { ...x, amount: e.target.value } : x,
                    );
                    setItems(updated);
                    recalculateTotal(updated);
                  }}
                />
                <button
                  type="button"
                  className="icon_button danger_icon"
                  onClick={() => {
                    const updated = items.filter((_, j) => j !== idx);
                    setItems(updated);
                    recalculateTotal(updated);
                  }}
                  aria-label="Удалить строку"
                >
                  <Trash2 size={14} />
                </button>
              </div>
            ))}
          </div>
        </div>

        <div className="receipt_attachment_box">
          <label className="form_label">Прикрепить файл (PDF или фото квитанции)</label>
          <div className="file_upload_row">
            <input
              type="file"
              id="receipt_file_input"
              accept=".pdf,image/*"
              style={{ display: 'none' }}
              onChange={handleFileUpload}
            />
            <label htmlFor="receipt_file_input" className="secondary_button upload_label_btn">
              {parsingPdf ? <LoaderCircle size={15} className="spin" /> : <Upload size={15} />}{' '}
              {parsingPdf
                ? 'Распознаём PDF…'
                : fileName
                  ? 'Заменить файл'
                  : 'Загрузить PDF / скан (автозаполнение)'}
            </label>
            {fileName && (
              <div className="attached_file_badge">
                <FileText size={15} />
                <span>{fileName}</span>
                <button
                  type="button"
                  className="icon_button"
                  onClick={() => {
                    setFileName('');
                    setFileData('');
                  }}
                  aria-label="Удалить файл"
                >
                  <X size={14} />
                </button>
              </div>
            )}
          </div>
        </div>

        <div>
          <label className="form_label" htmlFor="receipt_notes">
            Примечания
          </label>
          <input
            id="receipt_notes"
            placeholder="Номер чека, комментарий, подробности..."
            value={notes}
            maxLength={200}
            onChange={(e) => setNotes(e.target.value)}
          />
        </div>

        {error && <p className="error">{error}</p>}

        <div className="modal_actions">
          <button type="button" className="secondary_button" onClick={onClose}>
            Отмена
          </button>
          <button className="primary_button" disabled={saving}>
            {saving ? <LoaderCircle size={17} className="spin" /> : <Check size={17} />} Сохранить
            квитанцию
          </button>
        </div>
      </form>
    </Modal>
  );
}
