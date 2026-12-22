import { cookies, headers } from 'next/headers';
import {
  getMessages,
  LOCALE_COOKIE,
  resolveLocale,
  type Locale,
  type Messages,
} from '@/shared/config';

export async function getServerI18n(): Promise<{ locale: Locale; messages: Messages }> {
  const cookieStore = await cookies();
  const headerStore = await headers();
  const locale = resolveLocale(
    cookieStore.get(LOCALE_COOKIE)?.value,
    headerStore.get('accept-language'),
  );
  return { locale, messages: getMessages(locale) };
}
