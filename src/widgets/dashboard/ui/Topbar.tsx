'use client';

import { useTransition } from 'react';
import { House, LockKeyhole } from 'lucide-react';
import type { Locale, Messages } from '@/shared/config';
import type { DashboardView } from '../model/useDashboardController';

export function Topbar({
  view,
  authenticated,
  locale,
  messages,
  onSwitchLocale,
  onLogout,
  onOpenConnections,
}: {
  view: DashboardView;
  authenticated: boolean;
  locale: Locale;
  messages: Messages;
  onSwitchLocale: (next: Locale) => Promise<void>;
  onLogout: () => Promise<void>;
  onOpenConnections: () => void;
}) {
  const [switching, startTransition] = useTransition();

  return (
    <header className="topbar">
      <nav className="breadcrumb" aria-label={messages.a11y.breadcrumbLabel}>
        <House size={16} aria-hidden="true" />
        <span>{messages.brand.homeTitle}</span>
        <span aria-hidden="true">/</span>
        <strong aria-current="page">{messages.nav[view]}</strong>
      </nav>
      <div className="topbar_right">
        <div
          className="locale_switch"
          role="group"
          aria-label={messages.a11y.languageSwitcherLabel}
        >
          {(['ru', 'en'] as const).map((code) => (
            <button
              key={code}
              type="button"
              className={'locale_btn' + (locale === code ? ' active' : '')}
              aria-pressed={locale === code}
              disabled={switching}
              onClick={() => startTransition(() => onSwitchLocale(code))}
            >
              {code.toUpperCase()}
            </button>
          ))}
        </div>
        <span className="private_badge">
          <LockKeyhole size={13} aria-hidden="true" /> {messages.brand.privateBadge}
        </span>
        {authenticated && (
          <button type="button" className="text_button" onClick={onLogout}>
            {messages.actions.signOut}
          </button>
        )}
        <button
          type="button"
          className="avatar"
          aria-label={messages.a11y.accountSettings}
          onClick={onOpenConnections}
        >
          Д
        </button>
      </div>
    </header>
  );
}
