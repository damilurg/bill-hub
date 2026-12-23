export type Locale = 'ru' | 'en';

export const LOCALE_COOKIE = 'bill_hub_locale';

export type Messages = {
  meta: {
    title: string;
    description: string;
  };
  a11y: {
    skipToContent: string;
    sidebarLabel: string;
    mainNavLabel: string;
    breadcrumbLabel: string;
    languageSwitcherLabel: string;
    closeDialog: string;
    dismissNotice: string;
    accountSettings: string;
    prevMonth: string;
    nextMonth: string;
  };
  brand: {
    tagline: string;
    homeTitle: string;
    homeLocation: string;
    navCaption: string;
    privateTitle: string;
    privateLine1: string;
    privateLine2: string;
    footerNote: string;
    footerMoto: string;
    privateBadge: string;
  };
  nav: {
    readings: string;
    receipts: string;
    history: string;
    connections: string;
    profile: string;
  };
  actions: {
    signIn: string;
    signOut: string;
    viewDemo: string;
    exitDemo: string;
    exportJson: string;
    syncMydom: string;
    syncing: string;
    addReceipt: string;
  };
  banners: {
    demo: string;
    signInPrompt: string;
  };
  headings: {
    eyebrow: string;
    readingsTitle1: string;
    readingsTitle2: string;
    readingsSub: string;
    receiptsTitle1: string;
    receiptsTitle2: string;
    receiptsSub: string;
    historyTitle: string;
    historySub: string;
    connectionsTitle: string;
    connectionsSub: string;
    profileTitle: string;
    profileSub: string;
  };
  login: {
    title: string;
    subtitle: string;
    username: string;
    password: string;
    submit: string;
    submitting: string;
    backHome: string;
    fallbackError: string;
  };
  status: Record<string, string>;
};

/**
 * Resolves supported BCP 47 locale ('ru' | 'en') from explicit cookie or Accept-Language header.
 */
export function resolveLocale(cookieValue?: string | null, acceptLanguage?: string | null): Locale {
  const normalizedCookie = (cookieValue || '').trim().toLowerCase();
  if (normalizedCookie === 'en' || normalizedCookie.startsWith('en-')) return 'en';
  if (normalizedCookie === 'ru' || normalizedCookie.startsWith('ru-')) return 'ru';

  if (acceptLanguage) {
    const candidates = acceptLanguage
      .split(',')
      .map((part) => {
        const [tag, ...params] = part.trim().split(';');
        const qParam = params.find((p) => p.trim().startsWith('q='));
        const q = qParam ? Number(qParam.split('=')[1]) : 1;
        return {
          tag: tag.trim().toLowerCase(),
          q: Number.isFinite(q) ? q : 0,
        };
      })
      .sort((a, b) => b.q - a.q);

    for (const c of candidates) {
      if (c.q <= 0) continue;
      if (c.tag === 'ru' || c.tag.startsWith('ru-')) return 'ru';
      if (c.tag === 'en' || c.tag.startsWith('en-')) return 'en';
    }
  }
  return 'ru';
}
