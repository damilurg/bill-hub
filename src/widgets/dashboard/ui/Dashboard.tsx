'use client';

import {
  ArrowRight,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Download,
  Info,
  Plus,
  RefreshCw,
  X,
} from 'lucide-react';
import type { Locale, Messages } from '@/shared/config';
import { bishkekPeriod, monthLabel, shiftMonth } from '@/shared/lib';
import { ReceiptViewModal } from '@/entities/receipt';
import { AccountModal } from '@/features/account-editor';
import { ChannelsCheckModal } from '@/features/channel-check';
import { InternetSettingsModal, MydomSettingsModal } from '@/features/provider-settings';
import { ReviewSubmitModal } from '@/features/reading-review';
import { ReceiptModal } from '@/features/receipt-editor';
import { PaymentConfirmModal } from '@/features/receipt-payment';
import {
  useDashboardController,
  type InitialDashboardState,
} from '../model/useDashboardController';
import { ConnectionsView } from './ConnectionsView';
import { HistoryView } from './HistoryView';
import { ReadingsView } from './ReadingsView';
import { ReceiptsView } from './ReceiptsView';
import { Sidebar } from './Sidebar';
import { Topbar } from './Topbar';

export function Dashboard({
  authenticated,
  liveEnabled,
  locale,
  messages,
  initialPeriod,
  initialState,
  onSwitchLocale,
}: {
  authenticated: boolean;
  liveEnabled: boolean;
  locale: Locale;
  messages: Messages;
  initialPeriod: string;
  initialState: InitialDashboardState | null;
  onSwitchLocale: (next: Locale) => Promise<void>;
}) {
  const c = useDashboardController({ authenticated, locale, initialPeriod, initialState });
  const currentMonth = bishkekPeriod();

  return (
    <div className="app_shell">
      <Sidebar
        view={c.view}
        unpaidCount={c.unpaidCount}
        demo={c.demo}
        messages={messages}
        onSelectView={c.setView}
        onToggleDemo={c.demo ? c.exitDemo : c.enterDemo}
      />

      <div className="main_shell">
        <Topbar
          view={c.view}
          authenticated={authenticated}
          locale={locale}
          messages={messages}
          onSwitchLocale={onSwitchLocale}
          onLogout={c.logout}
          onOpenConnections={() => c.setView('connections')}
        />

        {c.demo && (
          <div className="demo_banner" role="status" aria-live="polite">
            <Info size={16} aria-hidden="true" />
            <span>{messages.banners.demo}</span>
            <button type="button" onClick={c.exitDemo}>
              {messages.actions.exitDemo} <X size={14} aria-hidden="true" />
            </button>
          </div>
        )}
        {!authenticated && !c.demo && (
          <div className="signin_banner" role="region" aria-label={messages.actions.signIn}>
            <span>{messages.banners.signInPrompt}</span>
            <a href="/login" target="_top">
              {messages.actions.signIn} <ArrowRight size={15} aria-hidden="true" />
            </a>
            <button type="button" onClick={c.enterDemo}>
              {messages.actions.viewDemo}
            </button>
          </div>
        )}

        <main id="main-content" tabIndex={-1}>
          <div className="page_heading">
            <div>
              <div className="eyebrow">
                <span aria-hidden="true" /> {messages.headings.eyebrow}
              </div>
              <h1>
                {c.view === 'readings' ? (
                  <>
                    {messages.headings.readingsTitle1}
                    <br className="mobile_break" /> {messages.headings.readingsTitle2}
                  </>
                ) : c.view === 'receipts' ? (
                  <>
                    {messages.headings.receiptsTitle1}
                    <br className="mobile_break" /> {messages.headings.receiptsTitle2}
                  </>
                ) : c.view === 'history' ? (
                  messages.headings.historyTitle
                ) : (
                  messages.headings.connectionsTitle
                )}
              </h1>
              <p>
                {c.view === 'readings'
                  ? messages.headings.readingsSub
                  : c.view === 'receipts'
                    ? messages.headings.receiptsSub
                    : c.view === 'history'
                      ? messages.headings.historySub
                      : messages.headings.connectionsSub}
              </p>
            </div>
            {c.view === 'readings' || c.view === 'receipts' ? (
              <div className="heading_controls_cluster">
                <div className="month_switch">
                  <button
                    type="button"
                    className="icon_button"
                    aria-label={messages.a11y.prevMonth}
                    onClick={() => c.setPeriod(shiftMonth(c.period, -1))}
                  >
                    <ChevronLeft size={17} aria-hidden="true" />
                  </button>
                  <CalendarDays size={16} aria-hidden="true" />
                  <span>{monthLabel(c.period, locale)}</span>
                  <button
                    type="button"
                    className="icon_button"
                    aria-label={messages.a11y.nextMonth}
                    disabled={c.period >= currentMonth}
                    onClick={() => c.setPeriod(shiftMonth(c.period, 1))}
                  >
                    <ChevronRight size={17} aria-hidden="true" />
                  </button>
                </div>
                {c.view === 'receipts' && (
                  <div className="receipt_actions_cluster">
                    <button
                      type="button"
                      className="secondary_button sync_mydom_button"
                      disabled={c.syncingMydom}
                      onClick={c.syncMydom}
                    >
                      <RefreshCw
                        size={14}
                        aria-hidden="true"
                        className={c.syncingMydom ? 'spin' : ''}
                      />
                      <span>
                        {c.syncingMydom ? messages.actions.syncing : messages.actions.syncMydom}
                      </span>
                    </button>
                    <button
                      type="button"
                      className="primary_button"
                      onClick={() => c.setEditingReceipt('new')}
                    >
                      <Plus size={16} aria-hidden="true" /> {messages.actions.addReceipt}
                    </button>
                  </div>
                )}
              </div>
            ) : (
              <a
                className={'secondary_button ' + (!authenticated || c.demo ? 'disabled_link' : '')}
                href={authenticated && !c.demo ? '/api/export' : undefined}
                aria-disabled={!authenticated || c.demo}
              >
                <Download size={16} aria-hidden="true" /> {messages.actions.exportJson}
              </a>
            )}
          </div>

          {c.view === 'readings' && (
            <ReadingsView
              period={c.period}
              liveEnabled={liveEnabled}
              accounts={c.accounts}
              readings={c.readings}
              activeReadings={c.activeReadings}
              values={c.values}
              errors={c.errors}
              busy={c.busy}
              onChangeValue={c.setMeterValue}
              onSaveCard={c.saveCard}
              onPrepare={c.prepare}
              onEditAccount={c.setEditing}
              onGoConnections={() => c.setView('connections')}
            />
          )}

          {c.view === 'receipts' && (
            <ReceiptsView
              period={c.period}
              activeReadings={c.activeReadings}
              monthlyReceipts={c.monthlyReceipts}
              filteredReceipts={c.filteredReceipts}
              receiptFilter={c.receiptFilter}
              checkingChannels={c.checkingChannels}
              syncingMydom={c.syncingMydom}
              onFilterChange={c.setReceiptFilter}
              onCheckChannels={c.checkOpenChannels}
              onSyncAll={c.syncAllReceipts}
              onNewReceipt={() => c.setEditingReceipt('new')}
              onViewReceipt={c.setViewingReceipt}
              onEditReceipt={c.setEditingReceipt}
              onPayReceipt={c.setPaymentReceipt}
              onDeleteReceipt={c.deleteReceipt}
            />
          )}

          {c.view === 'connections' && (
            <ConnectionsView
              accounts={c.accounts}
              internetSettings={c.internetSettings}
              onEditAccount={c.setEditing}
              onOpenMydom={() => c.setMydomModalOpen(true)}
              onOpenInternet={() => c.setInternetModalOpen(true)}
            />
          )}

          {c.view === 'history' && (
            <HistoryView
              readings={c.readings}
              filter={c.filter}
              onFilterChange={c.setFilter}
              onCopy={c.copyReading}
              onGoReadings={() => c.setView('readings')}
            />
          )}

          <footer className="page_footer">
            <span>
              Bill Hub. <span>{messages.brand.footerMoto}</span>
            </span>
            <span>Asia/Bishkek · UTC+6 · ISO 8601 / KGS</span>
          </footer>
        </main>
      </div>

      {c.editing && (
        <AccountModal
          provider={c.editing}
          existing={c.accounts.find((a) => a.provider === c.editing)}
          onSave={c.saveAccount}
          onClose={() => c.setEditing(null)}
        />
      )}

      {c.review && (
        <ReviewSubmitModal
          period={c.period}
          demo={c.demo}
          liveEnabled={liveEnabled}
          busy={c.busy}
          checked={c.checked}
          activeReadings={c.activeReadings}
          onCheckedChange={c.setChecked}
          onSendOne={c.sendOne}
          onSendAll={c.sendAll}
          onCopy={c.copyReading}
          onClose={() => c.setReview(false)}
        />
      )}

      {c.editingReceipt && (
        <ReceiptModal
          existing={c.editingReceipt === 'new' ? null : c.editingReceipt}
          defaultPeriod={c.period}
          onSave={c.saveReceipt}
          onClose={() => c.setEditingReceipt(null)}
        />
      )}

      {c.viewingReceipt && (
        <ReceiptViewModal
          receipt={c.viewingReceipt}
          onEdit={() => {
            const target = c.viewingReceipt;
            c.setViewingReceipt(null);
            c.setEditingReceipt(target);
          }}
          onDelete={async () => {
            if (!c.viewingReceipt) return;
            await c.deleteReceipt(c.viewingReceipt.id);
            c.setViewingReceipt(null);
          }}
          onManagePayment={() => {
            const target = c.viewingReceipt;
            c.setViewingReceipt(null);
            c.setPaymentReceipt(target);
          }}
          onClose={() => c.setViewingReceipt(null)}
        />
      )}

      {c.paymentReceipt && (
        <PaymentConfirmModal
          receipt={c.paymentReceipt}
          onSave={c.saveReceiptPayment}
          onClose={() => c.setPaymentReceipt(null)}
        />
      )}

      <MydomSettingsModal
        open={c.mydomModalOpen}
        settings={c.mydomSettings}
        syncing={c.syncingMydom}
        onClose={() => c.setMydomModalOpen(false)}
        onChange={c.setMydomSettings}
        onSync={c.syncMydom}
      />

      <InternetSettingsModal
        open={c.internetModalOpen}
        settings={c.internetSettings}
        period={c.period}
        onClose={() => c.setInternetModalOpen(false)}
        onChange={c.setInternetSettings}
        onCreateReceipt={c.createInternetReceipt}
      />

      <ChannelsCheckModal
        open={c.channelsModalOpen}
        loading={c.checkingChannels}
        data={c.channelsData}
        onClose={() => c.setChannelsModalOpen(false)}
        onRecheck={c.checkOpenChannels}
      />

      {c.notice && (
        <div className="toast" role="status" aria-live="polite" aria-atomic="true">
          <Info size={18} aria-hidden="true" />
          <span>{c.notice}</span>
          <button
            type="button"
            aria-label={messages.a11y.dismissNotice}
            onClick={() => c.setNotice('')}
          >
            <X size={16} aria-hidden="true" />
          </button>
        </div>
      )}
    </div>
  );
}
