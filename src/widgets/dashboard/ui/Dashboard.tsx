'use client';

import { ViewTransition } from 'react';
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
  type DashboardView,
  type InitialDashboardState,
} from '../model/useDashboardController';
import { ConnectionsView } from './ConnectionsView';
import { HistoryView } from './HistoryView';
import { ProfileView } from './ProfileView';
import { ReadingsView } from './ReadingsView';
import { ReceiptsView } from './ReceiptsView';
import { Sidebar } from './Sidebar';
import { Topbar } from './Topbar';

const ROUTE_TRANSITION_CLASSES = {
  'nav-forward': 'route-slide-forward',
  'nav-backward': 'route-slide-backward',
  default: 'route-fade',
};

export function Dashboard({
  activeView,
  initialDemo = false,
  authenticated,
  owner = null,
  liveEnabled,
  locale,
  messages,
  initialPeriod,
  initialState,
  onSwitchLocale,
}: {
  activeView: DashboardView;
  initialDemo?: boolean;
  authenticated: boolean;
  owner?: string | null;
  liveEnabled: boolean;
  locale: Locale;
  messages: Messages;
  initialPeriod: string;
  initialState: InitialDashboardState | null;
  onSwitchLocale: (next: Locale) => Promise<void>;
}) {
  const c = useDashboardController({
    activeView,
    authenticated,
    initialDemo,
    locale,
    initialPeriod,
    initialState,
  });
  const currentMonth = bishkekPeriod();

  return (
    <div className="app_shell">
      <Sidebar
        view={activeView}
        unpaidCount={c.unpaidCount}
        demo={c.demo}
        messages={messages}
        hrefFor={c.hrefFor}
        onToggleDemo={c.demo ? c.exitDemo : c.enterDemo}
      />

      <div className="main_shell">
        <Topbar
          view={activeView}
          authenticated={authenticated}
          demo={c.demo}
          owner={owner}
          locale={locale}
          messages={messages}
          profileHref={c.hrefFor('profile')}
          onSwitchLocale={onSwitchLocale}
          onLogout={c.logout}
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

        <ViewTransition
          name="cabinet-main"
          share={ROUTE_TRANSITION_CLASSES}
          enter="route-fade"
          exit="route-fade"
          update="none"
        >
          <main id="main-content" tabIndex={-1}>
            <div className="page_heading">
              <div>
                <div className="eyebrow">
                  <span aria-hidden="true" /> {messages.headings.eyebrow}
                </div>
                <h1>
                  {activeView === 'readings' ? (
                    <>
                      {messages.headings.readingsTitle1}
                      <br className="mobile_break" /> {messages.headings.readingsTitle2}
                    </>
                  ) : activeView === 'receipts' ? (
                    <>
                      {messages.headings.receiptsTitle1}
                      <br className="mobile_break" /> {messages.headings.receiptsTitle2}
                    </>
                  ) : activeView === 'history' ? (
                    messages.headings.historyTitle
                  ) : activeView === 'profile' ? (
                    messages.headings.profileTitle
                  ) : (
                    messages.headings.connectionsTitle
                  )}
                </h1>
                <p>
                  {activeView === 'readings'
                    ? messages.headings.readingsSub
                    : activeView === 'receipts'
                      ? messages.headings.receiptsSub
                      : activeView === 'history'
                        ? messages.headings.historySub
                        : activeView === 'profile'
                          ? messages.headings.profileSub
                          : messages.headings.connectionsSub}
                </p>
              </div>
              {activeView === 'readings' || activeView === 'receipts' ? (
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
                  {activeView === 'receipts' && (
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
                  className={
                    'secondary_button ' + (!authenticated || c.demo ? 'disabled_link' : '')
                  }
                  href={authenticated && !c.demo ? '/api/export' : undefined}
                  aria-disabled={!authenticated || c.demo}
                >
                  <Download size={16} aria-hidden="true" /> {messages.actions.exportJson}
                </a>
              )}
            </div>

            {activeView === 'readings' && (
              <ReadingsView
                period={c.period}
                liveEnabled={liveEnabled}
                accounts={c.accounts}
                readings={c.readings}
                activeReadings={c.activeReadings}
                unpaidCount={c.unpaidCount}
                values={c.values}
                errors={c.errors}
                busy={c.busy}
                onChangeValue={c.setMeterValue}
                onSaveCard={c.saveCard}
                onPrepare={c.prepare}
                onEditAccount={c.setEditing}
                onGoConnections={() => c.navigateView('connections')}
                onGoReceipts={() => c.navigateView('receipts')}
              />
            )}

            {activeView === 'receipts' && (
              <ReceiptsView
                period={c.period}
                activeReadings={c.activeReadings}
                allReceipts={c.receipts}
                monthlyReceipts={c.monthlyReceipts}
                filteredReceipts={c.filteredReceipts}
                receiptFilter={c.receiptFilter}
                internetSettings={c.internetSettings}
                checkingChannels={c.checkingChannels}
                syncingMydom={c.syncingMydom}
                reconciling={c.reconciling}
                onFilterChange={c.setReceiptFilter}
                onCheckChannels={c.checkOpenChannels}
                onSyncAll={c.syncAllReceipts}
                onReconcilePayments={c.reconcilePayments}
                onImportPdf={c.importReceiptPdf}
                onNewReceipt={() => c.setEditingReceipt('new')}
                onOpenInternet={() => c.setInternetModalOpen(true)}
                onCreateInternetBill={c.createInternetReceipt}
                onQuickMarkInternetPaid={c.quickMarkInternetPaid}
                onViewReceipt={c.setViewingReceipt}
                onEditReceipt={c.setEditingReceipt}
                onPayReceipt={c.setPaymentReceipt}
                onDeleteReceipt={c.deleteReceipt}
              />
            )}

            {activeView === 'connections' && (
              <ConnectionsView
                accounts={c.accounts}
                internetSettings={c.internetSettings}
                onEditAccount={c.setEditing}
                onOpenMydom={() => c.setMydomModalOpen(true)}
                onOpenInternet={() => c.setInternetModalOpen(true)}
              />
            )}

            {activeView === 'history' && (
              <HistoryView
                readings={c.readings}
                filter={c.filter}
                onFilterChange={c.setFilter}
                onCopy={c.copyReading}
                onGoReadings={() => c.navigateView('readings')}
              />
            )}

            {activeView === 'profile' && (
              <ProfileView
                authenticated={authenticated}
                demo={c.demo}
                owner={owner}
                liveEnabled={liveEnabled}
                locale={locale}
                messages={messages}
                accounts={c.accounts}
                readings={c.readings}
                receipts={c.receipts}
                internetSettings={c.internetSettings}
                checkingChannels={c.checkingChannels}
                onSwitchLocale={onSwitchLocale}
                onEditAccount={c.setEditing}
                onOpenMydom={() => c.setMydomModalOpen(true)}
                onOpenInternet={() => c.setInternetModalOpen(true)}
                onCheckChannels={c.checkOpenChannels}
                onLogout={c.logout}
              />
            )}

            <footer className="page_footer">
              <span>
                Bill Hub. <span>{messages.brand.footerMoto}</span>
              </span>
              <span>Asia/Bishkek · UTC+6 · ISO 8601 / KGS</span>
            </footer>
          </main>
        </ViewTransition>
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
          onParsePdf={c.parseReceiptPdfDraft}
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
        onSave={c.saveMydomSettings}
        onSync={c.syncMydom}
        onImportPdf={c.importReceiptPdf}
      />

      <InternetSettingsModal
        open={c.internetModalOpen}
        settings={c.internetSettings}
        period={c.period}
        onClose={() => c.setInternetModalOpen(false)}
        onChange={c.setInternetSettings}
        onSave={c.saveInternetSettings}
        onCreateReceipt={c.createInternetReceipt}
        onSyncLive={c.syncInternetLive}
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
