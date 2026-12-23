import type { Metadata } from 'next';
import { cookies } from 'next/headers';
import { bishkekPeriod } from '@/shared/lib';
import { Dashboard, type DashboardView } from '@/widgets/dashboard';
import { COOKIE_NAME, verifySession } from '@/lib/auth.mjs';
import { getConfig } from '@/lib/config.mjs';
import { loadInitialState } from '@/lib/server-state.mjs';
import { setLocaleAction } from './actions';
import { getServerI18n } from './i18n';

export async function buildCabinetMetadata(view: DashboardView): Promise<Metadata> {
  const { messages } = await getServerI18n();
  return {
    title: `Bill Hub · ${messages.nav[view]}`,
    description: messages.meta.description,
  };
}

export async function renderCabinetPage(
  view: DashboardView,
  searchParams?: Promise<{ demo?: string }>,
) {
  const [cookieStore, { locale, messages }, resolvedSearch] = await Promise.all([
    cookies(),
    getServerI18n(),
    searchParams ?? Promise.resolve<{ demo?: string }>({}),
  ]);
  const owner = verifySession(cookieStore.get(COOKIE_NAME)?.value);
  const authenticated = Boolean(owner);
  const initialState = authenticated ? await loadInitialState(owner as string) : null;
  const initialDemo = resolvedSearch?.demo === '1';

  return (
    <Dashboard
      activeView={view}
      initialDemo={initialDemo}
      authenticated={authenticated}
      owner={owner ?? null}
      liveEnabled={getConfig().live}
      locale={locale}
      messages={messages}
      initialPeriod={bishkekPeriod()}
      initialState={initialState}
      onSwitchLocale={setLocaleAction}
    />
  );
}
