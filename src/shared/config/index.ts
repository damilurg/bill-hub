import { LOCALE_COOKIE, resolveLocale, type Locale, type Messages } from './i18n';
import { messagesEn } from './messages-en';
import { messagesRu } from './messages-ru';

export function getMessages(locale: Locale): Messages {
  return locale === 'en' ? messagesEn : messagesRu;
}

export { LOCALE_COOKIE, resolveLocale, type Locale, type Messages };
