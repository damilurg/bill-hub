'use client';

import { useState, useTransition, type FormEvent } from 'react';
import type { Locale, Messages } from '@/shared/config';

export function LoginForm({
  locale,
  messages,
  languageSwitcherLabel,
  onSwitchLocale,
}: {
  locale: Locale;
  messages: Messages['login'];
  languageSwitcherLabel: string;
  onSwitchLocale: (next: Locale) => Promise<void>;
}) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [switching, startTransition] = useTransition();

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError('');
    const data = new FormData(event.currentTarget);
    try {
      const response = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: data.get('username'), password: data.get('password') }),
      });
      if (!response.ok) {
        const json = await response.json().catch(() => null);
        throw new Error(json?.error || json?.detail || messages.fallbackError);
      }
      window.location.assign('/');
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <main id="main-content" tabIndex={-1} className="login_page">
      <form className="login_card" onSubmit={submit} aria-busy={busy}>
        <div className="login_top_row">
          <a className="login_brand" href="/">
            Bill Hub<span>.</span>
          </a>
          <div className="locale_switch" role="group" aria-label={languageSwitcherLabel}>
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
        </div>
        <h1>{messages.title}</h1>
        <p>{messages.subtitle}</p>
        <label>
          {messages.username}
          <input
            name="username"
            autoComplete="username"
            required
            defaultValue="admin"
            maxLength={80}
          />
        </label>
        <label>
          {messages.password}
          <input
            name="password"
            type="password"
            autoComplete="current-password"
            required
            maxLength={256}
          />
        </label>
        {error && (
          <p className="error" role="alert" aria-live="assertive">
            {error}
          </p>
        )}
        <button type="submit" className="primary_button" disabled={busy}>
          {busy ? messages.submitting : messages.submit}
        </button>
        <a href="/" className="text_button">
          {messages.backHome}
        </a>
      </form>
    </main>
  );
}
