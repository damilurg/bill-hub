import { cookies } from 'next/headers';
import { bishkekPeriod } from '@/shared/lib';
import { Dashboard } from '@/widgets/dashboard';
import { COOKIE_NAME, verifySession } from '@/lib/auth.mjs';
import { getConfig } from '@/lib/config.mjs';
import { loadInitialState } from '@/lib/server-state.mjs';
import { setLocaleAction } from './actions';
import { getServerI18n } from './i18n';

export const dynamic = 'force-dynamic';

export default async function Home() {
  const cookieStore = await cookies();
  const owner = verifySession(cookieStore.get(COOKIE_NAME)?.value);
  const authenticated = Boolean(owner);
  const [{ locale, messages }, initialState] = await Promise.all([
    getServerI18n(),
    authenticated ? loadInitialState(owner as string) : Promise.resolve(null),
  ]);

  return (
    <Dashboard
      authenticated={authenticated}
      liveEnabled={getConfig().live}
      locale={locale}
      messages={messages}
      initialPeriod={bishkekPeriod()}
      initialState={initialState}
      onSwitchLocale={setLocaleAction}
    />
  );
}
