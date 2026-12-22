'use client';

import {
  HelpCircle,
  History,
  House,
  LayoutGrid,
  Link2,
  Receipt as ReceiptIcon,
  ShieldCheck,
} from 'lucide-react';
import type { Messages } from '@/shared/config';
import type { DashboardView } from '../model/useDashboardController';

export function Sidebar({
  view,
  unpaidCount,
  demo,
  messages,
  onSelectView,
  onToggleDemo,
}: {
  view: DashboardView;
  unpaidCount: number;
  demo: boolean;
  messages: Messages;
  onSelectView: (v: DashboardView) => void;
  onToggleDemo: () => void;
}) {
  const items = [
    { id: 'readings', label: messages.nav.readings, icon: LayoutGrid },
    { id: 'receipts', label: messages.nav.receipts, icon: ReceiptIcon },
    { id: 'history', label: messages.nav.history, icon: History },
    { id: 'connections', label: messages.nav.connections, icon: Link2 },
  ] as const;

  return (
    <aside className="sidebar" aria-label={messages.a11y.sidebarLabel}>
      <a href="/" className="brand">
        <span className="brand_mark" aria-hidden="true">
          <House size={25} strokeWidth={1.7} />
        </span>
        <span>
          Bill Hub<span className="brand_dot">.</span>
          <small>{messages.brand.tagline}</small>
        </span>
      </a>
      <div className="home_card">
        <span className="home_icon" aria-hidden="true">
          <House size={20} />
        </span>
        <div>
          <strong>{messages.brand.homeTitle}</strong>
          <small>{messages.brand.homeLocation}</small>
        </div>
        <span className="home_dot" aria-hidden="true" />
      </div>
      <span className="nav_caption">{messages.brand.navCaption}</span>
      <nav aria-label={messages.a11y.mainNavLabel}>
        {items.map((n) => (
          <button
            key={n.id}
            type="button"
            className={'nav_item ' + (view === n.id ? 'active' : '')}
            onClick={() => onSelectView(n.id)}
            aria-current={view === n.id ? 'page' : undefined}
          >
            <n.icon size={19} aria-hidden="true" />
            {n.label}
            {n.id === 'receipts' && unpaidCount > 0 && (
              <span className="nav_count warning">{unpaidCount}</span>
            )}
            {n.id === 'connections' && <span className="nav_count">6</span>}
          </button>
        ))}
      </nav>
      <div className="sidebar_bottom">
        <div className="private_note">
          <ShieldCheck size={21} aria-hidden="true" />
          <div>
            <strong>{messages.brand.privateTitle}</strong>
            <p>
              {messages.brand.privateLine1}
              <br />
              {messages.brand.privateLine2}
            </p>
          </div>
        </div>
        <button type="button" className="text_button muted" onClick={onToggleDemo}>
          <HelpCircle size={17} aria-hidden="true" />
          {demo ? messages.actions.exitDemo : messages.actions.viewDemo}
        </button>
        <div className="sidebar_footer">
          {messages.brand.footerNote} <span aria-hidden="true">↗</span>
        </div>
      </div>
    </aside>
  );
}
