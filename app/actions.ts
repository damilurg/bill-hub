'use server';

import { cookies } from 'next/headers';
import { revalidatePath } from 'next/cache';
import { LOCALE_COOKIE, type Locale } from '@/shared/config';

export async function setLocaleAction(nextLocale: Locale): Promise<void> {
  const safeLocale: Locale = nextLocale === 'en' ? 'en' : 'ru';
  const cookieStore = await cookies();
  cookieStore.set(LOCALE_COOKIE, safeLocale, {
    httpOnly: false,
    sameSite: 'lax',
    path: '/',
    maxAge: 60 * 60 * 24 * 365,
  });
  revalidatePath('/', 'layout');
}
