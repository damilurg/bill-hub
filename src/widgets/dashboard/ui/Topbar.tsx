'use client';

import { useTransition } from 'react';
import Link from 'next/link';
import { ChevronRight, House, LockKeyhole } from 'lucide-react';
import type { Locale, Messages } from '@/shared/config';
import { transitionTypesFor, type DashboardView } from '../model/useDashboardController';

export function Topbar({
  view,
  authenticated,
  demo,
  owner,
  locale,
  messages,
  profileHref,
  onSwitchLocale,
  onLogout,
}: {
  view: DashboardView;
  authenticated: boolean;
  demo: boolean;
  owner: string | null;
  locale: Locale;
  messages: Messages;
  profileHref: string;
  onSwitchLocale: (next: Locale) => Promise<void>;
  onLogout: () => Promise<void>;
}) {
  const [switching, startTransition] = useTransition();
  const monogram = (demo ? 'Д' : owner ? owner.slice(0, 1) : 'Д').toUpperCase();
  const profileLabel = demo ? 'Demo' : owner || messages.brand.homeTitle;
  const profileSub = demo ? 'Демо' : authenticated ? messages.nav.profile : messages.actions.signIn;

  return (
    <header className="topbar">
      <nav className="breadcrumb" aria-label={messages.a11y.breadcrumbLabel}>
        <House size={15} aria-hidden="true" />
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
        <Link
          href={profileHref}
          transitionTypes={transitionTypesFor(view, 'profile')}
          className={'profile_trigger' + (view === 'profile' ? ' active' : '')}
          aria-label={messages.a11y.accountSettings}
          aria-current={view === 'profile' ? 'page' : undefined}
        >
          <span className="avatar" aria-hidden="true">
            {monogram}
            <i className={'avatar_dot' + (authenticated && !demo ? ' live' : '')} />
          </span>
          <span className="profile_trigger_text">
            <strong>{profileLabel}</strong>
            <small>{profileSub}</small>
          </span>
          <ChevronRight size={14} className="profile_trigger_chev" aria-hidden="true" />
        </Link>
      </div>
    </header>
  );
}
