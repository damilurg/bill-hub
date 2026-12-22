import { LoginForm } from '@/features/auth';
import { setLocaleAction } from '../actions';
import { getServerI18n } from '../i18n';

export const dynamic = 'force-dynamic';

export default async function LoginPage() {
  const { locale, messages } = await getServerI18n();
  return (
    <LoginForm
      locale={locale}
      messages={messages.login}
      languageSwitcherLabel={messages.a11y.languageSwitcherLabel}
      onSwitchLocale={setLocaleAction}
    />
  );
}
