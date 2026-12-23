'use client';

import Link from 'next/link';
import {
  HelpCircle,
  History,
  House,
  LayoutGrid,
  Link2,
  Receipt as ReceiptIcon,
  ShieldCheck,
  UserRound,
} from 'lucide-react';
import type { Messages } from '@/shared/config';
import { transitionTypesFor, type DashboardView } from '../model/useDashboardController';

export function Sidebar({
  view,
  unpaidCount,
  demo,
  messages,
  hrefFor,
  onToggleDemo,
}: {
  view: DashboardView;
  unpaidCount: number;
  demo: boolean;
  messages: Messages;
  hrefFor: (v: DashboardView) => string;
  onToggleDemo: () => void;
}) {
  const items = [
    { id: 'readings', label: messages.nav.readings, icon: LayoutGrid },
    { id: 'receipts', label: messages.nav.receipts, icon: ReceiptIcon },
    { id: 'history', label: messages.nav.history, icon: History },
    { id: 'connections', label: messages.nav.connections, icon: Link2 },
    { id: 'profile', label: messages.nav.profile, icon: UserRound },
  ] as const;

  return (
    <aside className="sidebar" aria-label={messages.a11y.sidebarLabel}>
      <Link
        href={hrefFor('readings')}
        transitionTypes={transitionTypesFor(view, 'readings')}
        className="brand"
      >
        <span className="brand_mark" aria-hidden="true">
          <House size={25} strokeWidth={1.7} />
        </span>
        <span>
          Bill Hub<span className="brand_dot">.</span>
          <small>{messages.brand.tagline}</small>
        </span>
      </Link>
      <Link
        href={hrefFor('profile')}
        transitionTypes={transitionTypesFor(view, 'profile')}
        className={'home_card' + (view === 'profile' ? ' active' : '')}
      >
        <span className="home_icon" aria-hidden="true">
          <House size={19} />
        </span>
        <div>
          <strong>{messages.brand.homeTitle}</strong>
          <small>{messages.brand.homeLocation}</small>
        </div>
        <span className="home_dot" aria-hidden="true" />
      </Link>
      <span className="nav_caption">{messages.brand.navCaption}</span>
      <nav aria-label={messages.a11y.mainNavLabel}>
        {items.map((n) => (
          <Link
            key={n.id}
            href={hrefFor(n.id)}
            transitionTypes={transitionTypesFor(view, n.id)}
            className={'nav_item ' + (view === n.id ? 'active' : '')}
            aria-current={view === n.id ? 'page' : undefined}
          >
            {view === n.id && <span className="nav_active_bg" aria-hidden="true" />}
            <n.icon size={18} aria-hidden="true" />
            <span className="nav_label">{n.label}</span>
            {n.id === 'receipts' && unpaidCount > 0 && (
              <span className="nav_count warning">{unpaidCount}</span>
            )}
            {n.id === 'connections' && <span className="nav_count">6</span>}
          </Link>
        ))}
      </nav>
      <div className="sidebar_bottom">
        <div className="private_note">
          <ShieldCheck size={20} aria-hidden="true" />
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
          <HelpCircle size={16} aria-hidden="true" />
          {demo ? messages.actions.exitDemo : messages.actions.viewDemo}
        </button>
        <div className="sidebar_footer">
          {messages.brand.footerNote} <span aria-hidden="true">↗</span>
        </div>
      </div>
    </aside>
  );
}
