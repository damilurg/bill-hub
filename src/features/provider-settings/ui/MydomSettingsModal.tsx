'use client';

import { useState, type ChangeEvent, type DragEvent } from 'react';
import {
  Building2,
  Check,
  CheckCircle2,
  FileUp,
  HelpCircle,
  Info,
  LoaderCircle,
  RefreshCw,
  ShieldCheck,
  Trash2,
} from 'lucide-react';
import { Modal } from '@/shared/ui';

export type MydomSettings = {
  account: string;
  phone: string;
  token: string;
  autoSync: boolean;
  hasToken?: boolean;
  tokenFromEnv?: boolean;
  clearToken?: boolean;
};

export function MydomSettingsModal({
  open,
  settings,
  syncing,
  onClose,
  onChange,
  onSave,
  onSync,
  onImportPdf,
}: {
  open: boolean;
  settings: MydomSettings;
  syncing: boolean;
  onClose: () => void;
  onChange: (s: MydomSettings) => void;
  onSave: () => Promise<void>;
  onSync: () => Promise<void>;
  onImportPdf: (fileName: string, fileData: string) => Promise<void>;
}) {
  const [tokenHelp, setTokenHelp] = useState(false);
  const [saving, setSaving] = useState(false);
  const [importing, setImporting] = useState(false);
  const [dragging, setDragging] = useState(false);
  const [error, setError] = useState('');

  if (!open) return null;

  async function processPdfFile(file: File) {
    setError('');
    if (!file.name.toLowerCase().endsWith('.pdf') && file.type !== 'application/pdf') {
      setError('Поддерживаются файлы PDF из приложений «Мой дом» и «Мой свет».');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setError('PDF-файл не должен превышать 5 МБ.');
      return;
    }
    setImporting(true);
    try {
      const dataUrl = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : '');
        reader.onerror = () => reject(new Error('Не удалось прочитать файл.'));
        reader.readAsDataURL(file);
      });
      await onImportPdf(file.name, dataUrl);
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setImporting(false);
    }
  }

  function handleFileChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (file) void processPdfFile(file);
  }

  function handleDrop(e: DragEvent<HTMLLabelElement>) {
    e.preventDefault();
    setDragging(false);
    const file = e.dataTransfer.files?.[0];
    if (file) void processPdfFile(file);
  }

  async function handleSaveOnly() {
    setError('');
    setSaving(true);
    try {
      await onSave();
      onClose();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      title="Подключение «Мой дом»"
      subtitle="Автоимпорт PDF-квитанций и хранение настроек в PostgreSQL"
      icon={<Building2 size={18} />}
      size="md"
      onClose={onClose}
    >
      <div className="mydom_modal_content">
        <label
          htmlFor="mydom_pdf_drop"
          className={'pdf_dropzone' + (dragging ? ' dragging' : '')}
          onDragOver={(e) => {
            e.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={handleDrop}
        >
          <input
            id="mydom_pdf_drop"
            type="file"
            accept=".pdf,application/pdf"
            style={{ display: 'none' }}
            disabled={importing}
            onChange={handleFileChange}
          />
          <span className="pdf_dropzone_icon" aria-hidden="true">
            {importing ? <LoaderCircle size={22} className="spin" /> : <FileUp size={22} />}
          </span>
          <div className="pdf_dropzone_text">
            <strong>
              {importing
                ? 'Распознаём PDF-квитанцию…'
                : 'Импорт PDF из «Мой дом» или «Мой свет» в 1 клик'}
            </strong>
            <small>
              Перетащите PDF сюда или нажмите для выбора — бэкенд сам извлечёт сумму, период, статьи
              «Тазалык» / «Теплосеть» и разделит счёт «НЭСК»
            </small>
          </div>
        </label>

        <div className="form_divider" style={{ margin: '4px 0' }} />

        <div className="form_row_grid">
          <div>
            <label className="form_label" htmlFor="mydom_account">
              Лицевой счёт / Код квартиры
            </label>
            <input
              id="mydom_account"
              type="text"
              value={settings.account}
              placeholder="Например, 0000001"
              onChange={(e) => onChange({ ...settings, account: e.target.value })}
            />
          </div>
          <div>
            <label className="form_label" htmlFor="mydom_phone">
              Телефон в приложении
            </label>
            <input
              id="mydom_phone"
              type="tel"
              value={settings.phone}
              placeholder="+996 700 000 000"
              onChange={(e) => onChange({ ...settings, phone: e.target.value })}
            />
          </div>
        </div>

        <div className="form_group">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <label className="form_label" htmlFor="mydom_token" style={{ margin: 0 }}>
              Bearer-токен сессии (опционально)
            </label>
            <button type="button" className="text_button" onClick={() => setTokenHelp(!tokenHelp)}>
              <HelpCircle size={13} /> {tokenHelp ? 'Скрыть подсказку' : 'Как работает?'}
            </button>
          </div>
          {settings.hasToken && !settings.clearToken && (
            <div className="secret_saved_badge">
              <ShieldCheck size={14} aria-hidden="true" />
              <span>
                {settings.tokenFromEnv
                  ? 'Токен задан через серверный .env (MYDOM_BEARER_TOKEN)'
                  : 'Токен сохранён в PostgreSQL (не передаётся в браузер)'}
              </span>
              {!settings.tokenFromEnv && (
                <button
                  type="button"
                  className="text_button danger"
                  onClick={() => onChange({ ...settings, token: '', clearToken: true })}
                >
                  <Trash2 size={12} /> Очистить
                </button>
              )}
            </div>
          )}
          <input
            id="mydom_token"
            type="password"
            className="font_mono"
            style={{ marginTop: '6px' }}
            value={settings.token}
            placeholder={
              settings.hasToken && !settings.clearToken
                ? 'Оставьте пустым, чтобы сохранить текущий токен'
                : 'Bearer token (необязательно при импорте PDF)'
            }
            onChange={(e) => onChange({ ...settings, token: e.target.value, clearToken: false })}
          />
          {tokenHelp && (
            <div className="token_help_callout">
              <Info size={16} />
              <div style={{ fontSize: '12px', lineHeight: '1.5' }}>
                Приложение «Мой дом» защищено SMS-кодами. Самый надёжный способ — загрузить PDF
                квитанции выше (парсер на Go сам извлечёт обе страницы). Если вы используете свой
                Bearer-токен, его можно задать здесь или через переменную{' '}
                <code>MYDOM_BEARER_TOKEN</code> в серверном <code>.env</code>.
              </div>
            </div>
          )}
        </div>

        <label className="confirm_checkbox_label">
          <input
            type="checkbox"
            checked={settings.autoSync}
            onChange={(e) => onChange({ ...settings, autoSync: e.target.checked })}
          />
          <span>Сохранить привязку квартиры и напоминать о квитанции 5-го числа месяца</span>
        </label>

        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}

        <div className="modal_actions">
          <button type="button" className="secondary_button" onClick={onClose}>
            Отмена
          </button>
          <button
            type="button"
            className="secondary_button"
            disabled={saving || syncing}
            onClick={handleSaveOnly}
          >
            {saving ? <LoaderCircle size={15} className="spin" /> : <Check size={15} />}
            Сохранить настройки
          </button>
          {(settings.hasToken || settings.token.trim().length > 10) && (
            <button
              type="button"
              className="primary_button"
              disabled={syncing || saving}
              onClick={onSync}
            >
              {syncing ? <LoaderCircle size={15} className="spin" /> : <RefreshCw size={15} />}
              {syncing ? 'Синхронизация…' : 'Синхронизировать по API'}
            </button>
          )}
          {!settings.hasToken && settings.token.trim().length <= 10 && (
            <button
              type="button"
              className="primary_button"
              disabled={saving || importing}
              onClick={handleSaveOnly}
            >
              <CheckCircle2 size={15} /> Готово
            </button>
          )}
        </div>
      </div>
    </Modal>
  );
}
